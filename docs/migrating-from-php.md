# Migrating from PHP

Map riverskies/laravel-mobile-detect's Blade tags, facade and request binding to Go. The migration keeps detection rules and moves mutable PHP state into per-request contexts.

## Migrate a Blade template

```blade
@mobile
    <a href="{{ $appUrl }}">Open mobile view</a>
@elsemobile
    @if(MobileDetect::is('AndroidOS'))
        <span>Android tablet</span>
    @endif
@endmobile
```

In a GoBlade `.blade.html` file, change the expression syntax and leave the
device tags in place.

```blade
@mobile
    <a href="{{ appUrl }}">Open mobile view</a>
@elsemobile
    @if(mobile_detect.is("AndroidOS"))
        <span>Android tablet</span>
    @endif
@endmobile
```

Use `@foreach (item in items)` for a PHP foreach block. The eight families and
alternate tags are listed in [Directives](directives.md). As in PHP,
`@android` never matches. Prefer `@os("AndroidOS")` for Android.

## Migrate the request detector

| PHP | Go |
| --- | --- |
| `MobileDetectServiceProvider` and automatic discovery | Explicit `detect.Package(...)` in Laravel for Go |
| `app('mobile-detect')`, facade accessor | `detect.FromContext(r)`; outside Laravel use `mobiledetect.FromContext(ctx)` |
| `new MobileDetect($headers, $userAgent)` | `mobiledetect.FromHeadersAndUserAgent(ua, headers...)` |
| `setUserAgent()`, `setHttpHeaders()`, `setCfHeaders()` | Create a detector from the new values and bind it when rendering |
| `isMobile()`, `isTablet()`, `is('iPhone')` | `d.IsMobile()`, `d.IsTablet()`, `d.Is("iPhone")` |
| Optional User-Agent and header arguments to those methods | Query a newly constructed detector |
| Magic `isXxx()` methods | `d.Is("Xxx")`; utility keys work regardless of call order |
| `getUserAgent()`, `checkHttpHeadersForMobile()` | `d.UserAgent()`, `d.CheckHTTPHeadersForMobile()` |
| `getUaHttpHeaders()`, `getMobileHeaders()`, `getScriptVersion()` | `mobiledetect.UAHeaders()`, `mobiledetect.MobileHeaders()`, `mobiledetect.ScriptVersion` |
| Raw HTTP and CloudFront header getters | Read the original request's `Header` map |
| `setDetectionType()`, rule-list getters, `getMatchingRegex()` | Use `d.Is(key)` or `d.MatchingRules()` |
| `match()`, `getMatchesArray()` | The public detector accepts rule keys and returns booleans or names |
| `version()`, `getProperties()`, `prepareVersionNo()`, `mobileGrade()` and their constants | Outside the device classification API |

## Template differences

- A directive inside a quoted echo stays literal. Laravel PHP can expand a
  closing tag there.
- A tag immediately after a word stays literal in GoBlade. Add whitespace
  before the tag when moving templates.
- GoBlade expands the tags with a precompiler. The PHP directive handler types
  and their constructors have no Go classes to instantiate.

The [parity matrix](../parity.toml) lists the status and test for each upstream
ability. [Output differences](../testdata/differences.json) records the exact
PHP and Go results for the four divergent fixture cases.
