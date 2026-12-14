package mobiledetect

import (
	"context"

	"github.com/bowerbird-si/goblade"
	"github.com/bowerbird-si/goblade-mobile-detect/internal/bladeopt"
)

type detectorKey struct{}

var emptyDetector Detector

// WithDetector binds the equivalent of PHP's app("mobile-detect") to ctx.
// Pass the result to goblade.WithContext for a standalone render.
func WithDetector(ctx context.Context, detector *Detector) context.Context {
	return context.WithValue(ctx, detectorKey{}, detector)
}

// FromContext returns the detector bound by WithDetector. Without a binding,
// it returns an empty detector, as the PHP facade does outside a request.
func FromContext(ctx context.Context) *Detector {
	if ctx != nil {
		if detector, ok := ctx.Value(detectorKey{}).(*Detector); ok && detector != nil {
			return detector
		}
	}
	return &emptyDetector
}

// Option registers the PHP MobileDetectServiceProvider's conditional tags and
// the mobile_detect helpers. Pass it to goblade.New. Each render reads its
// detector from the render context.
func Option() goblade.Option {
	return bladeopt.Combine(
		goblade.WithPrecompilerContext(func(source goblade.Source, _ goblade.PrecompilerContext) (string, error) {
			return Rewrite(source)
		}),
		Helpers(),
	)
}

// Helpers installs the MobileDetect facade for templates. Use it with Rewrite
// when the application configures its own precompiler pipeline.
func Helpers() goblade.Option {
	return goblade.WithShare("mobile_detect", map[string]any{
		"is_mobile": func(ctx context.Context) bool { return FromContext(ctx).IsMobile() },
		"is_tablet": func(ctx context.Context) bool { return FromContext(ctx).IsTablet() },
		"is":        func(ctx context.Context, key string) bool { return FromContext(ctx).Is(key) },
	})
}
