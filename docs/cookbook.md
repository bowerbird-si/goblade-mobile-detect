# Cookbook

Use device detection to select presentation on the server and keep the result consistent when multiple requests share the same rendered HTML.

## Offer an app link by operating system

Install the [Blade option](getting-started.md) or [Laravel package](laravel.md).
Use the same page for both stores and render a general download link for
visitors with other operating systems.

```blade
@os("AndroidOS")
    <a href="/download/android">Get the Android app</a>
@elseif(mobile_detect.is("iOS"))
    <a href="/download/ios">Get the iOS app</a>
@else
    <a href="/download">See downloads</a>
@endos
```

## Cache a page by the verdicts it uses

This page only uses `@tablet` and `@mobile`, so its cache key needs the two
booleans. Build the key before rendering with the same detector.

```go
d := mobiledetect.FromRequest(r)
key := fmt.Sprintf("home:v1:mobile=%t:tablet=%t", d.IsMobile(), d.IsTablet())
ctx := mobiledetect.WithDetector(r.Context(), d)
html, err := engine.Render("home", nil, goblade.WithContext(ctx))
// Store html under key after a successful render.
```

If the template also uses `@ios` or `@os("AndroidOS")`, include those
booleans in the key as well. A cache varying only on User-Agent can mix
different results for the same User-Agent when other headers differ.
