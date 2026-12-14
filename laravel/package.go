// Package laravel installs PHP's MobileDetectServiceProvider equivalents
// for Laravel for Go.
package laravel

import (
	"context"
	"slices"

	"github.com/bowerbird-si/goblade-mobile-detect"
	"github.com/bowerbird-si/goblade-mobile-detect/internal/bladeopt"
	blade "github.com/bowerbird-si/goblade/laravel"
	framework "go.laravel.com"
	"go.laravel.com/web"
)

// BladeOption attaches the PHP Blade directives to blade.Package, for example
// blade.Package(laravel.BladeOption()). When using this option directly, add
// Middleware to the routes that read request headers.
func BladeOption() blade.Option {
	return bladeopt.Combine(
		blade.WithPrecompiler(mobiledetect.Rewrite),
		blade.WithExtensions(mobiledetect.Helpers()),
	)
}

// Package installs Blade with the mobile directives and adds Middleware to
// the web and API stacks, for example framework.Options{Packages: []framework.Package{laravel.Package()}}.
// Use it in place of blade.Package in app options.
func Package(opts ...blade.Option) framework.Package {
	return registration{slices.Clone(opts)}
}

type registration struct{ options []blade.Option }

func (p registration) Register(app *framework.Registrar) error {
	opts := append([]blade.Option{BladeOption()}, p.options...)
	if err := blade.Package(opts...).Register(app); err != nil {
		return err
	}
	app.Middleware(func(m *framework.Middleware) {
		m.Web.Prepend(Middleware{})
		m.API.Prepend(Middleware{})
	})
	return nil
}

// Middleware reads the HTTP headers once and binds Mobile Detect for the
// lifetime of the Laravel request context.
type Middleware struct{}

// Handle binds the request's detector before passing control to next.
func (Middleware) Handle(r *web.Request, next web.Next) *web.Response {
	return next(r.WithContext(WithRequest(r.Context(), r)))
}

// WithRequest binds Mobile Detect for a bare route, custom middleware or a
// render outside the application's normal web and API middleware stacks.
func WithRequest(ctx context.Context, r *web.Request) context.Context {
	if r == nil {
		return mobiledetect.WithDetector(ctx, nil)
	}
	return mobiledetect.WithDetector(ctx, mobiledetect.FromRequest(r.Request))
}

// FromContext returns the request-scoped equivalent of PHP's MobileDetect
// facade. Missing middleware or request context gives the empty detector.
func FromContext(ctx context.Context) *mobiledetect.Detector {
	return mobiledetect.FromContext(ctx)
}
