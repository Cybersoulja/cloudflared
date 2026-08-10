package tunnel

import (
	"fmt"
	"net"
	"net/http"
	"os"

	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

// ServeDirFlag lets the user point the tunnel at a local directory instead
// of an already-running --url origin. cloudflared serves it directly.
const ServeDirFlag = "serve-dir"

// serveLocalDir starts a local HTTP file server for dir on an ephemeral
// loopback port and returns the origin URL cloudflared should proxy to.
func serveLocalDir(dir string, log *zerolog.Logger) (string, error) {
	info, err := os.Stat(dir)
	if err != nil {
		return "", errors.Wrap(err, "failed to access --serve-dir")
	}
	if !info.IsDir() {
		return "", fmt.Errorf("--serve-dir %q is not a directory", dir)
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", errors.Wrap(err, "failed to bind local file server")
	}

	server := &http.Server{
		Handler: http.FileServer(http.Dir(dir)),
	}
	go func() {
		if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Err(err).Msg("local directory file server stopped unexpectedly")
		}
	}()

	addr := fmt.Sprintf("http://%s", listener.Addr().String())
	log.Info().Str("dir", dir).Str("addr", addr).Msg("Serving local directory")
	return addr, nil
}
