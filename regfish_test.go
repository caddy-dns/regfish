package regfish

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
	libregfish "github.com/libdns/regfish"
)

func TestUnmarshalCaddyfile(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantToken string
		wantErr   string
	}{
		{
			name:      "api_key in block",
			input:     "regfish {\n\tapi_key secret\n}",
			wantToken: "secret",
		},
		{
			name:      "api_token in block",
			input:     "regfish {\n\tapi_token secret\n}",
			wantToken: "secret",
		},
		{
			name:      "inline argument",
			input:     "regfish secret",
			wantToken: "secret",
		},
		{
			name:      "placeholder is kept for provisioning",
			input:     "regfish {\n\tapi_key {env.REGFISH_API_KEY}\n}",
			wantToken: "{env.REGFISH_API_KEY}",
		},
		{
			name:    "missing token",
			input:   "regfish",
			wantErr: "missing API token",
		},
		{
			name:    "empty block",
			input:   "regfish {\n}",
			wantErr: "missing API token",
		},
		{
			name:    "api_key without value",
			input:   "regfish {\n\tapi_key\n}",
			wantErr: "missing API token",
		},
		{
			name:    "too many inline arguments",
			input:   "regfish one two",
			wantErr: "wrong argument count",
		},
		{
			name:    "too many arguments for api_key",
			input:   "regfish {\n\tapi_key one two\n}",
			wantErr: "wrong argument count",
		},
		{
			name:    "token set inline and in block",
			input:   "regfish one {\n\tapi_key two\n}",
			wantErr: "API token already set",
		},
		{
			name:    "token set twice in block",
			input:   "regfish {\n\tapi_key one\n\tapi_token two\n}",
			wantErr: "API token already set",
		},
		{
			name:    "unknown subdirective",
			input:   "regfish {\n\tbogus value\n}",
			wantErr: "unrecognized subdirective 'bogus'",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &Provider{new(libregfish.Provider)}
			err := p.UnmarshalCaddyfile(caddyfile.NewTestDispenser(tt.input))

			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got none", tt.wantErr)
				}
				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("expected error containing %q, got %q", tt.wantErr, err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if p.Provider.APIToken != tt.wantToken {
				t.Fatalf("expected token %q, got %q", tt.wantToken, p.Provider.APIToken)
			}
		})
	}
}

// TestJSONConfig pins the JSON key documented in the README. Caddy decodes
// module configuration strictly, so an unknown key is a configuration error.
func TestJSONConfig(t *testing.T) {
	decode := func(input string) (*Provider, error) {
		p := &Provider{new(libregfish.Provider)}
		dec := json.NewDecoder(bytes.NewReader([]byte(input)))
		dec.DisallowUnknownFields()
		return p, dec.Decode(p)
	}

	p, err := decode(`{"APIToken": "secret"}`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Provider.APIToken != "secret" {
		t.Fatalf("expected token %q, got %q", "secret", p.Provider.APIToken)
	}

	if _, err := decode(`{"api_key": "secret"}`); err == nil {
		t.Fatal("expected an error for the unknown key api_key, got none")
	}
}
