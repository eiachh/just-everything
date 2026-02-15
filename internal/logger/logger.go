package logger

import (
	"errors"
	"net/http"
	"os"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func HTTPFields(r *http.Request) ([]zap.Field, error) {
	if r == nil {
		return nil, errors.New("nil request")
	}
	return []zap.Field{
		zap.String("ip", r.RemoteAddr),
		zap.String("method", r.Method),
		zap.String("url", r.URL.String()),
		zap.String("host", r.Host),
		zap.Int64("content_length", r.ContentLength),
	}, nil
}

// New creates a zap logger with console (human-readable) + file (JSON) sinks.
// Level is Info by default; pass debug=true (from --debug CLI flag) for DebugLevel
// (logs extra details like applied timeouts, keep-alives, conn reuse/dials).
// File always to goxy.log (append).
func New(debug bool) (*zap.Logger, error) {
	level := zap.InfoLevel
	if debug {
		level = zap.DebugLevel
		// Dev encoder for console if debug (more verbose/human)
	}

	// Console sink
	enc := zapcore.NewConsoleEncoder(zap.NewProductionEncoderConfig())
	if debug {
		enc = zapcore.NewConsoleEncoder(zap.NewDevelopmentEncoderConfig())
	}
	consoleCore := zapcore.NewCore(
		enc,
		zapcore.AddSync(os.Stdout),
		level,
	)

	// File sink (goxy.log in current dir) -- always production JSON
	file, err := os.OpenFile("goxy.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}
	fileCore := zapcore.NewCore(
		zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig()),
		zapcore.AddSync(file),
		level, // Debug if flag set
	)

	// Combine cores
	core := zapcore.NewTee(consoleCore, fileCore)
	return zap.New(core, zap.AddCaller()), nil
}

// HTTPLogEntry represents structured log data for an HTTP proxy request/response.
// Gathered first (in proxy handler) before conversion to zap fields -- per the
// requested "proper logging" pattern. Includes method/url/status/latency (for now,
// as specified for HTTP-only; extensible for HTTPS/CONNECT later, e.g., tunnel bytes).
// Fields like IP/host/bytes retained from legacy HTTPFields for continuity.
type HTTPLogEntry struct {
	IP        string
	Method    string
	URL       string
	Host      string
	Status    int
	Latency   time.Duration // e.g., in ms; logged via zap.Duration
	ReqBytes  int64
	RespBytes int64
}

// NewHTTPLogEntry constructs the entry from request + metrics (status code,
// latency from timing the handle, byte sizes). Used in http.go for HTTP paths.
func NewHTTPLogEntry(r *http.Request, status int, latency time.Duration, reqBytes, respBytes int64) *HTTPLogEntry {
	if r == nil {
		// Fallback for safety; avoids nil panics in logging
		return &HTTPLogEntry{Status: status, Latency: latency}
	}
	return &HTTPLogEntry{
		IP:        r.RemoteAddr,
		Method:    r.Method,
		URL:       r.URL.String(),
		Host:      r.Host,
		Status:    status,
		Latency:   latency,
		ReqBytes:  reqBytes,
		RespBytes: respBytes,
	}
}

// ToZapFields converts the struct to zap.Field slice for structured logging.
// This is the "make into a log" step: ensures key fields (method, url, status,
// latency) are always included as JSON/console-friendly attrs.
func (e *HTTPLogEntry) ToZapFields() []zap.Field {
	if e == nil {
		return nil
	}
	return []zap.Field{
		zap.String("ip", e.IP),
		zap.String("method", e.Method),
		zap.String("url", e.URL),
		zap.String("host", e.Host),
		zap.Int("status", e.Status),
		zap.Duration("latency", e.Latency),
		zap.Int64("req_bytes", e.ReqBytes),
		zap.Int64("resp_bytes", e.RespBytes),
	}
}

// LogHTTP is a convenience wrapper to log the entry (as "proxy response" event).
// Called from HTTP handler after processing; promotes struct-first logging.
func LogHTTP(log *zap.Logger, entry *HTTPLogEntry) {
	if log == nil || entry == nil {
		return
	}
	log.Info("proxy response", entry.ToZapFields()...)
}

// TunnelLogEntry represents structured data for an HTTPS CONNECT tunnel (from
// connect.go). Gathered first (start + close metrics) before logging -- extending
// the proper struct-based logging pattern. On close: includes host/IP/duration/
// bytes (upstream=client->server, client=server->client) as requested.
// Bytes tracked via updated transfer helper; duration = full tunnel lifetime.
type TunnelLogEntry struct {
	IP        string
	Host      string // target host:port
	Duration  time.Duration
	BytesUp   int64 // to upstream/server
	BytesDown int64 // from upstream/server to client
}

// NewTunnelLogEntry constructs entry from conn metadata + tunnel stats.
// Used after tunnel completes in connect.go for closed log.
func NewTunnelLogEntry(r *http.Request, duration time.Duration, bytesUp, bytesDown int64) *TunnelLogEntry {
	if r == nil {
		// Fallback
		return &TunnelLogEntry{Duration: duration, BytesUp: bytesUp, BytesDown: bytesDown}
	}
	return &TunnelLogEntry{
		IP:        r.RemoteAddr,
		Host:      r.Host,
		Duration:  duration,
		BytesUp:   bytesUp,
		BytesDown: bytesDown,
	}
}

// ToZapFields converts to zap fields for structured logging.
// Ensures on-close fields (host, ip, duration, bytesUp/Down) + consistency with HTTP.
func (e *TunnelLogEntry) ToZapFields() []zap.Field {
	if e == nil {
		return nil
	}
	return []zap.Field{
		zap.String("ip", e.IP),
		zap.String("host", e.Host),
		zap.Duration("duration", e.Duration),
		zap.Int64("bytes_up", e.BytesUp),     // upstream
		zap.Int64("bytes_down", e.BytesDown), // to client
	}
}

// LogTunnelStarted logs immediate start of CONNECT tunnel (basic, for visibility).
// Called in connect.go before tunneling.
func LogTunnelStarted(log *zap.Logger, r *http.Request) {
	if log == nil || r == nil {
		return
	}
	fields, _ := HTTPFields(r) // reuse for ip/method/host/etc.
	log.Info("proxy connect tunnel started", fields...)
}

// LogTunnelClosed logs on tunnel completion/close with full stats.
// This fulfills the "on closed" req: struct gathers host/ip/duration/bytes, then
// made into log (structured). Called from connect.go after pipes finish.
func LogTunnelClosed(log *zap.Logger, entry *TunnelLogEntry) {
	if log == nil || entry == nil {
		return
	}
	log.Info("proxy connect tunnel closed", entry.ToZapFields()...)
}
