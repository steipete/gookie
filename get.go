package sweetcookie

import (
	"context"
	"errors"
	"net/url"
	"slices"
	"strings"
	"time"
)

// ErrNoOrigin is returned when neither URL nor Origins is set and AllowAllHosts is false.
var ErrNoOrigin = errors.New("sweetcookie: URL or Origins required (or AllowAllHosts)")

type requestOrigin struct {
	scheme string
	host   string
	path   string
}

// Get loads cookies from configured sources and returns a filtered, de-duplicated result.
func Get(ctx context.Context, opts Options) (Result, error) {
	if opts.Timeout <= 0 {
		opts.Timeout = 3 * time.Second
	}
	if opts.Mode == "" {
		opts.Mode = ModeMerge
	}

	origins, err := normalizeOrigins(opts.URL, opts.Origins, opts.AllowAllHosts)
	if err != nil {
		return Result{}, err
	}

	if opts.Mode != ModeFirst && opts.Mode != ModeMerge {
		return Result{}, errors.New("sweetcookie: Mode must be first or merge")
	}
	for _, b := range opts.Browsers {
		if strings.TrimSpace(string(b)) == "" {
			return Result{}, errors.New("sweetcookie: Browsers must not contain blank entries")
		}
	}
	for b, profile := range opts.Profiles {
		if strings.TrimSpace(string(b)) == "" || strings.TrimSpace(profile) == "" {
			return Result{}, errors.New("sweetcookie: Profiles requires a non-blank browser and profile")
		}
	}
	if in := opts.Inline; len(in.JSON) == 0 && in.Base64 == "" && in.File != "" && strings.TrimSpace(in.File) == "" {
		return Result{}, errors.New("sweetcookie: Inline.File must not be blank")
	}

	var allowlistNames map[string]struct{}
	if len(opts.Names) > 0 {
		allowlistNames = make(map[string]struct{}, len(opts.Names))
		for _, name := range opts.Names {
			name = strings.TrimSpace(name)
			if name == "" {
				return Result{}, errors.New("sweetcookie: Names must not contain blank entries")
			}
			allowlistNames[name] = struct{}{}
		}
	}

	browsers := opts.Browsers
	if len(browsers) == 0 {
		browsers = DefaultBrowsers()
	}
	// Compact clears the tail of the backing array. Copy first so the caller's slice stays intact.
	browsers = slices.Compact(slices.Clone(browsers))

	var result Result
	add := func(cookies []Cookie, err error) {
		if err != nil {
			result.Warnings = append(result.Warnings, err.Error())
			return
		}
		filtered := filterCookies(origins, allowlistNames, opts.IncludeExpired, cookies)
		result.Cookies = append(result.Cookies, filtered...)
	}

	if inlineAny(opts.Inline) {
		add(readInlineCookies(opts.Inline))
	}
	for _, b := range browsers {
		if opts.Mode == ModeFirst && len(result.Cookies) > 0 {
			break
		}
		cookies, warnings, err := readFromBrowser(ctx, b, origins, opts)
		result.Warnings = append(result.Warnings, warnings...)
		add(cookies, err)
	}
	result.Cookies = dedupeCookies(result.Cookies)
	return result, nil
}

// Keep the parse cause available through errors.As without printing the URL.
type originError struct {
	field string
	cause error
}

func (e *originError) Error() string { return "sweetcookie: invalid " + e.field }
func (e *originError) Unwrap() error { return e.cause }

func normalizeOrigins(urlStr string, originStrs []string, allowAllHosts bool) ([]requestOrigin, error) {
	origins := make([]requestOrigin, 0, 1+len(originStrs))
	add := func(raw, field string) error {
		u, err := url.Parse(raw)
		if err != nil {
			return &originError{field: field, cause: err}
		}
		if u.Scheme == "" || u.Hostname() == "" {
			return errors.New("sweetcookie: " + field + " must include scheme and host")
		}
		origins = append(origins, requestOrigin{
			scheme: strings.ToLower(u.Scheme),
			host:   normalizeHost(u.Hostname()),
			path:   normalizePath(u.EscapedPath()),
		})
		return nil
	}
	if urlStr != "" {
		if err := add(urlStr, "URL"); err != nil {
			return nil, err
		}
	}
	for _, raw := range originStrs {
		if raw = strings.TrimSpace(raw); raw == "" {
			return nil, errors.New("sweetcookie: Origins must not contain blank entries")
		}
		if err := add(raw, "Origins"); err != nil {
			return nil, err
		}
	}
	if len(origins) == 0 && !allowAllHosts {
		return nil, ErrNoOrigin
	}
	return origins, nil
}
