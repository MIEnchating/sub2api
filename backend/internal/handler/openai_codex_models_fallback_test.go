package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestCodexModelsFallsBackToLocalManifestWhenUpstreamCannotServeModels(t *testing.T) {
	cases := []struct {
		name        string
		firstStatus int
		firstBody   string
	}{
		{name: "upstream 5xx", firstStatus: http.StatusServiceUnavailable},
		{name: "empty manifest", firstStatus: http.StatusOK, firstBody: `{"models":[]}`},
		{name: "non JSON body", firstStatus: http.StatusOK, firstBody: `not-json`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			handler, upstream, groupID := newCodexModelsFailoverTestHandlerWithAccountCount(tc.firstStatus, 1, 3)
			upstream.firstBody = tc.firstBody

			recorder := performCodexModelsRequest(t, handler, groupID)

			require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
			require.NotEmpty(t, recorder.Header().Get("ETag"))
			slugs := codexHandlerManifestSlugs(t, recorder)
			require.Contains(t, slugs, "gpt-5.6-sol")
			require.NotContains(t, slugs, "gpt-image-2")
		})
	}
}

func TestCodexModelsFallsBackToLocalManifestAfterAllCandidatesFail(t *testing.T) {
	handler, upstream, groupID := newCodexModelsFailoverTestHandler(http.StatusServiceUnavailable)
	upstream.statuses = map[int64]int{
		1: http.StatusServiceUnavailable,
		2: http.StatusServiceUnavailable,
	}

	recorder := performCodexModelsRequest(t, handler, groupID)

	require.Equal(t, []int64{1, 2}, upstream.calls())
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	require.Contains(t, codexHandlerManifestSlugs(t, recorder), "gpt-5.6-sol")
}

func TestCodexModelsFallbackPrefersGroupModelsListConfig(t *testing.T) {
	handler, upstream, groupID := newCodexModelsFailoverTestHandler(http.StatusServiceUnavailable)
	upstream.statuses = map[int64]int{
		1: http.StatusServiceUnavailable,
		2: http.StatusServiceUnavailable,
	}
	group := &service.Group{ID: groupID, Platform: service.PlatformOpenAI}
	group.ModelAllowlist = service.GroupModelAllowlist{
		Enabled: true,
		Models:  []string{"gpt-5.6-luna", "gpt-6.2-sol"},
	}

	recorder := performCodexModelsRequestForGroup(t, handler, group, "")

	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	require.ElementsMatch(t, []string{"gpt-5.6-luna", "gpt-6.2-sol"}, codexHandlerManifestSlugs(t, recorder))
}

func TestCodexModelsUpstreamManifestWinsOverLocalFallback(t *testing.T) {
	handler, upstream, groupID := newCodexModelsFailoverTestHandlerWithAccountCount(http.StatusOK, 1, 3)
	upstream.firstBody = `{"models":[{"slug":"upstream-only-model"}]}`

	recorder := performCodexModelsRequest(t, handler, groupID)

	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	require.Equal(t, []string{"upstream-only-model"}, codexHandlerManifestSlugs(t, recorder))
}

func TestCodexModelsFallbackSupportsETagRevalidation(t *testing.T) {
	handler, upstream, groupID := newCodexModelsFailoverTestHandlerWithAccountCount(http.StatusServiceUnavailable, 1, 3)
	group := &service.Group{ID: groupID, Platform: service.PlatformOpenAI}

	first := performCodexModelsRequestForGroup(t, handler, group, "")
	require.Equal(t, http.StatusOK, first.Code, first.Body.String())
	etag := first.Header().Get("ETag")
	require.NotEmpty(t, etag)
	require.NotEmpty(t, upstream.calls())

	second := performCodexModelsRequestForGroup(t, handler, group, etag)
	require.Equal(t, http.StatusNotModified, second.Code, second.Body.String())
	require.Empty(t, second.Body.Bytes())
}

func TestCodexModelsFallbackRevalidatesUserModelRestrictions(t *testing.T) {
	for _, emptyManifest := range []bool{false, true} {
		name := "upstream failure"
		if emptyManifest {
			name = "empty upstream manifest"
		}
		t.Run(name, func(t *testing.T) {
			handler, upstream, groupID := newCodexModelsFailoverTestHandlerWithAccountCount(http.StatusServiceUnavailable, 1, 3)
			if emptyManifest {
				upstream.firstBody = `{"models":[]}`
			}
			group := &service.Group{ID: groupID, Platform: service.PlatformOpenAI}
			first := performCodexModelsRequestForGroup(t, handler, group, "")
			require.Equal(t, http.StatusOK, first.Code, first.Body.String())
			require.Contains(t, codexHandlerManifestSlugs(t, first), "gpt-5.6-sol")
			require.NotEmpty(t, first.Header().Get("ETag"))

			// A client can retain a group ETag from before its permissions
			// changed, or send '*'. Both must receive the new filtered body.
			for _, etag := range []string{first.Header().Get("ETag"), "*"} {
				recorder := httptest.NewRecorder()
				c, _ := gin.CreateTestContext(recorder)
				c.Request = httptest.NewRequest(http.MethodGet, "/v1/models", nil)
				c.Request.Header.Set("If-None-Match", etag)
				c.Set(string(middleware2.ContextKeyAPIKey), &service.APIKey{
					GroupID: &group.ID, Group: group,
					User: &service.User{ID: 9, UserGroupDeniedModels: []string{"gpt-5.6-sol"}},
				})
				handler.CodexModels(c)

				require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
				require.Empty(t, recorder.Header().Get("ETag"))
				slugs := codexHandlerManifestSlugs(t, recorder)
				require.NotEmpty(t, slugs)
				require.NotContains(t, slugs, "gpt-5.6-sol")
			}
		})
	}
}

func TestCodexModelsKeepsUpstreamErrorWhenLocalFallbackIsEmpty(t *testing.T) {
	handler, upstream, groupID := newCodexModelsFailoverTestHandlerWithAccountCount(http.StatusServiceUnavailable, 1, 3)
	group := &service.Group{ID: groupID, Platform: service.PlatformOpenAI}
	// Dedicated image models are dropped from Codex manifests, so the local
	// list is empty and the original upstream error must be preserved.
	group.ModelAllowlist = service.GroupModelAllowlist{Enabled: true, Models: []string{"gpt-image-2"}}

	recorder := performCodexModelsRequestForGroup(t, handler, group, "")

	require.Equal(t, http.StatusBadGateway, recorder.Code, recorder.Body.String())
	require.NotEmpty(t, upstream.calls())
}

// codexModelsGroupWithoutLocalFallback configures a model list that Codex
// cannot advertise (image-generation only). The #5252 local fallback therefore
// stays empty and tests can still observe the original upstream error.
func codexModelsGroupWithoutLocalFallback(groupID int64) *service.Group {
	return &service.Group{
		ID:       groupID,
		Platform: service.PlatformOpenAI,
		ModelAllowlist: service.GroupModelAllowlist{
			Enabled: true,
			Models:  []string{"gpt-image-2"},
		},
	}
}
