package sweetcookie

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"time"
)

func inlineAny(in InlineCookies) bool {
	return len(in.JSON) > 0 || in.Base64 != "" || in.File != ""
}

type inlinePayload struct {
	Cookies []inlineCookie `json:"cookies"`
}

type inlineCookie struct {
	Name     string `json:"name"`
	Value    string `json:"value"`
	Domain   string `json:"domain"`
	Path     string `json:"path"`
	Secure   bool   `json:"secure"`
	HTTPOnly bool   `json:"httpOnly"`
	SameSite string `json:"sameSite"`
	Expires  any    `json:"expires"`
}

func readInlineCookies(in InlineCookies) ([]Cookie, error) {
	raw, err := readInlineBytes(in)
	if err != nil {
		return nil, err
	}
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return nil, errors.New("sweetcookie: inline cookies empty")
	}

	var payload inlinePayload
	if raw[0] == '{' {
		if err := json.Unmarshal(raw, &payload); err != nil {
			return nil, err
		}
		if payload.Cookies == nil {
			return nil, errors.New("sweetcookie: expected a cookies array")
		}
	} else if err := json.Unmarshal(raw, &payload.Cookies); err != nil {
		return nil, err
	}

	if len(payload.Cookies) == 0 {
		return nil, nil
	}
	out := make([]Cookie, len(payload.Cookies))
	for i, c := range payload.Cookies {
		out[i] = Cookie{
			Name:     c.Name,
			Value:    c.Value,
			Domain:   c.Domain,
			Path:     c.Path,
			Secure:   c.Secure,
			HTTPOnly: c.HTTPOnly,
			SameSite: normalizeSameSite(c.SameSite),
			Expires:  parseInlineExpires(c.Expires),
			Source:   Source{Browser: BrowserInline},
		}
	}
	return out, nil
}

func readInlineBytes(in InlineCookies) ([]byte, error) {
	switch {
	case len(in.JSON) > 0:
		return in.JSON, nil
	case in.Base64 != "":
		return base64.StdEncoding.DecodeString(in.Base64)
	case in.File != "":
		return os.ReadFile(in.File)
	default:
		return nil, errors.New("sweetcookie: no inline cookie source provided")
	}
}

func parseInlineExpires(value any) *time.Time {
	switch v := value.(type) {
	case float64:
		if sec := int64(v); sec > 0 {
			t := time.Unix(sec, 0).UTC()
			return &t
		}
	case string:
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			utc := t.UTC()
			return &utc
		}
	}
	return nil
}

func normalizeSameSite(v string) SameSite {
	switch v {
	case "Strict", "strict":
		return SameSiteStrict
	case "Lax", "lax":
		return SameSiteLax
	case "None", "none", "NoRestriction", "no_restriction":
		return SameSiteNone
	default:
		return ""
	}
}
