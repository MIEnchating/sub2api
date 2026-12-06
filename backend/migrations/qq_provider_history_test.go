package migrations

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestQQProviderHistoryIsPreservedOutsideExecutableMigrations(t *testing.T) {
	legacy, err := FS.ReadFile("historical/239_add_qq_provider_type.sql")
	require.NoError(t, err)
	require.Equal(t, "68819d3176f209ea4fbe26232eb964dcce58849a6cf6da9e4144dbebe2f79938", fmt.Sprintf("%x", sha256.Sum256([]byte(strings.TrimSpace(string(legacy))))))
	names, err := fs.Glob(FS, "*.sql")
	require.NoError(t, err)
	require.NotContains(t, names, "239_add_qq_provider_type.sql")
	require.Contains(t, names, "425_reconcile_qq_provider_type.sql")
}
