package amazon

import (
	"encoding/json"
	"fmt"
	"strings"
)

// ParseAndPrepareCookies extracts the minimal set of session cookies required
// by the Amazon Photos web client. It accepts a raw Cookie request header, a
// JSON object of name/value pairs, or a browser-extension JSON array
// containing {name, value} objects.
func ParseAndPrepareCookies(site Site, input string) (map[string]string, error) {
	all, err := parseCookieInput(input)
	if err != nil {
		return nil, err
	}
	if len(all) == 0 {
		return nil, fmt.Errorf("no cookies found. Paste the full Cookie request header from a signed-in Amazon Photos request.")
	}

	// US cookie names migrated from underscores to hyphens. Accept both and
	// store the hyphenated spelling the current web app uses.
	for k, v := range all {
		if strings.HasSuffix(k, "_main") {
			all[strings.TrimSuffix(k, "_main")+"-main"] = v
		}
	}

	required := []string{"session-id", site.ubidCookie(), site.atCookie()}
	out := make(map[string]string, len(required))
	var missing []string
	for _, name := range required {
		v := strings.TrimSpace(all[name])
		if v == "" {
			missing = append(missing, name)
			continue
		}
		out[name] = v
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("this %s session is missing %s. Expected cookies named %s.", site.Host(), strings.Join(missing, ", "), site.DescribeCookies())
	}
	return out, nil
}

func parseCookieInput(input string) (map[string]string, error) {
	raw := strings.TrimSpace(input)
	raw = strings.TrimPrefix(raw, "Cookie:")
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}

	switch raw[0] {
	case '{':
		var obj map[string]any
		if err := json.Unmarshal([]byte(raw), &obj); err != nil {
			return nil, fmt.Errorf("that input looks like JSON, but it could not be parsed as a cookie object")
		}
		out := make(map[string]string, len(obj))
		for k, v := range obj {
			if s, ok := v.(string); ok {
				out[strings.TrimSpace(k)] = strings.TrimSpace(s)
			}
		}
		return out, nil
	case '[':
		var arr []struct {
			Name  string `json:"name"`
			Value string `json:"value"`
		}
		if err := json.Unmarshal([]byte(raw), &arr); err != nil {
			return nil, fmt.Errorf("that input looks like a browser cookie export, but it could not be parsed")
		}
		out := make(map[string]string, len(arr))
		for _, c := range arr {
			if c.Name != "" {
				out[strings.TrimSpace(c.Name)] = strings.TrimSpace(c.Value)
			}
		}
		return out, nil
	}

	out := make(map[string]string)
	for _, part := range strings.Split(raw, ";") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		name, value, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		out[name] = strings.TrimSpace(value)
	}
	return out, nil
}
