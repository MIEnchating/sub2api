package apicompat

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCodexLegacyContextPreservesInvocationAliases(t *testing.T) {
	for _, field := range []string{"call_id", "tool_call_id", "tool_use_id"} {
		for _, value := range []string{`"call_real"`, `null`, `42`} {
			t.Run(field+"/"+value, func(t *testing.T) {
				body := []byte(`{"input":[{"type":"function_call_output","namespace":"agent","name":"ide_context","output":"external text","` + field + `":` + value + `}]}`)
				ctx := WithCodexLegacyContextSource(context.Background(), body)
				got, changed := ApplyCodexLegacyContext(ctx, body)
				require.False(t, changed, "invocation identity must never be rewritten as user context")
				require.Equal(t, body, got)
			})
		}
	}
}
