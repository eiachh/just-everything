package policy

import (
	"errors"
	"net/http"
	"net/url"

	"goxy/internal/config"
)

// CheckRedirect returns the target URL if the host matches a redirect entry from
// cfg.Redirect.Redirects (loaded from redirectconfig.yaml; else ""). Used by proxy
// handlers (http.go only; not for CONNECT/HTTPS without MITM). Errors on nil
// URL/cfg for safety. Replaces hardcoded map for modularity (named RedirectConfig struct).
func CheckRedirect(u *url.URL, cfg *config.Config) (string, error) {
	if u == nil {
		return "", errors.New("nil url")
	}
	if cfg == nil || len(cfg.Redirect.Redirects) == 0 {
		return "", errors.New("nil or empty redirect config")
	}
	host := u.Host
	if host == "" {
		host = u.Hostname()
	}
	if target, ok := cfg.Redirect.Redirects[host]; ok {
		return target, nil
	}
	return "", nil
}

// HandleRedirect issues an HTTP redirect response for matched policy.
// Separated for policy handling responsibility; called from proxy after check.
func HandleRedirect(w http.ResponseWriter, r *http.Request, target string) error {
	if w == nil || r == nil {
		return errors.New("nil writer or request")
	}
	http.Redirect(w, r, target, http.StatusFound)
	return nil
}
