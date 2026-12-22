# sweetcookie

[![CI](https://img.shields.io/github/actions/workflow/status/steipete/sweetcookie/ci.yml?branch=main&style=flat-square&label=ci)](https://github.com/steipete/sweetcookie/actions/workflows/ci.yml)
[![GitHub release](https://img.shields.io/github/v/release/steipete/sweetcookie?style=flat-square)](https://github.com/steipete/sweetcookie/releases/latest)
[![Go](https://img.shields.io/badge/Go-1.25%2B-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev/)
[![License](https://img.shields.io/github/license/steipete/sweetcookie?style=flat-square)](LICENSE)

Sweetcookie is a Go library for local tools that read, decrypt, filter, and deduplicate cookies from Chromium-family browsers, Firefox-family browsers, Safari on macOS, and JSON input. It reads local browser state and may trigger keychain or keyring prompts, so it is intended for CLI helpers, development scripts, and test harnesses on macOS, Windows, and Linux rather than servers.

## Install

```sh
go get github.com/steipete/sweetcookie@latest
```

Sweetcookie requires Go 1.25 or newer.

## Quick start

This example uses an inline cookie so it runs without browser access while exercising the same origin filtering and result API:

```go
package main

import (
	"context"
	"fmt"

	"github.com/steipete/sweetcookie"
)

func main() {
	result, err := sweetcookie.Get(context.Background(), sweetcookie.Options{
		URL:      "https://example.com/account",
		Browsers: []sweetcookie.Browser{sweetcookie.BrowserInline},
		Inline: sweetcookie.InlineCookies{JSON: []byte(
			`[{"name":"session","value":"ready","domain":"example.com","path":"/"}]`,
		)},
	})
	if err != nil {
		panic(err)
	}

	fmt.Printf("Matches: %d\n", len(result.Cookies))
}
```

```console
$ go run .
Matches: 1
```

For browser profiles, omit `Inline` and `Browsers` to try the default browser order, or choose sources explicitly:

```go
result, err := sweetcookie.Get(context.Background(), sweetcookie.Options{
	URL:      "https://example.com/",
	Names:    []string{"session", "csrf"},
	Browsers: []sweetcookie.Browser{sweetcookie.BrowserChrome, sweetcookie.BrowserFirefox},
	Mode:     sweetcookie.ModeMerge,
})
```

`result.Cookies` contains matching cookies and their source metadata. Browser-specific failures are returned in `result.Warnings` so one unavailable profile does not prevent other sources from succeeding.

## Supported browsers

| Browsers | Platforms |
| --- | --- |
| Chrome, Chromium, Microsoft Edge, Brave, Vivaldi, Opera, Whale | macOS, Windows, Linux |
| Arc, Comet | macOS, Windows |
| Dia, ChatGPT Atlas | macOS |
| Helium | macOS; explicit opt-in |
| Firefox, Zen, Floorp, Waterfox, LibreWolf | macOS, Windows, Linux |
| Safari | macOS |

Helium requires explicit selection. Linux Firefox discovery checks the legacy `~/.mozilla/firefox` root first, then Snap, Flatpak, and XDG configuration roots; duplicate cookies keep legacy precedence. `XDG_CONFIG_HOME` must be absolute, otherwise `~/.config` is used. Firefox Multi-Account Container metadata is exposed through `Cookie.Container`: `ID` is Firefox's `userContextId`, and `Name` comes from `containers.json`. Cookies from different containers remain distinct.

Linux Chromium discovery checks native profiles before Snap Chromium and Flatpak Chrome/Chromium roots, preserving native cookie precedence. Explicit profile and database overrides still take priority.

## Selecting cookies and profiles

`Get` matches stored host-only cookies to the exact host and leading-dot domain cookies to subdomains. It matches cookie domains, paths, secure schemes, names, and expiry against the requested origins. IP addresses also match exactly.

| Option | Purpose |
| --- | --- |
| `URL`, `Origins` | Select cookies for one or more destinations. |
| `Names` | Limit results to specific cookie names. |
| `Browsers` | Set the source order; an empty list uses `DefaultBrowsers()`. |
| `Profiles` | Select a profile name, profile directory, or cookie database per browser. |
| `ModeMerge` | Read all requested sources and deduplicate the result. |
| `ModeFirst` | Stop after the first source that returns cookies. |
| `Inline` | Read cookie JSON from bytes, base64, or a file before browser profiles. |
| `IncludeExpired` | Keep expired cookies in the result. |
| `AllowAllHosts` | Permit calls without `URL` or `Origins`. |
| `Timeout` | Limit operating-system credential helper calls. |

Omit a profile override to use the default profile. Empty name lists allow all names. Blank entries in `Origins`, `Names`, `Browsers` or `Profiles` return an error before any source is read, even with `AllowAllHosts`. An omitted mode defaults to `ModeMerge`. To select a file, provide a non-blank path in `Inline.File`.

Inline input accepts either a cookie array or an object with a `cookies` array. Both `[]` and `{"cookies":[]}` mean an empty list. A missing or null `cookies` field produces a warning. Use it when a browser database is locked or an encryption scheme is unavailable. The full API is documented on [pkg.go.dev](https://pkg.go.dev/github.com/steipete/sweetcookie).

Origin parse error messages omit the supplied URL. The underlying `*url.Error` remains available through `errors.As` and may contain private query parameters. Avoid logging it or the returned cookie values.

## Browser access

Sweetcookie snapshots Chromium and Firefox cookie databases together with their WAL sidecars before reading, so the original browser data stays untouched. Chromium discovery respects the migration checkpoint when both legacy and Network cookie stores exist.

Chromium cookie decryption follows each platform's credential system:

- On macOS, it reads the browser's Safe Storage password from Keychain and derives the legacy AES-128-CBC key.
- On Windows, it unwraps each user-data directory's master key from `Local State` with DPAPI and decrypts AES-256-GCM values.
- On Linux, GNOME uses bounded `go-keyring` and Safe Storage service/account lookups. KDE uses `kwallet-query` with `dbus-send`.

On macOS and Linux, per-browser environment variables such as `GOOKIE_CHROME_SAFE_STORAGE_PASSWORD` and `GOOKIE_HELIUM_SAFE_STORAGE_PASSWORD` can supply the Safe Storage password for deterministic local tooling. Some recent Chromium builds on Windows use app-bound encryption that requires additional OS-specific access; `Get` reports skipped app-bound `v20` values once; use inline cookies when those values cannot be decrypted.

Safari reads `Cookies.binarycookies` on macOS. Profile paths can be overridden through `Options.Profiles` when automatic discovery does not match the desired browser profile.

## Development

```sh
go test ./...
make ci
```

`make ci` checks formatting, lint, tests, and the 90% macOS coverage threshold.
On Linux and Windows, run `make fmt-check lint test`; the cross-platform CI runs
those checks while macOS enforces the coverage threshold.
Development, CI, and release verification use the patched Go 1.27.5 toolchain. CI tests
macOS 27 (`xcode-27`), Windows, and Linux. The module retains Go 1.25.0 as its supported
source minimum.

## License

MIT. See [LICENSE](LICENSE).

## Releases

See [RELEASING.md](RELEASING.md) for the signed-tag GitHub release workflow and its no-publish rehearsal.
