//go:build linux && !android

package sweetcookie

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestGet_ChromiumFlatpakRoots(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	t.Setenv("GOOKIE_CHROMIUM_SAFE_STORAGE_PASSWORD", "synthetic-only")
	t.Setenv("GOOKIE_CHROME_SAFE_STORAGE_PASSWORD", "synthetic-only")

	seed := func(root, value string) string {
		t.Helper()
		path := filepath.Join(root, "Default", "Cookies")
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "Local State"), []byte(`{"profile":{"info_cache":{"Default":{"name":"Default"}}}}`), 0o600); err != nil {
			t.Fatal(err)
		}
		db := openTestSQLite(t, path)
		if _, err := db.Exec(`CREATE TABLE cookies(host_key TEXT, name TEXT, path TEXT, value TEXT, encrypted_value BLOB, expires_utc INTEGER, is_secure INTEGER, is_httponly INTEGER, samesite INTEGER)`); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO cookies VALUES('.example.com','session','/',?,NULL,0,1,1,0)`, value); err != nil {
			t.Fatal(err)
		}
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
		return path
	}

	check := func(browser Browser, value, path string) {
		t.Helper()
		res, err := Get(context.Background(), Options{URL: "https://example.com/", Browsers: []Browser{browser}})
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Cookies) != 1 || res.Cookies[0].Value != value || res.Cookies[0].Source.StorePath != path {
			t.Fatalf("%s: unexpected selection, %d cookies and %d warnings", browser, len(res.Cookies), len(res.Warnings))
		}
	}

	chromeFlatpak := filepath.Join(home, ".var", "app", "com.google.Chrome", "config", "google-chrome")
	chromeDB := seed(chromeFlatpak, "chrome-flatpak")
	check(BrowserChrome, "chrome-flatpak", chromeDB)
	chromeXDG := seed(filepath.Join(home, "config", "google-chrome"), "chrome-xdg")
	check(BrowserChrome, "chrome-xdg", chromeXDG)

	chromiumFlatpak := filepath.Join(home, ".var", "app", "org.chromium.Chromium", "config", "chromium")
	chromiumDB := seed(chromiumFlatpak, "chromium-flatpak")
	check(BrowserChromium, "chromium-flatpak", chromiumDB)
	chromiumXDG := seed(filepath.Join(home, "config", "chromium"), "chromium-xdg")
	check(BrowserChromium, "chromium-xdg", chromiumXDG)
}
