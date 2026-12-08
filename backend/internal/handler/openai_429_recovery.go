package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

const (
	openAI429RecoveryWindow = 30 * time.Second
	openAI429MaxRetries     = 3
)

// One budget for a downstream request (or one logical WebSocket turn).
// Its deadline applies to retry preparation, never to an in-flight generation.
type openAI429Recovery struct {
	deadline    time.Time
	remaining   int
	scope       *service.OpenAI429RecoveryScope
	lastFailure *service.UpstreamFailoverError
	finish      func(*service.UpstreamFailoverError)
}

func newHTTPOpenAI429Recovery(c *gin.Context, streamStarted *bool, write func(*gin.Context, *service.UpstreamFailoverError, bool)) *openAI429Recovery {
	scope := &service.OpenAI429RecoveryScope{}
	c.Request = c.Request.WithContext(service.WithOpenAI429RecoveryScope(c.Request.Context(), scope))
	return &openAI429Recovery{scope: scope, finish: func(failure *service.UpstreamFailoverError) {
		if !failoverClientGone(c) {
			write(c, failure, *streamStarted)
		}
	}}
}

func (b *openAI429Recovery) claim(account *service.Account, failure *service.UpstreamFailoverError, now time.Time) bool {
	if b.deadline.IsZero() {
		if !account.IsOpenAIOAuthLike() || failure.StatusCode != http.StatusTooManyRequests {
			return true
		}
		b.deadline = now.Add(openAI429RecoveryWindow)
		if b.scope != nil {
			b.scope.Active.Store(true)
		}
		b.remaining = min(openAI429MaxRetries, effectiveSameAccountRetryLimit(failure, account))
	}
	b.lastFailure = failure
	if d := failure.SameAccountRetryDeadline; !d.IsZero() && d.Before(b.deadline) {
		b.deadline = d
	}
	if b.remaining == 0 || !now.Before(b.deadline) {
		b.finish(failure)
		return false
	}
	b.remaining--
	return true
}

func (b *openAI429Recovery) waitContext(ctx context.Context) (context.Context, context.CancelFunc) {
	if b == nil || b.deadline.IsZero() {
		return ctx, func() {}
	}
	return context.WithDeadline(ctx, b.deadline)
}

func (b *openAI429Recovery) expired() bool {
	return b != nil && !b.deadline.IsZero() && !time.Now().Before(b.deadline)
}

// Release a newly acquired slot if the deadline passed during scheduling or admission.
func (b *openAI429Recovery) stopIfExpired(release func()) bool {
	if !b.expired() {
		return false
	}
	if release != nil {
		release()
	}
	b.finish(b.lastFailure)
	return true
}

func (b *openAI429Recovery) stopAfterSelection(s *service.AccountSelectionResult) bool {
	if s != nil {
		return b.stopIfExpired(s.ReleaseFunc)
	}
	return b.stopIfExpired(nil)
}

type openAIRetryAction int

const (
	openAISwitchAccount openAIRetryAction = iota
	openAIRetrySameAccount
	openAIStopRetry
)

// Called after the endpoint's no-replay guard. Configured retries, retries on
// the same account and account switches all consume the same recovery budget.
func (b *openAI429Recovery) afterFailure(ctx context.Context, account *service.Account, failure *service.UpstreamFailoverError, counts map[int64]int, allowSameAccount bool, log *zap.Logger, event string) openAIRetryAction {
	if ctx.Err() != nil || !b.claim(account, failure, time.Now()) {
		return openAIStopRetry
	}
	waitCtx, cancel := b.waitContext(ctx)
	defer cancel()
	if claimed, err := service.TryConfiguredUpstreamErrorRetry(waitCtx, failure); claimed {
		if err != nil {
			b.stopIfExpired(nil)
			return openAIStopRetry
		}
		return openAIRetrySameAccount
	}
	limit := effectiveSameAccountRetryLimit(failure, account)
	count := counts[account.ID]
	if account.IsOpenAIOAuthLike() && failure.StatusCode == http.StatusTooManyRequests {
		limit = min(limit, account.GetRateLimit429RetryCount())
		if count >= limit {
			return openAISwitchAccount
		}
	}
	if !allowSameAccount || !sameAccountRetryAllowed(failure, count, limit) {
		return openAISwitchAccount
	}
	delay := sameAccountRetryDelayFor(failure, count+1)
	if !b.deadline.IsZero() && !time.Now().Add(delay).Before(b.deadline) {
		b.finish(failure)
		return openAIStopRetry
	}
	counts[account.ID]++
	logLimit := sameAccountRetryLogLimit(failure, limit)
	budgetRemaining := sameAccountRetryBudgetRemaining(failure)
	if account.IsOpenAIOAuthLike() && failure.StatusCode == http.StatusTooManyRequests {
		// This fork also enforces an account count cap inside the deadline.
		// Do not report the primary's unlimited-count sentinel for that path.
		logLimit = limit
	}
	if !b.deadline.IsZero() {
		requestCap := counts[account.ID] + b.remaining
		if logLimit < 0 || requestCap < logLimit {
			logLimit = requestCap
		}
		remaining := max(time.Until(b.deadline), 0)
		if budgetRemaining == 0 || remaining < budgetRemaining {
			budgetRemaining = remaining
		}
	}
	log.Warn(event, appendUpstreamRetryAfterField([]zap.Field{zap.Int64("account_id", account.ID), zap.Int("upstream_status", failure.StatusCode),
		zap.Int("retry_limit", logLimit), zap.Int("retry_count", count+1), zap.Duration("retry_delay", delay),
		zap.Duration("retry_budget_remaining", budgetRemaining)}, failure)...)
	if !sleepWithContext(waitCtx, delay) || ctx.Err() != nil {
		b.stopIfExpired(nil)
		return openAIStopRetry
	}
	return openAIRetrySameAccount
}
