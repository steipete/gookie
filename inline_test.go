package sweetcookie

import (
	"encoding/base64"
	"os"
	"testing"
)

func TestReadInlineCookies_JSONArray(t *testing.T) {
	raw := []byte(`[{"name":"a","value":"b","domain":"example.com","path":"/","secure":true,"httpOnly":true,"sameSite":"Lax","expires":1735689600}]`)
	cookies, err := readInlineCookies(InlineCookies{JSON: raw})
	if err != nil {
		t.Fatal(err)
	}
	if len(cookies) != 1 {
		t.Fatalf("want 1 cookie got %d", len(cookies))
	}
	if cookies[0].Source.Browser != BrowserInline {
		t.Fatalf("want source inline got %q", cookies[0].Source.Browser)
	}
	if cookies[0].SameSite != SameSiteLax {
		t.Fatalf("want SameSite Lax got %q", cookies[0].SameSite)
	}
	if cookies[0].Expires == nil {
		t.Fatalf("expected expires")
	}
}

func TestReadInlineCookies_Base64AndFile(t *testing.T) {
	raw := []byte(`{"cookies":[{"name":"a","value":"b","domain":"example.com","path":"/"}]}`)
	b64 := base64.StdEncoding.EncodeToString(raw)
	cookies, err := readInlineCookies(InlineCookies{Base64: b64})
	if err != nil {
		t.Fatal(err)
	}
	if len(cookies) != 1 {
		t.Fatalf("want 1 got %d", len(cookies))
	}

	dir := t.TempDir()
	p := dir + "/cookies.json"
	if err := os.WriteFile(p, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	cookies, err = readInlineCookies(InlineCookies{File: p})
	if err != nil {
		t.Fatal(err)
	}
	if len(cookies) != 1 {
		t.Fatalf("want 1 got %d", len(cookies))
	}
}

func TestEmptyInlineLists(t *testing.T) {
	for _, raw := range []string{`[]`, `{"cookies":[]}`} {
		result, err := Get(t.Context(), Options{
			Browsers: []Browser{BrowserInline},
			URL:      "https://example.com",
			Inline:   InlineCookies{JSON: []byte(raw)},
		})
		if err != nil || len(result.Cookies) != 0 || len(result.Warnings) != 0 {
			t.Errorf("%s: got %d cookies and %d warnings, err=%v", raw, len(result.Cookies), len(result.Warnings), err)
		}
	}
}

func TestParseInlineExpires_RFC3339(t *testing.T) {
	got := parseInlineExpires("2026-01-01T00:00:00Z")
	if got == nil {
		t.Fatal("expected parsed time")
	}
}

func TestInvalidInlineInput(t *testing.T) {
	for _, in := range []InlineCookies{
		{JSON: []byte("   ")},
		{JSON: []byte(`{}`)},
		{JSON: []byte(`{"cookies":null}`)},
		{JSON: []byte(`{"cookies":1}`)},
		{Base64: "!!!!"},
		{File: t.TempDir() + "/missing.json"},
	} {
		if _, err := readInlineCookies(in); err == nil {
			t.Error("expected invalid inline input to be rejected")
		}
	}
}

func TestInvalidInlineExpiry(t *testing.T) {
	if parseInlineExpires(float64(0)) != nil {
		t.Fatal("expected nil for 0")
	}
	if parseInlineExpires(map[string]any{"a": 1}) != nil {
		t.Fatal("expected nil for unsupported type")
	}
	if parseInlineExpires("not-a-time") != nil {
		t.Fatal("expected nil for invalid time string")
	}
}

func TestNormalizeSameSite(t *testing.T) {
	if normalizeSameSite("Strict") != SameSiteStrict {
		t.Fatal("strict")
	}
	if normalizeSameSite("lax") != SameSiteLax {
		t.Fatal("lax")
	}
	if normalizeSameSite("no_restriction") != SameSiteNone {
		t.Fatal("none")
	}
	if normalizeSameSite("???") != "" {
		t.Fatal("unknown")
	}
}

func TestFirstMatchFiltersInlineBeforeDefaultBrowsers(t *testing.T) {
	res, err := Get(t.Context(), Options{
		URL:    "https://example.com/",
		Inline: InlineCookies{JSON: []byte(`[{"name":"a","domain":"example.com"},{"name":"b","domain":"example.com"}]`)},
		Names:  []string{"b"},
		Mode:   ModeFirst,
	})
	if err != nil || len(res.Cookies) != 1 || res.Cookies[0].Name != "b" || len(res.Warnings) != 0 {
		t.Fatalf("expected only the allowed name and no browser warnings, err=%v", err)
	}
}
