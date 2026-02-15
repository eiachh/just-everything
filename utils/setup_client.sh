#!/bin/bash

export http_proxy=http://localhost:8080
export https_proxy=http://localhost:8080

echo "Proxy settings applied:"
echo "http_proxy=$http_proxy"
echo "https_proxy=$https_proxy"

# Tests/examples for the refactored proxy (HTTP, HTTPS, policy, config):
# - Code is now split by responsibility: internal/proxy/{handler.go, http.go, connect.go}
#   for dispatch, plain HTTP, and HTTPS tunneling (using hijacker/transfer).
# - Config from serverconfig.yaml (edit listen addr and restart proxy).
# - Policy: blocks (e.g., bad.example.com) and redirects (e.g., old.example.com)
#   apply to both HTTP/HTTPS; see internal/policy/policy.go and logs.
echo ""
echo "=== Test Commands (run after starting proxy with: ./goxy) ==="
echo "  # Plain HTTP to mock:"
echo "  curl --noproxy \"\" -x \$http_proxy http://localhost:8081/test"
echo "  curl -x http://localhost:8080 http://localhost:8081/test"
echo ""
echo "  # HTTPS tunneling (via CONNECT + hijacker/transfer):"
echo "  curl --noproxy \"\" -x \$https_proxy https://example.com"
echo "  curl -x http://localhost:8080 https://example.com"
echo ""
echo "  # Policy tests:"
echo "  # - Block (expect 403 Forbidden):"
echo "  curl -x http://localhost:8080 http://bad.example.com"
echo "  curl -x http://localhost:8080 https://malware.test"
echo "  # - Redirect (expect HTTP 302 to target):"
echo "  curl -x http://localhost:8080 -I http://old.example.com"
echo "  curl -x http://localhost:8080 -I http://redirect.test"
echo ""
echo "  # Config test: edit serverconfig.yaml (e.g., change listen port), then:"
echo "  #   kill \$(pgrep goxy); ./goxy"
echo ""
echo "View logs: tail -f goxy.log"
echo "Full details in proxy source (refactored for separate responsibilities)."
