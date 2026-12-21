package sweetcookie

import (
	"context"
	"path/filepath"
	"testing"
)

func TestChromiumOpenDB_ErrorForMissingFile(t *testing.T) {
	ctx := context.Background()
	_, err := chromiumOpenDB(ctx, filepath.Join(t.TempDir(), "nope.sqlite"))
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestChromiumOpenSnapshotReadOnly_ErrorForMissingSource(t *testing.T) {
	_, cleanup, _, err := chromiumOpenSnapshotReadOnly(context.Background(), filepath.Join(t.TempDir(), "nope"))
	if cleanup != nil {
		cleanup()
	}
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestChromiumResolveFromCookiesDBPath_Missing(t *testing.T) {
	stores, warnings := chromiumResolveFromCookiesDBPath(BrowserChrome, filepath.Join(t.TempDir(), "nope"))
	if len(stores) != 0 || len(warnings) == 0 {
		t.Fatalf("expected warnings for missing DB")
	}
}

func TestNormalizePath_NoLeadingSlash(t *testing.T) {
	if got := normalizePath("abc"); got != "/" {
		t.Fatalf("want / got %q", got)
	}
}

func TestReadFirefoxCookies_NoStore(t *testing.T) {
	res, err := Get(context.Background(), Options{
		URL:      "https://example.com/",
		Browsers: []Browser{BrowserFirefox},
		Profiles: map[Browser]string{BrowserFirefox: filepath.Join(t.TempDir(), "missing")},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Cookies) != 0 {
		t.Fatalf("expected no cookies")
	}
	found := false
	for _, w := range res.Warnings {
		if w == "sweetcookie: Firefox cookie store not found" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected firefox store warning, got %v", res.Warnings)
	}
}

func TestChromiumExpiresUTCToTime_Invalid(t *testing.T) {
	if _, ok := chromiumExpiresUTCToTime(1); ok {
		t.Fatal("expected invalid")
	}
}
