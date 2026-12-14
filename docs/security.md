# Security

Device detection reads untrusted HTTP headers. The prepared User-Agent has a fixed byte limit and every detection pattern runs in linear time.

## Limits

The detector reads the fields listed in [Detection](detection.md) and inspects
Accept and Ua-Cpu values in place. The server or reverse proxy limits the
total HTTP header bytes. The detector stores at most 500 bytes of the joined
User-Agent after trimming. The patterns use Go's regexp engine. The five
custom lookahead predicates scan the same bounded input. The detector emits
no header bytes into the rendered HTML.

## Application responsibilities

Use device results for presentation only. Any client can send a phone
User-Agent or CloudFront viewer flag. Apply independent authentication and
authorization for content or actions that require them. Cache device-specific
HTML by the verdicts the page uses or keep the response private.

See the [threat model](../THREAT_MODEL.md) for implementation limits and
the [security policy](../SECURITY.md) for reporting vulnerabilities.
