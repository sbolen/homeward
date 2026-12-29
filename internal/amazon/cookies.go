package amazon

import (
	"encoding/json"
	"fmt"
	"strings"
)

// ParseAndPrepareCookies extracts the minimal set of session cookies required
// by the Amazon Photos web client. It accepts a raw Cookie request header, a
// "Copy as cURL" request copied from developer tools, a JSON object of
// name/value pairs, or a browser-extension JSON array containing
// {name, value} objects.
func ParseAndPrepareCookies(site Site, input string) (map[string]string, error) {
	all, err := parseCookieInput(input)
	if err != nil {
		return nil, err
	}
	if len(all) == 0 {
		return nil, fmt.Errorf("no cookies found. Paste the Cookie request header, Copy as cURL output, or a JSON cookie export from a signed-in Amazon Photos request.")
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
	if len(raw) >= len("cookie:") && strings.EqualFold(raw[:len("cookie:")], "cookie:") {
		raw = strings.TrimSpace(raw[len("cookie:"):])
	}
	if raw == "" {
		return nil, nil
	}
	if looksLikeCurlCommand(raw) {
		return parseCurlCookies(raw)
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

	return parseCookiePairs(raw), nil
}

func parseCookiePairs(raw string) map[string]string {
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
	return out
}

func looksLikeCurlCommand(raw string) bool {
	lower := strings.ToLower(raw)
	if lower == "curl" || lower == "curl.exe" {
		return true
	}
	for _, prefix := range []string{"curl ", "curl\t", "curl\r", "curl\n", "curl.exe "} {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	return false
}

// parseCurlCookies extracts the Cookie header from a browser "Copy as cURL"
// command. It accepts Chrome, Firefox, and Safari output (with or without bash
// line continuations) as well as Chrome's Windows cmd variant.
func parseCurlCookies(raw string) (map[string]string, error) {
	normalized := raw
	normalized = strings.ReplaceAll(normalized, "^\r\n", " ")
	normalized = strings.ReplaceAll(normalized, "^\n", " ")
	normalized = strings.ReplaceAll(normalized, "^\r", " ")
	normalized = strings.ReplaceAll(normalized, "^\"", "\"")
	normalized = strings.ReplaceAll(normalized, "\\\r\n", " ")
	normalized = strings.ReplaceAll(normalized, "\\\n", " ")
	normalized = strings.ReplaceAll(normalized, "\\\r", " ")

	tokens, err := splitShellWords(normalized)
	if err != nil {
		return nil, fmt.Errorf("that looks like a cURL command, but it could not be parsed: %w", err)
	}

	var cookieValues []string
	for i := 1; i < len(tokens); i++ {
		token := tokens[i]
		switch {
		case token == "-b" || token == "--cookie":
			if i+1 < len(tokens) {
				cookieValues = append(cookieValues, tokens[i+1])
				i++
			}
		case strings.HasPrefix(token, "--cookie="):
			cookieValues = append(cookieValues, strings.TrimPrefix(token, "--cookie="))
		case strings.HasPrefix(token, "-b") && len(token) > 2:
			cookieValues = append(cookieValues, strings.TrimPrefix(token, "-b"))
		case token == "-H" || token == "--header":
			if i+1 < len(tokens) {
				if cookie, ok := cookieHeaderValue(tokens[i+1]); ok {
					cookieValues = append(cookieValues, cookie)
				}
				i++
			}
		case strings.HasPrefix(strings.ToLower(token), "--header="):
			if cookie, ok := cookieHeaderValue(strings.TrimPrefix(token, "--header=")); ok {
				cookieValues = append(cookieValues, cookie)
			}
		case strings.HasPrefix(strings.ToLower(token), "cookie:"):
			if cookie, ok := cookieHeaderValue(token); ok {
				cookieValues = append(cookieValues, cookie)
			}
		}
	}
	if len(cookieValues) == 0 {
		return nil, fmt.Errorf("that looks like a cURL command, but it has no Cookie header. Copy the request again with Copy as cURL, or paste the Cookie request header instead.")
	}
	return parseCookiePairs(strings.Join(cookieValues, "; ")), nil
}

func cookieHeaderValue(header string) (string, bool) {
	header = strings.TrimSpace(header)
	if len(header) < len("cookie:") || !strings.EqualFold(header[:len("cookie:")], "cookie:") {
		return "", false
	}
	return strings.TrimSpace(header[len("cookie:"):]), true
}

func splitShellWords(input string) ([]string, error) {
	var tokens []string
	var current strings.Builder
	inToken := false
	flush := func() {
		if inToken {
			tokens = append(tokens, current.String())
			current.Reset()
			inToken = false
		}
	}

	for i := 0; i < len(input); i++ {
		switch c := input[i]; c {
		case ' ', '\t', '\n', '\r':
			flush()
		case '\'':
			inToken = true
			end := strings.IndexByte(input[i+1:], '\'')
			if end < 0 {
				return nil, fmt.Errorf("unterminated single quote")
			}
			current.WriteString(input[i+1 : i+1+end])
			i += end + 1
		case '"':
			inToken = true
			i++
			closed := false
			for i < len(input) {
				ch := input[i]
				if ch == '"' {
					closed = true
					break
				}
				if ch == '\\' && i+1 < len(input) {
					next := input[i+1]
					switch next {
					case '"', '\\', '$', '`':
						current.WriteByte(next)
						i += 2
						continue
					case '\n':
						i += 2
						continue
					}
				}
				current.WriteByte(ch)
				i++
			}
			if !closed {
				return nil, fmt.Errorf("unterminated double quote")
			}
		case '\\':
			inToken = true
			if i+1 < len(input) {
				i++
				current.WriteByte(input[i])
			}
		default:
			inToken = true
			current.WriteByte(c)
		}
	}
	flush()
	return tokens, nil
}
