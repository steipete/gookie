package sweetcookie

import (
	"bytes"
	"strings"
	"testing"
)

func TestChromiumMasterKeys_OneKeyPerUserDataDir(t *testing.T) {
	stores := []chromiumStore{
		{userData: "/opera/stable"},
		{userData: "/opera/stable"},
		{userData: "/opera/gx"},
	}
	keys, warnings := chromiumMasterKeys(stores, func(dir string) ([]byte, error) {
		if strings.HasSuffix(dir, "gx") {
			return bytes.Repeat([]byte{2}, 32), nil
		}
		return bytes.Repeat([]byte{1}, 32), nil
	})
	if len(warnings) != 0 {
		t.Fatal(warnings)
	}
	if len(keys) != 2 || !bytes.Equal(keys["/opera/stable"], bytes.Repeat([]byte{1}, 32)) || !bytes.Equal(keys["/opera/gx"], bytes.Repeat([]byte{2}, 32)) {
		t.Fatalf("unexpected key mapping across %d stores", len(keys))
	}
}

func TestDecryptChromiumWithStoreKey_DoesNotReuseAnotherDirectory(t *testing.T) {
	stableKey := bytes.Repeat([]byte{1}, 32)
	gxKey := bytes.Repeat([]byte{2}, 32)
	nonce := bytes.Repeat([]byte{3}, 12)
	gxBlob := encryptAESGCMForTest(t, "v10", gxKey, nonce, append(bytes.Repeat([]byte{0}, 32), []byte("gx-session")...))
	keys := map[string][]byte{
		"/opera/stable": stableKey,
		"/opera/gx":     gxKey,
	}
	plain, ok := decryptChromiumWithStoreKey(keys, "/opera/gx", gxBlob, 24)
	if !ok || string(plain) != "gx-session" {
		t.Fatalf("unexpected fixture result, ok=%v", ok)
	}
	if _, ok := decryptChromiumWithStoreKey(keys, "/opera/stable", gxBlob, 24); ok {
		t.Fatal("stable key decrypted a GX cookie")
	}
	if _, ok := decryptChromiumWithStoreKey(keys, "/missing", gxBlob, 24); ok {
		t.Fatal("missing directory decrypted a cookie")
	}
}
