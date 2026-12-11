package dto

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestTeamKeyMapperRedactsStoredCredential(t *testing.T) {
	team := int64(1)
	for _, key := range []string{"tkh_" + strings.Repeat("a", 64), "legacy-secret", "", service.APIKeyStoredValue("legacy-team-secret")} {
		require.Empty(t, APIKeyFromService(&service.APIKey{TeamID: &team, Key: key}).Key)
	}
	raw := "tk_" + strings.Repeat("b", 64)
	masked := APIKeyFromService(&service.APIKey{TeamID: &team, Key: raw})
	require.Equal(t, "tk_bbb...bbbb", masked.Key)
	secret := &APIKeySecret{APIKey: *masked, Key: raw, SecretAvailable: true}
	body, err := json.Marshal(secret)
	require.NoError(t, err)
	require.Contains(t, string(body), raw, "create/rotation must return the usable credential once")
	safe, err := json.Marshal(secret.IdempotencyStoredResponse())
	require.NoError(t, err)
	require.NotContains(t, string(safe), raw)
	require.Contains(t, string(safe), masked.Key)

	require.Equal(t, "person...cret", APIKeyFromService(&service.APIKey{Key: "personal-key-secret"}).Key)
}
