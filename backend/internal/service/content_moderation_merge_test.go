//go:build unit

package service

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestMergeModerationCleanCacheTracksEffectivePolicy(t *testing.T) {
	cfg := defaultContentModerationConfig()
	first := computeModerationEvalDigest(cfg)
	changed := cloneContentModerationConfig(cfg)
	changed.CategorySettings = map[string]ContentModerationCategorySetting{"merged-policy": {}}
	require.NotEqual(t, first, computeModerationEvalDigest(changed))
	changed = cloneContentModerationConfig(cfg)
	changed.APIKeyBaseURLs = map[string]string{"fixture-key": "https://audit.example.test/v1"}
	require.NotEqual(t, first, computeModerationEvalDigest(changed))
	service := &ContentModerationService{}
	service.storeCleanInputCache("fixture-hash", first)
	require.True(t, service.lookupCleanInputCache("fixture-hash", first))
	require.False(t, service.lookupCleanInputCache("fixture-hash", computeModerationEvalDigest(changed)))
}

func TestMergeModerationKeywordsUseFrozenSelectedPolicy(t *testing.T) {
	repo := &contentModerationRuntimeSettingRepo{values: map[string]string{
		SettingKeyRiskControlEnabled:      "true",
		SettingKeyContentModerationConfig: runtimeCacheTestConfig(t, "live-only"),
	}}
	svc := runtimeCacheTestService(repo, time.Hour)
	snapshot, err := svc.loadRuntimeSnapshot(context.Background())
	require.NoError(t, err)
	frozen := cloneContentModerationConfig(snapshot.config)
	frozen.BlockedKeywords = []string{"frozen-only"}
	for _, tc := range []struct {
		text    string
		blocked bool
	}{{"frozen-only", true}, {"live-only", false}} {
		input := runtimeCacheTestInput(tc.text)
		input.UpstreamConfig = frozen
		decision, err := svc.Check(context.Background(), input)
		require.NoError(t, err)
		require.Equal(t, tc.blocked, decision.Blocked, tc.text)
	}
}

// Identical text may come from a current request or restored history. Their
// error retention policies must remain independent while both are in flight.
func TestMergeModerationInflightSeparatesRecoveredPrivacy(t *testing.T) {
	cfg := defaultContentModerationConfig()
	cfg.Enabled, cfg.Mode = true, ContentModerationModePreBlock
	cfg.APIKeys = []string{"fixture-privacy-key"}
	cfg.RetryCount = 0
	started := make(chan bool, 2)
	release := make(chan struct{})
	var releaseOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(release) }) }
	defer unblock()
	svc := &ContentModerationService{keyHealth: make(map[string]*contentModerationKeyHealth)}
	svc.httpClient = &http.Client{Transport: typeSafeURLRoundTripper(func(req *http.Request) (*http.Response, error) {
		started <- HasRecoveredContextPrivacy(req.Context())
		<-release
		return nil, errors.New("upstream echoed restored private text")
	})}
	content := ContentModerationInput{Text: "same audited text"}
	done := make(chan *ContentModerationDecision, 2)
	go func() {
		done <- svc.checkSync(context.Background(), ContentModerationCheckInput{}, cfg, content, content.Hash(), nil, true)
	}()
	select {
	case private := <-started:
		require.False(t, private)
	case <-time.After(3 * time.Second):
		t.Fatal("ordinary audit did not start")
	}
	go func() {
		done <- svc.checkSync(WithRecoveredContextPrivacy(context.Background()), ContentModerationCheckInput{noBodyRetention: true}, cfg, content, content.Hash(), nil, true)
	}()
	select {
	case private := <-started:
		require.True(t, private, "recovered audit must keep its own privacy context")
	case <-time.After(3 * time.Second):
		t.Fatal("recovered audit joined an ordinary request and lost its error privacy policy")
	}
	unblock()
	for range 2 {
		select {
		case decision := <-done:
			require.True(t, decision.Allowed)
		case <-time.After(3 * time.Second):
			t.Fatal("audit did not complete")
		}
	}
}
