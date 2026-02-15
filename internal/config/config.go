package config

import (
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// ServerConfig holds server settings from serverconfig.yaml (bind addr, debug flag,
// timeouts, idle/keep-alive). No inline structs; named for clarity/extensibility.
// Debug can be overridden by --debug CLI flag in main.
type ServerConfig struct {
	// Listen addr (e.g., ":8080")
	Listen string `yaml:"listen"`
	// Debug enables verbose logging (timeouts, keepalives, reuses/dials)
	Debug bool `yaml:"debug"`
	// Timeouts to prevent slow client hangs
	ReadTimeout  time.Duration `yaml:"read_timeout"`
	WriteTimeout time.Duration `yaml:"write_timeout"`
	// IdleTimeout for keep-alive conns to proxy
	IdleTimeout time.Duration `yaml:"idle_timeout"`
}

// TransportConfig holds outbound transport settings from serverconfig.yaml
// (for http.Client + tunnels: timeouts, keep-alives, conn reuse pool).
// Named struct (no inline).
type TransportConfig struct {
	// Dial timeout for new TCP conns to targets
	DialTimeout time.Duration `yaml:"dial_timeout"`
	// TCP keep-alive period (OS-level for long-lived/reusable conns)
	KeepAlive time.Duration `yaml:"keep_alive"`
	// Max idle conns in pool + per-host (controls reuse)
	MaxIdleConns        int `yaml:"max_idle_conns"`
	MaxIdleConnsPerHost int `yaml:"max_idle_conns_per_host"`
	// Idle conn timeout (close unused pooled conns)
	IdleConnTimeout time.Duration `yaml:"idle_conn_timeout"`
}

// RedirectConfig holds redirect policy loaded from separate redirectconfig.yaml.
// Named struct; map externalized from policy pkg hardcoded.
type RedirectConfig struct {
	// Redirects map[host]target (e.g., for policy.CheckRedirect)
	Redirects map[string]string `yaml:"redirects"`
}

// BlockConfig holds block policy loaded from separate blockconfig.yaml.
// Named struct; list externalized from policy pkg hardcoded.
type BlockConfig struct {
	// Blocks list of host substrings to block
	Blocks []string `yaml:"blocks"`
}

// Config is the main config aggregating all (from serverconfig.yaml + separate
// policy yamls). No inline structs; references named ones above.
// Load populates Server/Transport from main yaml, Redirect/Block from dedicated files.
type Config struct {
	Server    ServerConfig    `yaml:"server"`
	Transport TransportConfig `yaml:"transport"`
	// Policy configs from separate yamls (for modularity; not in serverconfig.yaml)
	Redirect RedirectConfig
	Block    BlockConfig
}

// Load reads serverconfig.yaml + redirectconfig.yaml + blockconfig.yaml.
// Applies defaults; returns unified Config (used by transport/proxy/policy).
func Load() (*Config, error) {
	// Load main server/transport from serverconfig.yaml
	data, err := os.ReadFile("serverconfig.yaml")
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	// Load redirect policy from separate yaml
	redirectCfg, err := loadRedirectConfig()
	if err != nil {
		return nil, err
	}
	cfg.Redirect = redirectCfg

	// Load block policy from separate yaml
	blockCfg, err := loadBlockConfig()
	if err != nil {
		return nil, err
	}
	cfg.Block = blockCfg

	// Apply defaults (server/debug, transport, ensure policies non-nil)
	cfg.setDefaults()

	return &cfg, nil
}

// loadRedirectConfig loads from redirectconfig.yaml into RedirectConfig.
// Separate for modularity (as requested; policy uses this map).
func loadRedirectConfig() (RedirectConfig, error) {
	data, err := os.ReadFile("redirectconfig.yaml")
	if err != nil {
		return RedirectConfig{}, err
	}
	var rc struct {
		Redirects map[string]string `yaml:"redirects"`
	}
	if err := yaml.Unmarshal(data, &rc); err != nil {
		return RedirectConfig{}, err
	}
	return RedirectConfig{Redirects: rc.Redirects}, nil
}

// loadBlockConfig loads from blockconfig.yaml into BlockConfig.
// Separate for modularity (policy uses this list).
func loadBlockConfig() (BlockConfig, error) {
	data, err := os.ReadFile("blockconfig.yaml")
	if err != nil {
		return BlockConfig{}, err
	}
	var bc struct {
		Blocks []string `yaml:"blocks"`
	}
	if err := yaml.Unmarshal(data, &bc); err != nil {
		return BlockConfig{}, err
	}
	return BlockConfig{Blocks: bc.Blocks}, nil
}

// setDefaults applies sensible defaults if missing/zero (timeouts, reuse,
// policies). Called internally by Load.
func (c *Config) setDefaults() {
	// Server defaults (incl. debug off; CLI --debug overrides in main)
	if c.Server.Listen == "" {
		c.Server.Listen = ":8080"
	}
	if !c.Server.Debug { // allow yaml true
		// default false; CLI takes precedence later
	}
	if c.Server.ReadTimeout == 0 {
		c.Server.ReadTimeout = 30 * time.Second
	}
	if c.Server.WriteTimeout == 0 {
		c.Server.WriteTimeout = 30 * time.Second
	}
	if c.Server.IdleTimeout == 0 {
		c.Server.IdleTimeout = 120 * time.Second
	}

	// Transport defaults (keepalive/reuse enabled)
	if c.Transport.DialTimeout == 0 {
		c.Transport.DialTimeout = 10 * time.Second
	}
	if c.Transport.KeepAlive == 0 {
		c.Transport.KeepAlive = 30 * time.Second
	}
	if c.Transport.MaxIdleConns == 0 {
		c.Transport.MaxIdleConns = 100
	}
	if c.Transport.MaxIdleConnsPerHost == 0 {
		c.Transport.MaxIdleConnsPerHost = 10
	}
	if c.Transport.IdleConnTimeout == 0 {
		c.Transport.IdleConnTimeout = 90 * time.Second
	}

	// Policy defaults (fallback if yaml load empty)
	if len(c.Redirect.Redirects) == 0 {
		c.Redirect.Redirects = map[string]string{
			"old.example.com": "https://new.example.com",
		}
	}
	if len(c.Block.Blocks) == 0 {
		c.Block.Blocks = []string{"bad.example.com"}
	}
}
