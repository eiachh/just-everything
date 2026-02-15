package proxy

import (
	"net/http"
	"net/url"
	"sync"
	"sync/atomic"
	"time"

	"go.uber.org/zap"

	"goxy/internal/config"
	"goxy/internal/hijacker"
	"goxy/internal/logger"
	"goxy/internal/policy"
	"goxy/internal/transfer"
	"goxy/internal/transport"
)

// handleConnect handles HTTPS proxying via the CONNECT method. Responsibilities:
//   - Logging and policy blocking (redirects skipped; would need MITM otherwise;
//     now uses cfg.Block/Redirect configs from separate yamls)
//   - Hijacking the client connection (via hijacker pkg)
//   - Dialing via configured Dialer (timeouts, keep-alives for reuse from cfg.Transport)
//   - Tunneling via transfer helper's PipeWithStats
//
// Uses cfg (named structs + policy configs); debug from cfg.Server.Debug for
// logs (e.g., dials). Isolated file for HTTPS vs. HTTP.
func handleConnect(log *zap.Logger, w http.ResponseWriter, r *http.Request, cfg *config.Config) {
	if log == nil || w == nil || r == nil {
		return
	}

	// Reuse HTTP fields for logging consistency
	fields, err := logger.HTTPFields(r)
	if err != nil {
		log.Error("fields failed for connect", zap.Error(err))
		return
	}
	log.Info("proxy connect request", fields...)

	// For CONNECT, construct https URL for policy check (r.URL often lacks full details here)
	// Uses cfg.Block (from blockconfig.yaml)
	u := &url.URL{
		Scheme: "https",
		Host:   r.Host,
	}
	blocked, err := policy.CheckBlock(u, cfg)
	if err != nil {
		log.Error("policy check block failed for connect", append(fields, zap.Error(err))...)
		// For safety on error, send error status (client sees it pre-tunnel)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	if blocked {
		log.Info("blocked by policy for connect", fields...)
		// For CONNECT, send error status before hijack; client will handle
		w.WriteHeader(http.StatusForbidden)
		return
	}

	// Use hijacker to get raw conn and send 200 Connection established
	clientConn, err := hijacker.HijackForConnect(w)
	if err != nil {
		log.Error("hijack failed", append(fields, zap.Error(err))...)
		return
	}

	// Dial the target server using configured dialer (timeouts/keep-alives/reuse
	// from cfg.Transport; debug logs dial events if cfg.Server.Debug).
	// Replaces plain net.Dial for proper conn handling.
	dialer := transport.NewDialer(cfg, log, cfg.Server.Debug)
	serverConn, err := dialer.Dial("tcp", r.Host)
	if err != nil {
		log.Error("dial to target failed", append(fields, zap.Error(err))...)
		clientConn.Close()
		return
	}

	// Tunnel handling with start/close logging + stats (host/ip/duration/bytesUp/Down).
	// Uses PipeWithStats for byte counts; wg + atomic for bidirectional wait/safety.
	// Started log immediate; closed log (struct-gathered) on completion -- per req.
	// This extends proper logging to HTTPS (HTTP already uses struct in http.go).
	// Timeouts/keepalives applied via dialer ensure reuse/reliability.
	logger.LogTunnelStarted(log, r)

	tunnelStart := time.Now()

	var wg sync.WaitGroup
	wg.Add(2)

	// bytesUp: clientConn -> serverConn (to upstream); bytesDown: serverConn -> clientConn
	var bytesUp, bytesDown int64

	// Upstream dir (client->server) in goroutine
	go func() {
		defer wg.Done()
		n, _ := transfer.PipeWithStats(clientConn, serverConn)
		atomic.AddInt64(&bytesUp, n)
	}()

	// Downstream dir (server->client) in goroutine; both parallel for true bidirectional
	// flow. wg.Wait() ensures we detect full close for duration/bytes log.
	go func() {
		defer wg.Done()
		n, _ := transfer.PipeWithStats(serverConn, clientConn)
		atomic.AddInt64(&bytesDown, n)
	}()

	wg.Wait()

	// On closed: gather to struct then log (duration from start, bytes from pipes).
	duration := time.Since(tunnelStart)
	entry := logger.NewTunnelLogEntry(r, duration, bytesUp, bytesDown)
	logger.LogTunnelClosed(log, entry)
}
