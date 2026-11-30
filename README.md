regfish module for Caddy
===========================

This package contains a DNS provider module for [Caddy](https://github.com/caddyserver/caddy). It can be used to manage DNS records with regfish.

## Caddy module name

```
dns.providers.regfish
```

## Config examples

To use this module for the ACME DNS challenge, [configure the ACME issuer in your Caddy JSON](https://caddyserver.com/docs/json/apps/tls/automation/policies/issuer/acme/) like so:

```json
{
	"module": "acme",
	"challenges": {
		"dns": {
			"provider": {
				"name": "regfish",
				"api_key": "REGFISH_API_KEY"
			}
		}
	}
}
```

or with the Caddyfile:

```
# globally
{
	acme_dns regfish {
		api_key {env.REGFISH_API_KEY}
	}
}
```

```
# one site
tls {
	dns regfish {
		api_key {env.REGFISH_API_KEY}
	}
}
```

`api_token` is accepted as an alias for `api_key`, in the Caddyfile and in JSON.

## Record TTL

Caddy sends no TTL for the challenge record unless you configure one, and regfish then applies its default of 86400 seconds (24 hours). The record is removed once the challenge has completed, so issuance works either way. To keep the lifetime of the challenge record short, set `dns_ttl` (regfish accepts 60 seconds or more):

```
tls {
	dns regfish {
		api_key {env.REGFISH_API_KEY}
	}
	dns_ttl 60s
}
```

## Building

Build Caddy with this module using [xcaddy](https://github.com/caddyserver/xcaddy):

```
xcaddy build --with github.com/caddy-dns/regfish
```

Go 1.26 or newer is required.
