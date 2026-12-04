package service

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type mergePassthroughUpstream struct {
	anthropicHTTPUpstreamRecorder
	calls int
}

func (u *mergePassthroughUpstream) DoWithTLS(req *http.Request, proxy string, id int64, concurrency int, profile *tlsfingerprint.Profile) (*http.Response, error) {
	u.calls++
	return u.anthropicHTTPUpstreamRecorder.DoWithTLS(req, proxy, id, concurrency, profile)
}

func TestAnthropicPayloadMergeDoesNotRetryAccountErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, status := range []int{http.StatusPaymentRequired, http.StatusTooManyRequests, http.StatusServiceUnavailable} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			body := []byte("{ \"model\": \"claude-sonnet-4-5\", \"max_tokens\":16, \"messages\": [], \"unknown\":1e+03 }\n")
			payload := []byte("{ \"error\": \"provider failure\" }\n")
			upstream := &mergePassthroughUpstream{anthropicHTTPUpstreamRecorder: anthropicHTTPUpstreamRecorder{
				resp: &http.Response{StatusCode: status, Header: http.Header{"Retry-After": {"600"}}, Body: io.NopCloser(bytes.NewReader(payload))},
			}}
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", bytes.NewReader(body))
			account := newAnthropicAPIKeyAccountForTest()
			retries := 5
			account.RateLimit429RetryCount = &retries
			svc := &GatewayService{cfg: &config.Config{}, httpUpstream: upstream, rateLimitService: &RateLimitService{}, deferredService: &DeferredService{}}
			result, err := svc.forwardAnthropicAPIKeyPassthroughWithInput(context.Background(), c, account, anthropicPassthroughForwardInput{Body: body, RequestModel: "claude-sonnet-4-5", OriginalModel: "claude-sonnet-4-5", StartTime: time.Now()})
			require.Error(t, err)
			require.NotNil(t, result)
			require.Equal(t, 1, upstream.calls)
			require.Equal(t, status, rec.Code)
			require.Equal(t, payload, rec.Body.Bytes())
			require.Equal(t, body, upstream.lastBody)
			require.Nil(t, upstream.lastReq.GetBody)
			require.True(t, HTTPUpstreamPayloadPreserved(upstream.lastReq.Context()))
			require.True(t, HTTPUpstreamRedirectsDisabled(upstream.lastReq.Context()))
			require.True(t, result.UsageUnavailable)
		})
	}
}
