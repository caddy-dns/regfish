package regfish

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/caddyserver/caddy/v2"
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

// TestJSONConfig covers the keys the module accepts for the API key. It
// decodes the way Caddy does: strictly, into a module created by New.
func TestJSONConfig(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantToken string
		wantErr   bool
	}{
		{name: "api_key", input: `{"api_key": "secret"}`, wantToken: "secret"},
		{name: "api_token", input: `{"api_token": "secret"}`, wantToken: "secret"},
		{name: "key of earlier versions", input: `{"APIToken": "secret"}`, wantToken: "secret"},
		{name: "same value under two keys", input: `{"api_key": "secret", "api_token": "secret"}`, wantToken: "secret"},
		{name: "different values under two keys", input: `{"api_key": "one", "api_token": "two"}`, wantErr: true},
		{name: "unknown key", input: `{"api_key": "secret", "zone": "example.com"}`, wantErr: true},
		{name: "wrong type", input: `{"api_key": 42}`, wantErr: true},
		{name: "empty object", input: `{}`, wantToken: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			module := Provider{}.CaddyModule().New()
			err := caddy.StrictUnmarshalJSON([]byte(tt.input), module)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected an error, got none")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got := module.(*Provider).Provider.APIToken; got != tt.wantToken {
				t.Fatalf("expected token %q, got %q", tt.wantToken, got)
			}
		})
	}
}

// TestJSONIntoZeroValue makes sure decoding does not depend on New having
// allocated the embedded provider.
func TestJSONIntoZeroValue(t *testing.T) {
	var p Provider
	if err := json.Unmarshal([]byte(`{"api_key": "secret"}`), &p); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Provider == nil || p.Provider.APIToken != "secret" {
		t.Fatalf("unexpected result: %+v", p.Provider)
	}
}

// TestCaddyfileRoundTrip follows a Caddyfile configuration to the running
// module: Caddy encodes the parsed provider as JSON and decodes it again.
func TestCaddyfileRoundTrip(t *testing.T) {
	parsed := &Provider{new(libregfish.Provider)}
	if err := parsed.UnmarshalCaddyfile(caddyfile.NewTestDispenser("regfish {\n\tapi_key secret\n}")); err != nil {
		t.Fatalf("UnmarshalCaddyfile: %v", err)
	}
	encoded, err := json.Marshal(parsed)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(encoded) != `{"api_token":"secret"}` {
		t.Fatalf("unexpected encoding %s", encoded)
	}

	module := Provider{}.CaddyModule().New()
	if err := caddy.StrictUnmarshalJSON(encoded, module); err != nil {
		t.Fatalf("decoding the encoded module: %v", err)
	}
	if got := module.(*Provider).Provider.APIToken; got != "secret" {
		t.Fatalf("expected token %q, got %q", "secret", got)
	}
}
