//go:build windows

package sweetcookie

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

func TestGet_WindowsOperaUsesEachStoreKey(t *testing.T) {
	root := t.TempDir()
	t.Setenv("APPDATA", root)
	for i, dir := range []string{"Opera Stable", "Opera GX Stable"} {
		key := bytes.Repeat([]byte{byte(i + 1)}, 32)
		var wrapped dataBlob
		proc := windows.NewLazySystemDLL("Crypt32.dll").NewProc("CryptProtectData")
		r, _, err := proc.Call(uintptr(unsafe.Pointer(newBlob(key))), 0, 0, 0, 0, 1, uintptr(unsafe.Pointer(&wrapped)))
		if r == 0 {
			t.Fatal(err)
		}
		encoded := base64.StdEncoding.EncodeToString(append([]byte("DPAPI"), wrapped.bytes()...))
		_, _ = windows.LocalFree(windows.Handle(unsafe.Pointer(wrapped.pbData))) //nolint:gosec // Windows API requires this.
		userData := filepath.Join(root, "Opera Software", dir)
		if err := os.MkdirAll(userData, 0o700); err != nil {
			t.Fatal(err)
		}
		state := map[string]any{"os_crypt": map[string]string{"encrypted_key": encoded}, "profile": map[string]any{"info_cache": map[string]any{"Default": map[string]string{"name": "Default"}}}}
		body, err := json.Marshal(state)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(userData, "Local State"), body, 0o600); err != nil {
			t.Fatal(err)
		}
		db := openTestSQLite(t, filepath.Join(userData, "Default", "Cookies"))
		if _, err := db.Exec(`CREATE TABLE cookies(host_key TEXT, name TEXT, path TEXT, value TEXT, encrypted_value BLOB, expires_utc INTEGER, is_secure INTEGER, is_httponly INTEGER, samesite INTEGER)`); err != nil {
			t.Fatal(err)
		}
		blob := encryptAESGCMForTest(t, "v10", key, bytes.Repeat([]byte{3}, 12), []byte(dir))
		if _, err := db.Exec(`INSERT INTO cookies VALUES('.example.com',?,'/','',?,0,0,0,0)`, dir, blob); err != nil {
			t.Fatal(err)
		}
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
	}
	result, err := Get(context.Background(), Options{URL: "https://example.com/", Browsers: []Browser{BrowserOpera}})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Cookies) != 2 {
		t.Fatalf("got %d cookies and %d warnings", len(result.Cookies), len(result.Warnings))
	}
	for _, cookie := range result.Cookies {
		if cookie.Name != cookie.Value {
			t.Fatal("cookie did not match its source")
		}
	}
}
