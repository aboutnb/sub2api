package service

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/stretchr/testify/require"
)

func TestMihomoProviderInterruptedReplacement(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "subscription.yaml")
	require.NoError(t, os.WriteFile(path, []byte("original"), 0600))
	failure := errors.New("subscription interrupted")
	require.ErrorIs(t, replaceMihomoProvider(path, io.MultiReader(strings.NewReader("partial"), iotest.ErrReader(failure))), failure)
	content, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "original", string(content))
	files, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Len(t, files, 1)
	require.NoError(t, replaceMihomoProvider(path, strings.NewReader("updated")))
	info, err := os.Stat(path)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0600), info.Mode().Perm())
}
