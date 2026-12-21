//go:build darwin && !ios

package sweetcookie

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestSafariRejectsInvalidCounts(t *testing.T) {
	for _, n := range []int32{-1, 1 << 30} {
		header := binary.BigEndian.AppendUint32([]byte("cook"), 1)
		page := binary.LittleEndian.AppendUint32([]byte{0, 0, 1, 0}, uint32(n))
		for _, tc := range []struct {
			name string
			data []byte
		}{
			{"pages", binary.BigEndian.AppendUint32([]byte("cook"), uint32(n))},
			{"missing size", header},
			{"page size", binary.BigEndian.AppendUint32(bytes.Clone(header), uint32(n))},
			{"cookies", append(binary.BigEndian.AppendUint32(bytes.Clone(header), uint32(len(page))), page...)},
		} {
			t.Run(tc.name, func(t *testing.T) {
				path := filepath.Join(t.TempDir(), "Cookies.binarycookies")
				if err := os.WriteFile(path, tc.data, 0o600); err != nil {
					t.Fatal(err)
				}
				if _, err := safariReadBinaryCookies(t.Context(), path, false); err == nil {
					t.Fatalf("accepted malformed %s, n=%d", tc.name, n)
				}
			})
		}
	}
}

func TestSafariRejectsMalformedPages(t *testing.T) {
	for _, tc := range []struct {
		name string
		data []byte
		size int32
	}{
		{"short read", []byte{1, 2, 3}, 10},
		{"bad header", make([]byte, 8), 8},
		{"missing offset", []byte{0, 0, 1, 0, 2, 0, 0, 0, 12, 0, 0, 0}, 12},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := safariReadPage(bytes.NewReader(tc.data), 0, tc.size, "x", false); err == nil {
				t.Fatal("expected malformed page error")
			}
		})
	}
}

func TestSafariRejectsInvalidStringOffsets(t *testing.T) {
	for _, offset := range []int32{0, 1, 100} {
		if _, err := safariReadString(bytes.NewReader([]byte("abc")), "x", 0, offset); err == nil {
			t.Fatalf("accepted invalid or unterminated string at offset %d", offset)
		}
	}

	h := make([]byte, 56)
	if _, err := safariReadCookie(bytes.NewReader(h), "x", false); err == nil {
		t.Fatal("accepted invalid domain offset")
	}
	binary.LittleEndian.PutUint32(h[16:], 56)
	binary.LittleEndian.PutUint32(h[20:], 9999)
	if _, err := safariReadCookie(bytes.NewReader(append(h, "example.com\x00"...)), "x", false); err == nil {
		t.Fatal("accepted invalid name offset")
	}
}

func TestSafariReadBinaryCookiesCanceled(t *testing.T) {
	p := filepath.Join(t.TempDir(), "Cookies.binarycookies")
	writeSafariBinaryCookies(t, p, ".example.com")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := safariReadBinaryCookies(ctx, p, false); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want canceled", err)
	}
}
