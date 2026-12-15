regfish module for Caddy
===========================

This package contains a DNS provider module for [Caddy](https://github.com/caddyserver/caddy). It can be used to manage DNS records with regfish, typically to obtain certificates through the ACME DNS challenge, wildcards included.

## API key

Create a key in the regfish dash under **Account → Security → API keys** and give it the role **DNS write** (permissions `dns:read` and `dns:write`). Do not use a key without roles: it has full access to the account, domain transfers included, and it sits on a web server.

The key covers every zone of the account. If a domain is protected by the Domain Guardian, exempt the key on the domain's protection page, otherwise every challenge record is refused.

Keep the key out of the Caddy configuration and pass it in the environment, as the examples below do. Caddy refuses to start when the key resolves to an empty value, for example because the variable is not set for the Caddy process.

## Caddy module name

```
dns.providers.regfish
```

## Config examples

For one site, in the Caddyfile:

```
example.com, *.example.com {
	tls {
		dns regfish {
			api_key {env.REGFISH_API_KEY}
		}
		propagation_delay 30s
		dns_ttl 60s
	}
}
```

For every site that gets its certificate from an ACME CA, as a global option:

```
{
	cert_issuer acme {
		dns regfish {
			api_key {env.REGFISH_API_KEY}
		}
		propagation_delay 30s
		dns_ttl 60s
	}
}
```

The shorter global option `acme_dns regfish { ... }` works as well, but takes no `propagation_delay`; see below why you want one.

In [Caddy JSON](https://caddyserver.com/docs/json/apps/tls/automation/policies/issuer/acme/), configure the ACME issuer like so:

```json
{
	"module": "acme",
	"challenges": {
		"dns": {
			"provider": {
				"name": "regfish",
				"api_key": "{env.REGFISH_API_KEY}"
			},
			"propagation_delay": "30s",
			"ttl": "60s"
		}
	}
}
```

To use the provider for every DNS operation of Caddy, not only for ACME:

```
{
	dns regfish {
		api_key {env.REGFISH_API_KEY}
	}
}
```

`api_token` is accepted as an alias for `api_key`, in the Caddyfile and in JSON. The key can also be given inline: `dns regfish {env.REGFISH_API_KEY}`.

## Propagation delay

regfish answers DNS from an anycast network. A new record reaches all nodes within seconds, but not at once. Without a delay Caddy checks the challenge record right after creating it, sees it on one node and asks the CA to validate. Let's Encrypt validates from several places, reaches nodes that do not have the record yet, and fails the challenge with `NXDOMAIN` ("During secondary validation"). With `propagation_delay 30s` Caddy waits before it checks, and issuance succeeds. Tested on 15 December 2026 against Let's Encrypt staging: without the delay the challenge failed, with 30 seconds apex and wildcard were issued in 45 seconds.

## Record TTL

Caddy sends no TTL for the challenge record unless you configure one, and regfish then applies its default of 86400 seconds (24 hours). The record is removed once the challenge has completed, but a resolver that cached it may serve the old value to the next challenge for the same name. Set `dns_ttl` (in JSON `ttl`) to keep the lifetime short, as the examples above do; regfish accepts 60 to 86400 seconds.

## Building

Build Caddy with this module using [xcaddy](https://github.com/caddyserver/xcaddy):

```
xcaddy build --with github.com/caddy-dns/regfish
```

Go 1.26 or newer is required. To pin a release, append its version: `--with github.com/caddy-dns/regfish@<version>` (see the releases on GitHub). Without a version xcaddy takes the latest commit.

## Documentation

The regfish API: <https://docs.regfish.com>. The provider underneath this module, with its record mapping and behaviour: [libdns/regfish](https://github.com/libdns/regfish).
