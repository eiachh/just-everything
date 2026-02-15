package proxy

import (
	"io"
	"net/http"
	"time"

	"go.uber.org/zap"

	"goxy/internal/config"
	"goxy/internal/logger"
	"goxy/internal/policy"
	"goxy/internal/transport"
)

// handleHTTP handles plain (non-CONNECT) HTTP proxy requests. This includes:
// - Policy checks for blocking/redirecting (now from cfg.Block/Redirect)
// - Forwarding via configured Transport (timeouts, keep-alives, conn reuse from cfg.Transport)
// - Copying response back to client
// - Logging (request/response sizes, etc.)
// Uses cfg (named structs + policy configs); debug from cfg.Server.Debug for
// transport logs (dials/reuse). Separated for single-responsibility.
func handleHTTP(log *zap.Logger, w http.ResponseWriter, r *http.Request, cfg *config.Config) {
	// Note: logging fields already partially handled in handler.go entrypoint for DRY,
	// but re-computed here for isolation (could be refactored to middleware if grows).
	fields, err := logger.HTTPFields(r)
	if err != nil {
		log.Error("fields failed", zap.Error(err))
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	log.Info("proxy request", fields...)

	// Policy: check block (now from cfg.Block.Blocks; was hardcoded)
	blocked, err := policy.CheckBlock(r.URL, cfg)
	if err != nil {
		log.Error("policy check block failed", append(fields, zap.Error(err))...)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if blocked {
		log.Info("blocked by policy", fields...)
		if err := policy.HandleBlock(w); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	// Policy: check redirect (now from cfg.Redirect.Redirects; was hardcoded)
	target, err := policy.CheckRedirect(r.URL, cfg)
	if err != nil {
		log.Error("policy check redirect failed", append(fields, zap.Error(err))...)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if target != "" {
		log.Info("redirect by policy", append(fields, zap.String("to", target))...)
		if err := policy.HandleRedirect(w, r, target); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	// Start timing for latency (part of extended struct-based logging for HTTP).
	// Gather metrics into HTTPLogEntry struct first, then log (per proper logging req).
	// Applies to successful forwards only (for now; policy errors/blocks/redirects
	// retain legacy fields; HTTPS extension later).
	start := time.Now()

	// Forward the request using configured transport (timeouts/keepalives/reuse
	// from cfg.Transport). Transport from internal/transport pkg; debug logs
	// dials/reuse if cfg.Server.Debug. (Pooled conns reused via idle settings for perf.)
	reqSize := r.ContentLength
	if reqSize < 0 {
		reqSize = 0
	}

	proxyReq, err := http.NewRequest(r.Method, r.URL.String(), r.Body)
	if err != nil {
		log.Error("proxy new request failed", append(fields, zap.Error(err))...)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	proxyReq.Header = r.Header

	// Client uses transport for keep-alives/reuse/timeouts (configured from cfg)
	tr := transport.NewTransport(cfg, log, cfg.Server.Debug)
	client := &http.Client{Transport: tr}
	resp, err := client.Do(proxyReq)
	if err != nil {
		log.Error("proxy do failed", append(fields, zap.Error(err))...)
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	// Copy response headers/status/body
	for k, vv := range resp.Header {
		for _, v := range vv {
			w.Header().Add(k, v)
		}
	}
	w.WriteHeader(resp.StatusCode)

	respSize, _ := io.Copy(w, resp.Body)

	// Extended "proper" logging for HTTP: struct gathers method/url/status/latency,
	// then converts to zap fields (and logs). Retains bytes; latency = total handle time.
	latency := time.Since(start)
	entry := logger.NewHTTPLogEntry(r, resp.StatusCode, latency, reqSize, respSize)
	logger.LogHTTP(log, entry)
}
