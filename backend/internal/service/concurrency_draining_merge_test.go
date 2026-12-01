//go:build unit

package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type drainingGroupObservation struct {
	group int64
	limit int
}
type drainingMergeCache struct {
	ConcurrencyCache
	groups   chan drainingGroupObservation
	released chan int64
	proxies  chan int64
}

func (c *drainingMergeCache) AcquireUserGroupSlot(_ context.Context, _, group int64, _, limit int, _ string) (bool, error) {
	c.groups <- drainingGroupObservation{group, limit}
	return true, nil
}
func (c *drainingMergeCache) ReleaseUserGroupSlot(_ context.Context, _, group int64, _ string) error {
	c.released <- group
	return nil
}
func (c *drainingMergeCache) MoveUserGroupSlot(context.Context, int64, int64, int64, int, int, string) (bool, error) {
	return true, nil
}
func (c *drainingMergeCache) AcquireAccountProxyPoolSlot(_ context.Context, _ int64, _ []int64, _ int, _ string, pinned ...int64) (int64, error) {
	id := int64(12)
	if len(pinned) > 0 {
		id = pinned[0]
	}
	c.proxies <- id
	return id, nil
}
func (c *drainingMergeCache) ReleaseAccountProxyPoolSlot(_ context.Context, _, proxy int64, _ string) error {
	c.released <- proxy
	return nil
}

func TestDrainingMergeRenewalFollowsFallbackGroup(t *testing.T) {
	cache := &drainingMergeCache{groups: make(chan drainingGroupObservation, 100), released: make(chan int64, 2)}
	parent, cancel := context.WithCancel(apiKeyFallbackTestContext(10, 20))
	defer cancel()
	ctx := WithDrainingSlotTTL(parent, 15*time.Millisecond)
	svc := NewConcurrencyService(cache)
	lease, err := svc.AcquireUserGroupSlot(ctx, 7, 10, 5, 1)
	require.NoError(t, err)
	defer lease.ReleaseFunc()
	require.Equal(t, drainingGroupObservation{10, 1}, <-cache.groups)
	require.NoError(t, fallbackRouting(ctx).concurrencyAdmission(ctx, &Group{ID: 20, UserConcurrencyLimit: 3}))
	cancel()
	deadline := time.After(time.Second)
	renewed := false
	for !renewed {
		select {
		case got := <-cache.groups:
			if got.group == 20 {
				require.Equal(t, 3, got.limit)
				renewed = true
			}
		case <-deadline:
			t.Fatal("fallback slot was not renewed after disconnect")
		}
	}
	lease.ReleaseFunc()
	lease.ReleaseFunc()
	require.Equal(t, int64(20), <-cache.released)
	require.Empty(t, cache.released)
	for len(cache.groups) > 0 {
		<-cache.groups
	}
	select {
	case <-cache.groups:
		t.Fatal("renewal continued after release")
	case <-time.After(20 * time.Millisecond):
	}
}

func TestDrainingMergeRenewalPinsSelectedProxy(t *testing.T) {
	cache := &drainingMergeCache{proxies: make(chan int64, 100), released: make(chan int64, 2)}
	parent, cancel := context.WithCancel(t.Context())
	defer cancel()
	svc := NewConcurrencyService(cache)
	lease, err := svc.AcquireAccountSlot(WithDrainingSlotTTL(parent, 15*time.Millisecond), 9, 2, 11, 12)
	require.NoError(t, err)
	defer lease.ReleaseFunc()
	require.Equal(t, int64(12), <-cache.proxies)
	cancel()
	select {
	case id := <-cache.proxies:
		require.Equal(t, lease.ProxyID, id)
	case <-time.After(time.Second):
		t.Fatal("selected proxy slot was not renewed")
	}
	lease.ReleaseFunc()
	lease.ReleaseFunc()
	require.Equal(t, lease.ProxyID, <-cache.released)
	require.Empty(t, cache.released)
}
