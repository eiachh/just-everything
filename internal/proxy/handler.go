package proxy

import (
	"net/http"

	"go.uber.org/zap"

	"goxy/internal/config"
)

// Handler returns the main proxy HTTP handler. It dispatches to responsibility-specific
// functions based on request type (e.g., CONNECT for HTTPS vs. plain HTTP).
// Takes cfg (named structs for server/transport + separate Redirect/Block configs;
// debug from cfg.Server.Debug). Keeps core thin; delegates to http.go/connect.go +
// transport/policy pkgs.
func Handler(log *zap.Logger, cfg *config.Config) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Common entrypoint guards and logging (delegated where possible)
		if log == nil || r == nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		if r.Method == http.MethodConnect {
			// Delegate HTTPS/CONNECT handling to connect.go (passes cfg for
			// dialer/timeouts/keepalives + policy Redirect/Block configs; debug
			// from cfg.Server.Debug for logs on dials/reuse).
			// Uses hijacker/transfer helpers and policy checks.
			handleConnect(log, w, r, cfg)
			return
		}

		// Delegate plain HTTP proxying to http.go (cfg for transport + policy configs;
		// debug from cfg.Server.Debug)
		handleHTTP(log, w, r, cfg)
	})
}
