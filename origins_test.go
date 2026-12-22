package sweetcookie

import (
	"errors"
	"net/url"
	"strings"
	"testing"
)

func TestOriginErrorsOmitURLContents(t *testing.T) {
	const marker = "test-marker"
	bad := "https://example.com/%zz?ref=" + marker
	for _, opts := range []Options{
		{URL: bad},
		{URL: "https://example.com", Origins: []string{bad}},
	} {
		opts.Browsers = []Browser{BrowserInline}
		_, err := Get(t.Context(), opts)
		if err == nil {
			t.Fatal("expected invalid origin error")
		}
		var parseErr *url.Error
		if !errors.As(err, &parseErr) {
			t.Fatal("missing URL parse cause")
		}
		if strings.Contains(err.Error(), marker) {
			t.Fatal("origin error exposed the URL query")
		}
	}
}

func TestNormalizeOriginsTrimsEntries(t *testing.T) {
	origins, err := normalizeOrigins("https://example.com", []string{"  https://a.example.com/x  "}, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(origins) != 2 {
		t.Fatalf("want 2 origins got %d", len(origins))
	}
	if origins[0].path != "/" {
		t.Fatalf("expected / default path, got %q", origins[0].path)
	}
}

func TestOriginsRequireHostEvenWithAllowAllHosts(t *testing.T) {
	_, err := normalizeOrigins("https://", nil, true)
	if err == nil {
		t.Fatal("expected error")
	}
	if errors.Is(err, ErrNoOrigin) {
		t.Fatal("expected URL parse error, not ErrNoOrigin")
	}
}

func TestNormalizeOrigins_ErrorsAndAllowAll(t *testing.T) {
	if _, err := normalizeOrigins("", nil, false); !errors.Is(err, ErrNoOrigin) {
		t.Fatalf("want ErrNoOrigin got %v", err)
	}
	if _, err := normalizeOrigins("example.com", nil, false); err == nil {
		t.Fatal("expected error for URL without scheme/host")
	}
	if _, err := normalizeOrigins("", []string{"example.com"}, false); err == nil {
		t.Fatal("expected error for origin without scheme/host")
	}
	if origins, err := normalizeOrigins("", nil, true); err != nil || len(origins) != 0 {
		t.Fatalf("expected allow-all origins; got %v %v", origins, err)
	}
}

func TestGet_ErrNoOrigin(t *testing.T) {
	_, err := Get(t.Context(), Options{})
	if !errors.Is(err, ErrNoOrigin) {
		t.Fatalf("want ErrNoOrigin got %v", err)
	}
}

func TestGetRejectsBlankSelectors(t *testing.T) {
	for _, blank := range []string{"", " \t "} {
		for _, tc := range []struct {
			field string
			opts  Options
		}{
			{"Origins", Options{Origins: []string{blank}, AllowAllHosts: true}},
			{"Origins", Options{URL: "https://example.test", Origins: []string{blank}}},
			{"Names", Options{Names: []string{"first", blank}, AllowAllHosts: true}},
			{"Browsers", Options{Browsers: []Browser{BrowserInline, Browser(blank)}, AllowAllHosts: true}},
			{"Profiles", Options{Profiles: map[Browser]string{BrowserInline: blank}, AllowAllHosts: true}},
			{"Profiles", Options{Profiles: map[Browser]string{Browser(blank): "test"}, AllowAllHosts: true}},
		} {
			o := tc.opts
			if o.Browsers == nil {
				o.Browsers = []Browser{BrowserInline}
			}
			o.Inline.JSON = []byte(`[{"name":"first","domain":"example.test"}]`)
			result, err := Get(t.Context(), o)
			if err == nil || !strings.Contains(err.Error(), tc.field) || len(result.Cookies) > 0 || len(result.Warnings) > 0 {
				t.Errorf("%s: expected validation before loading sources", tc.field)
			}
		}
	}
}

func TestGetBlankModeAndInlineFile(t *testing.T) {
	for _, o := range []Options{{Mode: "  "}, {Inline: InlineCookies{File: " \t "}}} {
		o.URL = "https://example.test"
		o.Browsers = []Browser{BrowserInline}
		if _, err := Get(t.Context(), o); err == nil {
			t.Fatal("expected a selector error")
		}
	}
}
