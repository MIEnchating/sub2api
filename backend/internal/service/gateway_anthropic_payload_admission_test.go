//go:build unit

package service

import (
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/stretchr/testify/require"
)

func TestAnthropicPayloadGatewayViewRequiresExplicitSourceOptIn(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		repo, ctx := gatewayProtocolFixture(PlatformAnthropic)
		repo.account.Extra = map[string]any{"anthropic_passthrough": enabled}
		view, err := prepareGatewayProtocolAccount(ctx, repo.account, repo, domain.PlatformGatewayAnthropic, "public-model")
		require.NoError(t, err)
		require.True(t, view.IsAnthropicAPIKeyPassthroughEnabled(), "legacy native transport selector stays intact")
		require.Equal(t, enabled, view.IsAnthropicPayloadPassthroughEnabled())
		svc := &GatewayService{accountRepo: repo}
		actual, err := svc.ResolveAnthropicMessagesPassthrough(ctx, repo.account, "public-model")
		require.NoError(t, err)
		require.Equal(t, enabled, actual)
		if enabled {
			repo.account.AccountGroups = nil
			repo.account.GroupIDs = nil
			actual, err = svc.ResolveAnthropicMessagesPassthrough(ctx, repo.account, "public-model")
			require.Error(t, err)
			require.False(t, actual, "revoked membership cannot enable payload passthrough")
		}
	}
}

func TestAnthropicPayloadRejectsRevokedGatewayOptInBeforeSend(t *testing.T) {
	repo, ctx := gatewayProtocolFixture(PlatformAnthropic)
	repo.account.Extra = map[string]any{"anthropic_passthrough": true}
	view, err := prepareGatewayProtocolAccount(ctx, repo.account, repo, domain.PlatformGatewayAnthropic, "public-model")
	require.NoError(t, err)
	require.True(t, view.IsAnthropicPayloadPassthroughEnabled())
	// Replace the saved policy after selection. No transport is installed: a
	// stale opt-in must stop before token acquisition or any upstream send.
	repo.account.Extra = map[string]any{"anthropic_passthrough": false}
	svc := &GatewayService{accountRepo: repo}
	_, err = svc.forwardAnthropicAPIKeyPassthroughWithInput(ctx, nil, view, anthropicPassthroughForwardInput{RequestModel: "public-model"})
	require.ErrorIs(t, err, ErrGatewayAccountIdentity)
}
