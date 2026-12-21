//go:build darwin && !ios

package sweetcookie

import (
	"context"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestGet_Safari_BinaryCookies(t *testing.T) {
	dir := t.TempDir()
	cookieFile := filepath.Join(dir, "Cookies.binarycookies")
	writeSafariBinaryCookies(t, cookieFile, ".ycombinator.com")

	res := safariGet(t, cookieFile, "https://news.ycombinator.com/")
	if len(res.Cookies) != 1 {
		t.Fatalf("want 1 cookie got %d (warnings=%v)", len(res.Cookies), res.Warnings)
	}
	got := res.Cookies[0]
	if got.Name != "user" || got.Value != "abc" || got.Domain != "ycombinator.com" {
		t.Fatalf("unexpected cookie: %#v", got)
	}
}

func TestGet_Safari_HostOnlyBinaryCookie(t *testing.T) {
	dir := t.TempDir()
	cookieFile := filepath.Join(dir, "Cookies.binarycookies")
	writeSafariBinaryCookies(t, cookieFile, "ycombinator.com")

	sub := safariGet(t, cookieFile, "https://news.ycombinator.com/")
	if len(sub.Cookies) != 0 {
		t.Fatalf("host-only cookie matched a subdomain: %#v", sub.Cookies)
	}

	exact := safariGet(t, cookieFile, "https://ycombinator.com/")
	if len(exact.Cookies) != 1 || exact.Cookies[0].Name != "user" || exact.Cookies[0].Value != "abc" {
		t.Fatalf("exact host: %#v warnings=%v", exact.Cookies, exact.Warnings)
	}
}

func safariGet(t *testing.T, cookieFile, rawURL string) Result {
	t.Helper()
	res, err := Get(context.Background(), Options{
		URL:      rawURL,
		Browsers: []Browser{BrowserSafari},
		Profiles: map[Browser]string{BrowserSafari: cookieFile},
	})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func writeSafariBinaryCookies(t *testing.T, path, domain string) {
	t.Helper()

	name := "user"
	cookiePath := "/"
	value := "abc"

	expires := time.Now().Add(24 * time.Hour)
	creation := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)

	record := buildSafariCookieRecord(t, domain, name, cookiePath, value, expires, creation)
	writeSafariRecord(t, path, record)
}

func writeSafariRecord(t *testing.T, path string, record []byte) {
	t.Helper()

	const cookieOffset = 12 // 8-byte page header + 4-byte offset list (1 cookie)
	page := make([]byte, 0, cookieOffset+len(record))
	page = append(page, 0x00, 0x00, 0x01, 0x00)      // page header magic
	page = binary.LittleEndian.AppendUint32(page, 1) // NumCookies
	page = binary.LittleEndian.AppendUint32(page, cookieOffset)
	page = append(page, record...)

	file := make([]byte, 0, 16+len(page)+8)
	file = append(file, []byte("cook")...)
	file = binary.BigEndian.AppendUint32(file, 1)                 // NumPages
	file = binary.BigEndian.AppendUint32(file, uint32(len(page))) // page size
	file = append(file, page...)                                  // page bytes
	file = append(file, 0, 0, 0, 0, 0, 0, 0, 0)                   // checksum

	if err := os.WriteFile(path, file, 0o644); err != nil {
		t.Fatal(err)
	}
}

func buildSafariCookieRecord(t *testing.T, domain, name, path, value string, expires, creation time.Time) []byte {
	t.Helper()

	domainB := append([]byte(domain), 0)
	nameB := append([]byte(name), 0)
	pathB := append([]byte(path), 0)
	valueB := append([]byte(value), 0)

	const headerLen = 56
	domainOff := int32(headerLen)
	nameOff := domainOff + int32(len(domainB))
	pathOff := nameOff + int32(len(nameB))
	valueOff := pathOff + int32(len(pathB))
	size := valueOff + int32(len(valueB))

	buf := make([]byte, 0, size)
	buf = binary.LittleEndian.AppendUint32(buf, uint32(size)) // Size
	buf = binary.LittleEndian.AppendUint32(buf, 0)            // Unknown1
	buf = binary.LittleEndian.AppendUint32(buf, 1)            // Flags (Secure)
	buf = binary.LittleEndian.AppendUint32(buf, 0)            // Unknown2
	buf = binary.LittleEndian.AppendUint32(buf, uint32(domainOff))
	buf = binary.LittleEndian.AppendUint32(buf, uint32(nameOff))
	buf = binary.LittleEndian.AppendUint32(buf, uint32(pathOff))
	buf = binary.LittleEndian.AppendUint32(buf, uint32(valueOff))
	buf = append(buf, 0, 0, 0, 0, 0, 0, 0, 0) // End

	buf = binary.LittleEndian.AppendUint64(buf, math.Float64bits(safariSecondsSince2001(expires)))
	buf = binary.LittleEndian.AppendUint64(buf, math.Float64bits(safariSecondsSince2001(creation)))

	buf = append(buf, domainB...)
	buf = append(buf, nameB...)
	buf = append(buf, pathB...)
	buf = append(buf, valueB...)

	if int32(len(buf)) != size {
		t.Fatalf("size mismatch: want %d got %d", size, len(buf))
	}
	return buf
}

func safariSecondsSince2001(t time.Time) float64 {
	const macEpoch = int64(978307200)
	sec := t.Unix() - macEpoch
	return float64(sec)
}

func TestSafariNoExpiry(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Cookies.binarycookies")
	epoch := time.Unix(978307200, 0).UTC()
	writeSafariRecord(t, path, buildSafariCookieRecord(t, "example.com", "a", "/", "b", epoch, epoch))
	res := safariGet(t, path, "https://example.com/")
	if len(res.Cookies) != 1 || res.Cookies[0].Expires != nil {
		t.Fatal("expected one cookie without expiry")
	}
}

func TestSafariCookieFiles_DefaultLocation(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	p := filepath.Join(home, "Library", "Cookies", "Cookies.binarycookies")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("cook"), 0o644); err != nil {
		t.Fatal(err)
	}

	files, _ := safariCookieFiles("")
	if len(files) == 0 || files[0] != p {
		t.Fatalf("unexpected files: %v", files)
	}
}

func TestSafariCookieFiles_OverrideNotFound(t *testing.T) {
	files, warnings := safariCookieFiles(filepath.Join(t.TempDir(), "missing"))
	if len(files) != 0 || len(warnings) == 0 {
		t.Fatalf("expected warnings for missing override")
	}
}
