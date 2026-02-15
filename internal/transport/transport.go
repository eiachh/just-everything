package transport

import (
	"context"
	"net"
	"net/http"
	"time"

	"go.uber.org/zap"

	"goxy/internal/config"
)

// NewServer returns a configured http.Server using settings from config (timeouts,
// idle/keep-alive for incoming proxy connections). Prevents resource leaks/hangs.
// If debug=true and logger provided, logs the applied settings (e.g., timeouts).
func NewServer(addr string, handler http.Handler, cfg *config.Config, log *zap.Logger, debug bool) *http.Server {
	if cfg == nil {
		// Fallback minimal
		srv := &http.Server{Addr: addr, Handler: handler}
		if debug && log != nil {
			log.Debug("server fallback (no config)")
		}
		return srv
	}
	srv := &http.Server{
		Addr:         addr,
		Handler:      handler,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
		// ConnContext could be set for per-conn debug logging (reuse tracking) if needed
	}

	// Log config if --debug (shows timeouts/keepalives for server)
	if debug && log != nil {
		log.Debug("server configured",
			zap.String("listen", addr),
			zap.Duration("read_timeout", cfg.Server.ReadTimeout),
			zap.Duration("write_timeout", cfg.Server.WriteTimeout),
			zap.Duration("idle_timeout", cfg.Server.IdleTimeout),
		)
	}
	return srv
}

// NewTransport returns a configured http.Transport for outbound HTTP proxying.
// Uses Dialer for TCP timeouts/keep-alives; pool settings for conn reuse.
// This centralizes handling to avoid defaults (e.g., enables keep-alive reuse).
// If debug=true and logger provided, logs the transport settings (e.g., idle pool
// for reuse).
func NewTransport(cfg *config.Config, log *zap.Logger, debug bool) *http.Transport {
	dialer := NewDialer(cfg, log, debug) // pass for debug
	if cfg == nil {
		// Fallback
		tr := &http.Transport{DialContext: dialer.DialContext}
		if debug && log != nil {
			log.Debug("transport fallback (no config)")
		}
		return tr
	}
	tr := &http.Transport{
		DialContext:         dialer.DialContext,
		MaxIdleConns:        cfg.Transport.MaxIdleConns,
		IdleConnTimeout:     cfg.Transport.IdleConnTimeout,
		MaxIdleConnsPerHost: cfg.Transport.MaxIdleConnsPerHost,
		// Keep-alive enabled via Dialer; reuse via idle pool (logged if debug)
		// DisableCompression: false, TLSHandshakeTimeout: etc. defaults ok for now
	}

	// Log if --debug (shows reuse params like max idle conns)
	if debug && log != nil {
		log.Debug("transport configured for keep-alives/reuse",
			zap.Duration("dial_timeout", cfg.Transport.DialTimeout),
			zap.Duration("keep_alive", cfg.Transport.KeepAlive),
			zap.Int("max_idle_conns", cfg.Transport.MaxIdleConns),
			zap.Int("max_idle_conns_per_host", cfg.Transport.MaxIdleConnsPerHost),
			zap.Duration("idle_conn_timeout", cfg.Transport.IdleConnTimeout),
		)
	}
	return tr
}

// Dialer is interface for TCP dialing (wraps *net.Dialer; allows debug wrapper
// for logging timeouts/keep-alives/dials/reuse events). Used in Transport + tunnels.
// Includes DialContext for http.Transport compatibility.
type Dialer interface {
	Dial(network, addr string) (net.Conn, error)
	DialContext(ctx context.Context, network, addr string) (net.Conn, error)
}

// NewDialer returns configured Dialer for TCP conns (used in Transport +
// HTTPS tunnels). Handles dial timeout + keep-alive (OS TCP keepalives for reuse).
// If debug=true and logger provided, wraps to log dial events (helps track new
// dials vs. kept-alive/reused conns from pool).
func NewDialer(cfg *config.Config, log *zap.Logger, debug bool) Dialer {
	if cfg == nil {
		d := &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
		// Wrap for debug if flag (logs conn events)
		if debug && log != nil {
			return wrapDialerForDebug(d, log)
		}
		return d
	}
	d := &net.Dialer{
		Timeout:   cfg.Transport.DialTimeout,
		KeepAlive: cfg.Transport.KeepAlive,
		// DualStack: true for IPv6, etc. (reuse benefits long-lived)
	}
	if debug && log != nil {
		return wrapDialerForDebug(d, log)
	}
	return d
}

// debugDialer wraps *net.Dialer to override Dial/DialContext for debug logging.
// Embed promotes other methods; logs once in DialContext (Transport uses it;
// Dial calls it). Reuse tracked when no dial (idle pool hit).
// Called only if --debug; keeps base simple otherwise.
type debugDialer struct {
	*net.Dialer
	log *zap.Logger
}

func (d *debugDialer) DialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	// Debug log for dial (shows timeouts/keepalives in action; reuse when
	// Transport reuses without new dial -- e.g., from idle pool)
	d.log.Debug("dialing connection",
		zap.String("network", network),
		zap.String("addr", addr),
		zap.Duration("dial_timeout", d.Timeout),
		zap.Duration("keep_alive", d.KeepAlive),
	)
	return d.Dialer.DialContext(ctx, network, addr)
}

func (d *debugDialer) Dial(network, addr string) (net.Conn, error) {
	// Delegate to DialContext (standard; avoids dupe log)
	return d.DialContext(context.Background(), network, addr)
}

// wrapDialerForDebug returns the debug wrapper implementing Dialer interface.
func wrapDialerForDebug(d *net.Dialer, log *zap.Logger) Dialer {
	return &debugDialer{Dialer: d, log: log}
}
