package regfish

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
	regfish "github.com/libdns/regfish"
)

// Provider lets Caddy read and manipulate DNS records hosted by this DNS provider.
type Provider struct{ *regfish.Provider }

func init() {
	caddy.RegisterModule(Provider{})
}

// CaddyModule returns the Caddy module information.
func (Provider) CaddyModule() caddy.ModuleInfo {
	return caddy.ModuleInfo{
		ID:  "dns.providers.regfish",
		New: func() caddy.Module { return &Provider{new(regfish.Provider)} },
	}
}

// Provision sets up the module. Implements caddy.Provisioner.
//
// It resolves placeholders in the API key and refuses an empty key, so that a
// missing environment variable stops `caddy validate` and `caddy run` instead
// of surfacing hours later as a failed certificate issuance.
func (p *Provider) Provision(ctx caddy.Context) error {
	p.Provider.APIToken = caddy.NewReplacer().ReplaceAll(p.Provider.APIToken, "")
	if strings.TrimSpace(p.Provider.APIToken) == "" {
		return fmt.Errorf("regfish: the API key is empty; if it comes from a placeholder such as {env.REGFISH_API_KEY}, check that the variable is set for the Caddy process")
	}
	return nil
}

// UnmarshalJSON reads the module configuration. The API key is accepted under
// "api_token" and "api_key". "APIToken" is accepted as well: it was the only
// working key before the provider carried a JSON tag, so configurations written
// for earlier versions keep working. Unknown keys are rejected, as Caddy does
// for every module.
func (p *Provider) UnmarshalJSON(data []byte) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	if p.Provider == nil {
		p.Provider = new(regfish.Provider)
	}

	seen := false
	for key, value := range fields {
		switch key {
		case "api_token", "api_key", "APIToken":
			var token string
			if err := json.Unmarshal(value, &token); err != nil {
				return fmt.Errorf("regfish: %s must be a string", key)
			}
			if seen && token != p.Provider.APIToken {
				return fmt.Errorf("regfish: the API key is configured more than once with different values")
			}
			p.Provider.APIToken = token
			seen = true
		default:
			return fmt.Errorf("regfish: unknown field %q", key)
		}
	}
	return nil
}

// UnmarshalCaddyfile sets up the DNS provider from Caddyfile tokens. Syntax:
//
//	regfish {
//	    api_key <api_key>
//	}
func (p *Provider) UnmarshalCaddyfile(d *caddyfile.Dispenser) error {
	for d.Next() {
		if d.NextArg() {
			p.Provider.APIToken = d.Val()
		}
		if d.NextArg() {
			return d.ArgErr()
		}
		for nesting := d.Nesting(); d.NextBlock(nesting); {
			switch d.Val() {
			case "api_key", "api_token":
				if p.Provider.APIToken != "" {
					return d.Err("API token already set")
				}
				if d.NextArg() {
					p.Provider.APIToken = d.Val()
				}
				if d.NextArg() {
					return d.ArgErr()
				}
			default:
				// The value is not echoed: a key written without "api_key"
				// in front of it would otherwise end up in the error message.
				return d.Err("unrecognized subdirective; expected api_key")
			}
		}
	}
	if p.Provider.APIToken == "" {
		return d.Err("missing API token")
	}
	return nil
}

// Interface guards
var (
	_ caddyfile.Unmarshaler = (*Provider)(nil)
	_ caddy.Provisioner     = (*Provider)(nil)
	_ json.Unmarshaler      = (*Provider)(nil)
)
