package policy

import (
	"errors"
	"net/http"
	"net/url"
	"strings"

	"goxy/internal/config"
)

// CheckBlock returns true if the URL's host matches any blocked entry from
// cfg.Block.Blocks (loaded from blockconfig.yaml). Used by proxy handlers
// (http.go/connect.go) before forwarding/tunneling. Errors on nil URL/cfg for safety.
// Replaces hardcoded list for modularity (named BlockConfig struct).
func CheckBlock(u *url.URL, cfg *config.Config) (bool, error) {
	if u == nil {
		return false, errors.New("nil url")
	}
	if cfg == nil || len(cfg.Block.Blocks) == 0 {
		return false, errors.New("nil or empty block config")
	}
	host := u.Host
	if host == "" {
		host = u.Hostname()
	}
	for _, b := range cfg.Block.Blocks {
		if strings.Contains(host, b) {
			return true, nil
		}
	}
	return false, nil
}

// HandleBlock writes a 403 Forbidden response for blocked requests.
// Separated for policy handling responsibility; called from proxy after check.
func HandleBlock(w http.ResponseWriter) error {
	if w == nil {
		return errors.New("nil writer")
	}
	http.Error(w, "Blocked by policy", http.StatusForbidden)
	return nil
}
