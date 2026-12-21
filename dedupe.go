package sweetcookie

import "strconv"

func dedupeCookies(cookies []Cookie) []Cookie {
	if len(cookies) == 0 {
		return nil
	}

	seen := make(map[string]struct{}, len(cookies))
	out := make([]Cookie, 0, len(cookies))
	for _, c := range cookies {
		hostScope := "0"
		if c.hostOnly {
			hostScope = "1"
		}
		key := c.Name + "\x00" + c.Domain + "\x00" + c.Path + "\x00" + hostScope + "\x00" + strconv.Itoa(c.Container.ID)
		if c.Container.ID != 0 {
			containerScope := c.Source.StorePath
			if containerScope == "" {
				containerScope = c.Source.Profile
			}
			key += "\x00" + containerScope
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, c)
	}
	return out
}
