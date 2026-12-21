package sweetcookie

import (
	"net"
	"slices"
	"strings"
	"time"
)

func filterCookies(origins []requestOrigin, allowlistNames map[string]struct{}, includeExpired bool, cookies []Cookie) []Cookie {
	if len(cookies) == 0 {
		return nil
	}

	now := time.Now()
	out := make([]Cookie, 0, len(cookies))
	for _, c := range cookies {
		if c.Name == "" {
			continue
		}
		if allowlistNames != nil {
			if _, ok := allowlistNames[c.Name]; !ok {
				continue
			}
		}
		if !includeExpired && c.Expires != nil && c.Expires.Before(now) {
			continue
		}

		if len(origins) > 0 && !slices.ContainsFunc(origins, func(o requestOrigin) bool {
			return cookieMatchesOrigin(c, o)
		}) {
			continue
		}

		if c.Path == "" {
			c.Path = "/"
		}
		c.Domain = normalizeHost(c.Domain)
		out = append(out, c)
	}

	return out
}

func cookieMatchesOrigin(c Cookie, o requestOrigin) bool {
	if !hostMatchesCookieDomain(o.host, c.Domain, c.hostOnly) {
		return false
	}

	if c.Secure && o.scheme != "https" && o.scheme != "wss" {
		return false
	}

	return pathMatchesCookiePath(o.path, c.Path)
}

func hostMatchesCookieDomain(host, cookieDomain string, hostOnly bool) bool {
	host = normalizeHost(host)
	cookieDomain = normalizeHost(cookieDomain)
	if host == "" || cookieDomain == "" {
		return false
	}
	if host == cookieDomain {
		return true
	}
	if hostOnly || hostIsIP(host) || hostIsIP(cookieDomain) {
		return false
	}
	return strings.HasSuffix(host, "."+cookieDomain)
}

func hostIsIP(host string) bool {
	return net.ParseIP(strings.Trim(host, "[]")) != nil
}

// domainFromStoredHost keeps the leading-dot flag used by Chromium, Firefox,
// and Safari binary cookies. A stored host with no leading dot is host-only
// and must not match subdomains.
func domainFromStoredHost(raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	return normalizeHost(raw), !strings.HasPrefix(raw, ".")
}

func pathMatchesCookiePath(requestPath, cookiePath string) bool {
	requestPath = normalizePath(requestPath)
	cookiePath = normalizePath(cookiePath)
	if requestPath == cookiePath || cookiePath == "/" {
		return true
	}
	if !strings.HasPrefix(requestPath, cookiePath) {
		return false
	}
	return strings.HasSuffix(cookiePath, "/") || requestPath[len(cookiePath)] == '/'
}

func normalizeHost(host string) string {
	host = strings.TrimSpace(host)
	host = strings.TrimPrefix(host, ".")
	return strings.ToLower(host)
}

func normalizePath(path string) string {
	path = strings.TrimSpace(path)
	if path == "" || path[0] != '/' {
		return "/"
	}
	return path
}
