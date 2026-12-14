# Laravel for Go

Register the package with your application to install the Blade directives and bind a detector to requests through the web and API middleware stacks.

```go
import (
	detect "github.com/bowerbird-si/goblade-mobile-detect/laravel"
	blade "github.com/bowerbird-si/goblade/laravel"
	framework "go.laravel.com"
)

opts := framework.Options{
	Packages: []framework.Package{
		detect.Package(blade.WithFS(views)),
	},
}
```

Use the package in place of `blade.Package`. Here `views` is the application's
embedded filesystem rooted at the Blade views directory. The regular GoBlade
Laravel option to use the on-disk views while debugging also applies.

## In handlers and templates

Read the detector with `detect.FromContext(r)` or render through
`blade.View(r, "home", data).ToResponse()`. The `*web.Request` implements
`context.Context`; a context derived from it also carries the detector. No
template data entry is needed.

## Existing Blade installations and bare routes

Use `blade.Package(detect.BladeOption())` to install the Blade pieces only.
Attach `detect.Middleware{}` to the routes that need device detection. For a
single bare route, bind the detector when rendering.

```go
func show(r *web.Request) *web.Response {
	ctx := detect.WithRequest(r.Context(), r)
	return blade.View(ctx, "home", nil).ToResponse()
}
```

A command or background job without a request context gets the empty detector.
The Laravel adapter has one custom precompiler slot. If you provide a
`blade.WithPrecompiler` option to `detect.Package`, call
`mobiledetect.Rewrite` in your precompiler to keep the mobile tags. The
package registers the helpers with Blade.
