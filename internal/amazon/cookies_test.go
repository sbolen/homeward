package amazon

import (
	"strings"
	"testing"
)

func TestParseAndPrepareCookies(t *testing.T) {
	us, _ := SiteByKey("com")
	uk, _ := SiteByKey("co.uk")

	tests := []struct {
		name    string
		site    Site
		input   string
		want    map[string]string
		wantErr string
	}{
		{
			name:  "raw header picks only needed cookies",
			site:  us,
			input: "Cookie: session-id=abc; session-id-time=123; i18n-prefs=USD; ubid-main=u1; at-main=a1; lc-main=en_US",
			want:  map[string]string{"session-id": "abc", "ubid-main": "u1", "at-main": "a1"},
		},
		{
			name:  "legacy US underscore names are normalized",
			site:  us,
			input: "session-id=abc; ubid_main=u1; at_main=a1",
			want:  map[string]string{"session-id": "abc", "ubid-main": "u1", "at-main": "a1"},
		},
		{
			name:  "regional cookies",
			site:  uk,
			input: "session-id=abc; ubid-acbuk=u1; at-acbuk=a1; other=value",
			want:  map[string]string{"session-id": "abc", "ubid-acbuk": "u1", "at-acbuk": "a1"},
		},
		{
			name:  "JSON object",
			site:  us,
			input: `{"session-id":"abc","ubid-main":"u1","at-main":"a1"}`,
			want:  map[string]string{"session-id": "abc", "ubid-main": "u1", "at-main": "a1"},
		},
		{
			name:  "browser extension JSON array",
			site:  us,
			input: `[{"name":"session-id","value":"abc"},{"name":"ubid-main","value":"u1"},{"name":"at-main","value":"a1"}]`,
			want:  map[string]string{"session-id": "abc", "ubid-main": "u1", "at-main": "a1"},
		},
		{
			name: "Copy as cURL with -b",
			site: us,
			input: "curl 'https://www.amazon.com/photos' \\\n" +
				"  -H 'accept: */*' \\\n" +
				"  -b 'session-id=abc; ubid-main=u1; at-main=a1; sp-cdn=cloud' \\\n" +
				"  --compressed",
			want: map[string]string{"session-id": "abc", "ubid-main": "u1", "at-main": "a1"},
		},
		{
			name:  "Copy as cURL with Cookie header",
			site:  us,
			input: `curl 'https://www.amazon.com/drive/v1/search' -H 'Cookie: session-id=abc; ubid-main=u1; at-main=a1'`,
			want:  map[string]string{"session-id": "abc", "ubid-main": "u1", "at-main": "a1"},
		},
		{
			name:  "Copy as cURL double-quoted header with equals",
			site:  uk,
			input: `curl "https://www.amazon.co.uk/photos" --header="cookie: session-id=abc; ubid-acbuk=u1; at-acbuk=a1"`,
			want:  map[string]string{"session-id": "abc", "ubid-acbuk": "u1", "at-acbuk": "a1"},
		},
		{
			name:  "Copy as cURL Windows cmd",
			site:  us,
			input: "curl ^\"https://www.amazon.com/photos^\" ^\r\n  -H ^\"accept: */*^\" ^\r\n  -H ^\"cookie: session-id=abc; ubid-main=u1; at-main=a1^\"",
			want:  map[string]string{"session-id": "abc", "ubid-main": "u1", "at-main": "a1"},
		},
		{
			name:    "cURL without cookie header",
			site:    us,
			input:   `curl 'https://www.amazon.com/photos' -H 'accept: */*'`,
			wantErr: "no Cookie header",
		},
		{
			name:    "malformed cURL quote",
			site:    us,
			input:   `curl 'https://www.amazon.com/photos`,
			wantErr: "could not be parsed",
		},
		{
			name:    "missing regional cookie",
			site:    uk,
			input:   "session-id=abc; ubid-main=u1; at-main=a1",
			wantErr: "at-acbuk",
		},
		{
			name:    "empty input",
			site:    us,
			input:   "   ",
			wantErr: "no cookies found",
		},
		{
			name:    "malformed JSON",
			site:    us,
			input:   `{"session-id":`,
			wantErr: "could not be parsed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseAndPrepareCookies(tt.site, tt.input)
			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil", tt.wantErr)
				}
				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("expected error containing %q, got %q", tt.wantErr, err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
			for k, v := range tt.want {
				if got[k] != v {
					t.Errorf("cookie %s = %q, want %q", k, got[k], v)
				}
			}
		})
	}
}

func TestCookieHeaderIsDeterministic(t *testing.T) {
	cookies := map[string]string{"ubid-main": "u1", "session-id": "abc", "at-main": "a1"}
	got := CookieHeader(cookies)
	want := "at-main=a1; session-id=abc; ubid-main=u1"
	if got != want {
		t.Fatalf("CookieHeader = %q, want %q", got, want)
	}
}

func TestSiteLookup(t *testing.T) {
	if _, ok := SiteByKey("com"); !ok {
		t.Fatal("com should exist")
	}
	if s, ok := SiteByKey("CO.UK"); !ok || s.CookieSuffix != "uk" {
		t.Fatalf("co.uk lookup failed: %+v %v", s, ok)
	}
	if _, ok := SiteByKey("example.com"); ok {
		t.Fatal("unexpected site")
	}
}
