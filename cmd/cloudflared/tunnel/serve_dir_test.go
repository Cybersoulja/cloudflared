package tunnel

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
)

func TestServeLocalDir(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "hello.txt"), []byte("hello world"), 0644))

	log := zerolog.Nop()
	addr, err := serveLocalDir(dir, &log)
	require.NoError(t, err)

	resp, err := http.Get(addr + "/hello.txt")
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Equal(t, http.StatusOK, resp.StatusCode)
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equal(t, "hello world", string(body))
}

func TestServeLocalDirNonexistent(t *testing.T) {
	log := zerolog.Nop()
	_, err := serveLocalDir(filepath.Join(t.TempDir(), "does-not-exist"), &log)
	require.Error(t, err)
}

func TestServeLocalDirNotADirectory(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "not-a-dir.txt")
	require.NoError(t, os.WriteFile(file, []byte("hi"), 0644))

	log := zerolog.Nop()
	_, err := serveLocalDir(file, &log)
	require.Error(t, err)
}
