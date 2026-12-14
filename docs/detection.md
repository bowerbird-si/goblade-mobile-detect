# Detection

Build one detector per request to reuse its mobile and tablet results. Query specific device, operating system or browser rules when a broad verdict is insufficient.

```go
d := mobiledetect.FromHeaders(
	mobiledetect.Header{Name: "User-Agent", Value: "Mozilla/5.0 (Linux; Android 14) Chrome/124.0 Mobile"},
)
android := d.Is("AndroidOS")
```

Use `FromUserAgent(ua)` for a single string or `FromRequest(r)` for an
`*http.Request`. When `FromHeadersAndUserAgent(ua, headers...)` gets an explicit
nonempty User-Agent other than `"0"`, it uses that value and keeps the separate
header facts. An empty detector gives false for mobile and tablet.

## Header order and precedence

| Input | Effect |
| --- | --- |
| User-Agent and the seven fallback fields returned by `UAHeaders()` | Nonempty values other than `"0"` are joined in list order with spaces, then trimmed and cut to 500 bytes |
| `Accept` | When present, only its case-sensitive WML, RIM or Opera marker checks decide the header-only mobile verdict |
| Other fields returned by `MobileHeaders()` | Presence is enough for the listed profile and gateway fields. `Ua-Cpu` must contain uppercase `ARM` |
| Any `CloudFront-*` field | Supplies the synthetic User-Agent `Amazon CloudFront` when no UA field provides a value |
| `CloudFront-Is-Mobile-Viewer` and `CloudFront-Is-Tablet-Viewer` | With the exact prepared UA `Amazon CloudFront`, a value of `true` sets its respective verdict |

Field names match case-insensitively with either hyphens or underscores.
Duplicate fields supplied to `FromHeaders` use the last value. Parsed HTTP
requests use the last value in each header slice. For duplicate map keys
spelled differently, the lexically greatest spelling wins.

## Read results

| Go | Result |
| --- | --- |
| `IsMobile()` | Mobile viewer flag, mobile header signal or match in the phone, tablet, operating system or browser groups |
| `IsTablet()` | Tablet viewer flag or tablet rule match |
| `Is(key)` | Match against a named rule in one of the five rule groups, ignoring ASCII case |
| `MatchingRules()` | All matching keys in upstream rule order |
| `UserAgent()` | Prepared byte string and a presence flag |
| `CheckHTTPHeadersForMobile()` | Header-only verdict before CloudFront viewer flags and detection rules |

CloudFront's flags are independent, so a tablet-only viewer flag can yield
`IsTablet() == true` with `IsMobile() == false`. User-Agent detection reflects
the pinned Mobile Detect rules. A new device can present itself as one the rules
already know, including a tablet using its browser's desktop mode.
