# Changelog

## Unreleased

## v0.3.1 - 2026-12-22

**Highlights:** `Get` now rejects blank selectors to prevent overly broad cookie lookups (#34). For scoped lookups, supply a valid URL or origin and the intended filters. Omit unused selectors only when you want their defaults.

- Reject blank origin, name, browser and profile entries, invalid modes and whitespace-only inline file paths before loading sources. This prevents blank selectors from falling back to broader defaults.

## v0.3.0 - 2026-12-21

**Highlights:** Discover Flatpak Chromium profiles on Linux, preserve host-only cookie scope, keep private URLs out of errors, and use Go 1.27.5 for its JSON security fix (GO-2026-7038).

- Bound outstanding Linux keyring requests, and discover Flatpak Chromium profiles after native profiles. Thanks @SebTardif (#22, #25).
- Preserve host-only cookie scope and report skipped app-bound cookies and failed snapshot sidecars. Thanks @SebTardif (#20, #26, #27).
- Omit supplied URLs from origin parse error messages to keep query parameters out of logs.
- Decrypt Windows cookie stores using their own user-data directory keys. Thanks @SebTardif (#28).
- Preserve caller browser selections, prefer live Chromium cookie databases, and make profile precedence deterministic. Thanks @SebTardif (#19, #21, #24).
- Accept empty inline cookie arrays in both JSON formats without a warning.
- Use Go 1.27.5 for development, CI, and release verification to fix reachable JSON decoding memory exhaustion (GO-2026-7038), retaining the Go 1.25 module minimum.

## v0.2.0 - 2026-12-05

**Highlights:** Discover Linux Snap Chromium profiles, improve security with Safari cookie-count validation, and update SQLite and the Go toolchain.

- Discover Linux Snap Chromium profiles after XDG profiles while preserving explicit overrides and cookie precedence. Thanks @SebTardif (#15).
- Reject negative and oversized Safari cookie counts before allocating memory, and preserve Firefox snapshot failure warnings. Thanks @SebTardif (#14, #16).
- Update SQLite to v1.59.0 and compatible dependencies while retaining Go 1.25 support; use Go 1.27.4 for development, CI, and release verification.

## v0.1.0 - 2026-10-23

**Highlights:** Discover Firefox cookies in Linux Snap, Flatpak, and XDG profiles; update SQLite and the Go toolchain.

- Discover Linux Firefox profiles from Snap, Flatpak, and XDG roots while preserving legacy cookie precedence and ignoring relative XDG roots. Thanks @SebTardif (#12).
- Make formatting checks fail when a formatter fails and ignore piped stdin when formatting repository files.
- Use patched Go 1.27.3 for development, CI, and release verification; refresh compatible format/lint tools while retaining the Go 1.25.0 module minimum.

- Move macOS CI to the Apple Silicon `xcode-27` runner and keep the macOS coverage gate enabled.

- Update the SQLite driver to v1.58.0 and its matching libc dependency; use Go 1.25.14 for development and CI while preserving Go 1.25.0 support.

## v0.0.2 - 2026-08-02

- Add Firefox Multi-Account Container metadata and preserve cookies across profile-scoped containers. Thanks @sudosubin.
- Add Dia, Comet, ChatGPT Atlas, Whale, Zen, Floorp, Waterfox, and LibreWolf browser support. Thanks @sudosubin.

## v0.0.1 - 2026-06-10

- Initial Go library for reading, filtering, and deduplicating cookies from local Chrome-family, Firefox, Safari, and inline cookie sources.
- Add Chromium cookie decryption support for macOS Keychain, Windows DPAPI, and Linux keyring backends, with read-only DB snapshotting and coverage checks.
- Add Arc browser support for macOS and Windows. Thanks @Haknt.
- Add explicit opt-in Helium browser support for macOS. Thanks @fardeenxyz.
