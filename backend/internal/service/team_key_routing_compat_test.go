package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTeamKeyRoutingPreservesFundingScope(t *testing.T) {
	teamID, primaryID := int64(3), int64(1)
	key := &APIKey{TeamID: &teamID, User: &User{ID: 7}, GroupID: &primaryID}
	svc := &APIKeyService{}
	subscription := &Group{ID: 2, SubscriptionType: SubscriptionTypeSubscription}
	_, err := svc.apiKeyWithGroup(context.Background(), key, subscription)
	require.ErrorIs(t, err, ErrTeamSubscriptionNotSupported)

	// Personal subscription routing is still supported, and team pay-as-you-go
	// routing must not mutate a shared group or lose its existing constraints.
	personal := *key
	personal.TeamID = nil
	routed, err := svc.apiKeyWithGroup(context.Background(), &personal, subscription)
	require.NoError(t, err)
	require.Same(t, subscription, routed.Group)
	group := &Group{ID: 4, AllowImageGeneration: true, RateMultiplier: 1.7}
	routed, err = svc.apiKeyWithGroup(context.Background(), key, group)
	require.NoError(t, err)
	require.Equal(t, key.TeamID, routed.TeamID)
	require.Equal(t, group.RateMultiplier, routed.Group.RateMultiplier)
	require.False(t, routed.Group.AllowImageGeneration)
	require.True(t, group.AllowImageGeneration)
	require.Equal(t, primaryID, *key.GroupID)
}
