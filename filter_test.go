package sweetcookie

import (
	"testing"
	"time"
)

func TestCookieScope(t *testing.T) {
	for _, tc := range []struct {
		name, scheme, host, domain, path, cookiePath string
		hostOnly, want                               bool
	}{
		{"subdomain", "https", "app.example.com", "example.com", "/a/b", "/a", false, true},
		{"insecure", "http", "app.example.com", "example.com", "/a/b", "/a", false, false},
		{"other host", "https", "other.com", "example.com", "/", "/", false, false},
		{"host only", "https", "app.example.com", "example.com", "/", "/", true, false},
		{"exact", "https", "example.com", "example.com", "/", "/", true, true},
		{"IP suffix", "https", "127.0.0.1", "0.0.1", "/", "/", false, false},
		{"other path", "https", "example.com", "example.com", "/b", "/a", false, false},
		{"segment boundary", "https", "example.com", "example.com", "/aX", "/a", false, false},
		{"trailing slash", "https", "example.com", "example.com", "/a/b", "/a/", false, true},
		{"empty domain", "https", "example.com", "", "/", "/", false, false},
		{"no host", "https", "", "example.com", "/", "/", false, false},
		{"exact path", "wss", "example.com", "example.com", "/a", "/a", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := Cookie{Domain: tc.domain, Path: tc.cookiePath, Secure: true, hostOnly: tc.hostOnly}
			o := requestOrigin{scheme: tc.scheme, host: tc.host, path: tc.path}
			if got := cookieMatchesOrigin(c, o); got != tc.want {
				t.Fatalf("matched %t, want %t", got, tc.want)
			}
		})
	}
}

func TestFirefoxStoredHostOnlyDoesNotMatchSubdomain(t *testing.T) {
	c, ok := firefoxRowToCookie(firefoxDB{}, firefoxRow{
		host: "example.com", name: "sid", value: "x", path: "/",
	})
	if !ok || !c.hostOnly {
		t.Fatalf("cookie %#v ok %v", c, ok)
	}
	if cookieMatchesOrigin(c, requestOrigin{scheme: "https", host: "app.example.com", path: "/"}) {
		t.Fatal("firefox host-only cookie matched a subdomain")
	}
	domainCookie, ok := firefoxRowToCookie(firefoxDB{}, firefoxRow{
		host: ".example.com", name: "sid", value: "x", path: "/",
	})
	if !ok || domainCookie.hostOnly {
		t.Fatalf("domain cookie %#v ok %v", domainCookie, ok)
	}
	if !cookieMatchesOrigin(domainCookie, requestOrigin{scheme: "https", host: "app.example.com", path: "/"}) {
		t.Fatal("firefox domain cookie missed a subdomain")
	}
}

func TestFilterCookies_AllowlistAndExpiry(t *testing.T) {
	expired := time.Now().Add(-time.Hour)
	cookies := []Cookie{
		{Name: "a", Value: "1", Domain: "example.com", Path: "/", Expires: &expired},
		{Name: "b", Value: "2", Domain: "example.com", Path: "/"},
		{Name: "c", Value: "3", Domain: "example.com", Path: "/"},
	}

	origins, err := normalizeOrigins("https://example.com/", nil, false)
	if err != nil {
		t.Fatal(err)
	}

	allow := map[string]struct{}{"a": {}, "b": {}}
	filtered := filterCookies(origins, allow, false, cookies)
	if len(filtered) != 1 || filtered[0].Name != "b" {
		t.Fatal("expiry and name filters must both apply")
	}
}

func TestDedupeCookies_HostOnlyIsDistinct(t *testing.T) {
	cookies := []Cookie{
		{Name: "sid", Domain: "example.com", Path: "/", Value: "host", hostOnly: true},
		{Name: "sid", Domain: "example.com", Path: "/", Value: "domain"},
	}
	out := dedupeCookies(cookies)
	if len(out) != 2 {
		t.Fatalf("want host-only and domain cookies kept separate, got %d", len(out))
	}
}

func TestDedupeCookies(t *testing.T) {
	cookies := []Cookie{
		{Name: "a", Domain: "example.com", Path: "/", Value: "1"},
		{Name: "a", Domain: "example.com", Path: "/", Value: "2"},
	}
	out := dedupeCookies(cookies)
	if len(out) != 1 {
		t.Fatalf("want 1 got %d", len(out))
	}
	if out[0].Value != "1" {
		t.Fatalf("keeps first")
	}
}

func TestDedupeCookies_FirefoxContainerIDsAreProfileScoped(t *testing.T) {
	cookies := []Cookie{
		{Name: "sid", Domain: "example.com", Path: "/", Value: "personal", Container: Container{ID: 1}, Source: Source{Browser: BrowserFirefox, Profile: "personal", StorePath: "/profiles/personal/cookies.sqlite"}},
		{Name: "sid", Domain: "example.com", Path: "/", Value: "work", Container: Container{ID: 1}, Source: Source{Browser: BrowserFirefox, Profile: "work", StorePath: "/profiles/work/cookies.sqlite"}},
		{Name: "sid", Domain: "example.com", Path: "/", Value: "duplicate", Container: Container{ID: 1}, Source: Source{Browser: BrowserFirefox, Profile: "personal", StorePath: "/profiles/personal/cookies.sqlite"}},
	}

	out := dedupeCookies(cookies)
	if len(out) != 2 {
		t.Fatalf("want one cookie per profile-scoped container, got %d", len(out))
	}
	if out[0].Value != "personal" || out[1].Value != "work" {
		t.Fatalf("unexpected cookies: %#v", out)
	}
}
