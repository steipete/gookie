package sweetcookie

import (
	"slices"
	"testing"
)

func TestGet_BrowsersSliceKeepsCallerTail(t *testing.T) {
	browsers := []Browser{BrowserInline, BrowserInline, BrowserFirefox}
	want := slices.Clone(browsers)
	result, err := Get(t.Context(), Options{
		URL:      "https://example.com/",
		Mode:     ModeFirst,
		Browsers: browsers,
		Inline:   InlineCookies{JSON: []byte(`[{"name":"sid","value":"x","domain":"example.com","path":"/"}]`)},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(browsers, want) {
		t.Fatalf("caller slice changed to %v", browsers)
	}
	if len(result.Cookies) != 1 || len(result.Warnings) != 0 {
		t.Fatal("first match must stop after the inline source")
	}
}
