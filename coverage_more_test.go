package sweetcookie

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestDefaultBrowsers(t *testing.T) {
	bs := DefaultBrowsers()
	want := []Browser{
		BrowserChrome,
		BrowserEdge,
		BrowserBrave,
		BrowserArc,
		BrowserChromium,
		BrowserVivaldi,
		BrowserOpera,
		BrowserFirefox,
		BrowserSafari,
	}
	if !slices.Equal(bs, want) {
		t.Fatalf("want default browsers %v got %v", want, bs)
	}
	seen := map[Browser]struct{}{}
	for _, b := range bs {
		if _, ok := seen[b]; ok {
			t.Fatalf("duplicate %q", b)
		}
		seen[b] = struct{}{}
	}
	if _, ok := seen[BrowserHelium]; ok {
		t.Fatal("expected Helium to stay explicit opt-in")
	}
}

func TestEnvKeySafeStoragePassword(t *testing.T) {
	if envKeySafeStoragePassword(BrowserChrome) != "GOOKIE_CHROME_SAFE_STORAGE_PASSWORD" {
		t.Fatal("chrome mapping")
	}
	if envKeySafeStoragePassword(BrowserEdge) != "GOOKIE_EDGE_SAFE_STORAGE_PASSWORD" {
		t.Fatal("edge mapping")
	}
	if envKeySafeStoragePassword(BrowserArc) != "GOOKIE_ARC_SAFE_STORAGE_PASSWORD" {
		t.Fatal("arc mapping")
	}
	if envKeySafeStoragePassword(BrowserHelium) != "GOOKIE_HELIUM_SAFE_STORAGE_PASSWORD" {
		t.Fatal("helium mapping")
	}
}

func TestGet_ModeFirstStopsAfterInline(t *testing.T) {
	res, err := Get(context.Background(), Options{
		URL: "https://example.com/",
		Inline: InlineCookies{
			JSON: []byte(`[{"name":"a","value":"b","domain":"example.com","path":"/"}]`),
		},
		Browsers: []Browser{BrowserFirefox},
		Mode:     ModeFirst,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Cookies) != 1 {
		t.Fatalf("want 1 cookie got %d", len(res.Cookies))
	}
	for _, w := range res.Warnings {
		if w == "sweetcookie: Firefox cookie store not found" {
			t.Fatalf("did not expect firefox warnings when ModeFirst returns early: %v", res.Warnings)
		}
	}
}

func TestChromiumVendorForBrowser(t *testing.T) {
	v := chromiumVendorForBrowser(BrowserEdge)
	if v.safeStorageService == "" || v.safeStorageAccount == "" {
		t.Fatal("expected safe storage strings")
	}

	arc := chromiumVendorForBrowser(BrowserArc)
	if arc.label != "Arc" || arc.safeStorageService != "Arc Safe Storage" || arc.safeStorageAccount != "Arc" {
		t.Fatalf("unexpected Arc vendor mapping: %#v", arc)
	}

	helium := chromiumVendorForBrowser(BrowserHelium)
	if helium.label != "Helium" || helium.safeStorageService != "Helium Storage Key" || helium.safeStorageAccount != "Helium" {
		t.Fatalf("unexpected Helium vendor mapping: %#v", helium)
	}
}

func TestReadFromBrowser_ArcUsesChromiumReader(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("LOCALAPPDATA", t.TempDir())
	t.Setenv("APPDATA", t.TempDir())

	_, warnings, err := readFromBrowser(context.Background(), BrowserArc, nil, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(warnings, func(w string) bool {
		return strings.Contains(w, "Arc cookie store not found")
	}) {
		t.Fatalf("expected Arc Chromium warning, got %v", warnings)
	}
}

func TestReadFromBrowser_HeliumUsesChromiumReader(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("LOCALAPPDATA", t.TempDir())
	t.Setenv("APPDATA", t.TempDir())

	_, warnings, err := readFromBrowser(context.Background(), BrowserHelium, nil, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(warnings, func(w string) bool {
		return strings.Contains(w, "Helium cookie store not found")
	}) {
		t.Fatalf("expected Helium Chromium warning, got %v", warnings)
	}
}

func TestChromiumPathsAndDiscovery(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("darwin-only path test")
	}

	home := t.TempDir()
	t.Setenv("HOME", home)

	userDataDirs := chromiumUserDataDirs(BrowserChrome)
	if len(userDataDirs) != 1 {
		t.Fatalf("want 1 userDataDir got %v", userDataDirs)
	}
	userDataDir := userDataDirs[0]

	if err := os.MkdirAll(filepath.Join(userDataDir, "Default", "Network"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(userDataDir, "Default", "Network", "Cookies"), []byte{}, 0o644); err != nil {
		t.Fatal(err)
	}

	localState := []byte(`{"profile":{"info_cache":{"Default":{"is_using_default_name":true,"name":"Default"}}}}`)
	if err := os.WriteFile(filepath.Join(userDataDir, "Local State"), localState, 0o644); err != nil {
		t.Fatal(err)
	}

	stores, _ := chromiumResolveStores(BrowserChrome, "")
	if len(stores) == 0 {
		t.Fatalf("expected stores from Local State discovery")
	}

	stores, _ = chromiumResolveStores(BrowserChrome, "Default")
	if len(stores) == 0 {
		t.Fatalf("expected stores from profile override")
	}
}

func TestCopyFileIfExists_NoSource(t *testing.T) {
	if err := copyFileIfExists(filepath.Join(t.TempDir(), "nope"), filepath.Join(t.TempDir(), "dst")); err != nil {
		t.Fatal(err)
	}
}
