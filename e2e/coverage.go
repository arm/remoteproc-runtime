package e2e

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

func e2eCoverageDir(t *testing.T) string {
	t.Helper()

	dir := os.Getenv("E2E_COVER_DIR")
	if dir != "" {
		require.Equal(t, "linux", runtime.GOOS, "e2e coverage requires a Linux test host")
		require.True(t, filepath.IsAbs(dir), "E2E_COVER_DIR must be an absolute path")
		require.NoError(t, os.MkdirAll(dir, 0o755))
	}
	return dir
}
