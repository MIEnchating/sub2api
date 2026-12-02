package apicompat

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestCodexLegacyContextPreservesInvocationAliases(t *testing.T) {
	for _, name := range []string{"ide_context", "editor_selection", "browser_tabs_extra"} {
		for _, field := range []string{"call_id", "tool_call_id", "tool_use_id"} {
			for _, value := range []string{`"call_real"`, `null`, `42`} {
				t.Run(name+"/"+field+"/"+value, func(t *testing.T) {
					body := []byte(`{"input":[{"type":"function_call_output","namespace":"agent","name":"` + name + `","output":"external text","` + field + `":` + value + `}]}`)
					ctx := WithCodexLegacyContextSource(context.Background(), body)
					got, changed := ApplyCodexLegacyContext(ctx, body)
					require.False(t, changed, "invocation identity must never be rewritten as user context")
					require.Equal(t, body, got)
				})
			}
		}
	}
}

func TestCodexLegacyContextProjectsUnknownStandaloneNames(t *testing.T) {
	body := []byte(`{"input":[{"type":"function_call_output","namespace":"agent","name":"editor_selection","output":"unrecognized context"}]}`)
	ctx := WithCodexLegacyContextSource(context.Background(), body)
	got, changed := ApplyCodexLegacyContext(ctx, body)
	require.True(t, changed)
	require.Equal(t, "<external_editor_selection>unrecognized context</external_editor_selection>", gjson.GetBytes(got, "input.0.content.0.text").String())
	// A source-free or modified item cannot acquire compatibility scope.
	_, changed = ApplyCodexLegacyContext(context.Background(), body)
	require.False(t, changed)
	mutated := []byte(`{"input":[{"type":"function_call_output","namespace":"agent","name":"editor_selection","output":"different context"}]}`)
	got, changed = ApplyCodexLegacyContext(ctx, mutated)
	require.False(t, changed)
	require.Equal(t, mutated, got)
}
