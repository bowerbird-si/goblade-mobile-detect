package laravel_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/bowerbird-si/goblade"
	"github.com/bowerbird-si/goblade-mobile-detect"
	detect "github.com/bowerbird-si/goblade-mobile-detect/laravel"
	blade "github.com/bowerbird-si/goblade/laravel"
	framework "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

var views = fstest.MapFS{
	"device.blade.html": {Data: []byte(`@tablet T @elsetablet @mobile M @elsemobile D @endmobile @endtablet`)},
}

func renderDevice(r *web.Request) *web.Response {
	return blade.View(r, "device", nil).ToResponse()
}

func openApp(t *testing.T, pkg framework.Package, routes framework.Routes) *framework.App {
	t.Helper()
	app, err := framework.New(framework.Options{
		Env: config.NewEnv(map[string]string{
			"APP_ENV": "testing", "APP_DEBUG": "false", "SESSION_DRIVER": "memory", "CACHE_STORE": "memory",
			"APP_BASE_PATH": t.TempDir(),
		}),
		Logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
		Packages: []framework.Package{pkg},
		Routes:   routes,
		Middleware: func(m *framework.Middleware, _ *config.Config) {
			m.Remove(middleware.EncryptCookies{})
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := app.Close(); err != nil {
			t.Error(err)
		}
	})
	return app
}

func get(t *testing.T, app *framework.App, path, agent, cloudFlag, want string) {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, path, nil)
	request.Header.Set("User-Agent", agent)
	if cloudFlag != "" {
		request.Header.Set("CloudFront-Is-Tablet-Viewer", cloudFlag)
	}
	recorder := httptest.NewRecorder()
	app.ServeHTTP(recorder, request)
	if got := strings.TrimSpace(recorder.Body.String()); recorder.Code != http.StatusOK || got != want {
		t.Errorf("%s returned %d %q, want %q", path, recorder.Code, got[:min(len(got), 200)], want)
	}
}

func TestPackageRequestIsolation(t *testing.T) {
	routes := func(rt *routing.Router, _ *config.Config) {
		rt.Get("/device", func(r *web.Request) *web.Response {
			detector := detect.FromContext(r)
			if ua, _ := detector.UserAgent(); r.UserAgent() != "" && ua != r.UserAgent() {
				return web.Fail(fmt.Errorf("wrong request detector"))
			}
			return renderDevice(r)
		})
	}
	app := openApp(t, detect.Package(blade.WithFS(views)), framework.Routes{Web: routes, API: routes})
	get(t, app, "/api/device", "", "true", "T")
	get(t, app, "/device", "iPhone", "", "M")

	var group sync.WaitGroup
	for i := range 40 {
		group.Go(func() {
			if i%2 == 0 {
				get(t, app, "/device", "iPhone", "", "M")
			} else {
				get(t, app, "/device", "Desktop", "", "D")
			}
		})
	}
	group.Wait()

	ctx := app.Context(t.Context())
	out, err := blade.Render(ctx, "device", nil)
	if strings.TrimSpace(out) != "D" || err != nil || detect.FromContext(ctx).IsMobile() {
		t.Fatalf("outside a request: %q, %v", out, err)
	}
}

func TestBladeOptionAndBareRoute(t *testing.T) {
	app := openApp(t, blade.Package(blade.WithFS(views), detect.BladeOption()), framework.Routes{
		Bare: func(rt *routing.Router, _ *config.Config) {
			rt.Get("/manual", func(r *web.Request) *web.Response {
				return renderDevice(r.WithContext(detect.WithRequest(r.Context(), r)))
			})
			rt.Get("/empty", renderDevice)
		},
	})
	get(t, app, "/manual", "iPad", "", "T")
	get(t, app, "/empty", "iPad", "", "D")
}

func TestPackageWithCustomPrecompiler(t *testing.T) {
	pkg := detect.Package(blade.WithFS(views), blade.WithPrecompiler(func(source goblade.Source) (string, error) {
		source.Text = strings.Replace(source.Text, " T ", " tablet ", 1)
		return mobiledetect.Rewrite(source)
	}))
	app := openApp(t, pkg, framework.Routes{API: func(rt *routing.Router, _ *config.Config) {
		rt.Get("/device", renderDevice)
	}})
	get(t, app, "/api/device", "iPad", "", "tablet")
}

func TestTypedNilRequestContext(t *testing.T) {
	var nilReq *web.Request
	if detect.FromContext(nilReq).IsMobile() {
		t.Fatal("typed-nil *web.Request reported mobile")
	}
	ctx := detect.WithRequest(nilReq, nilReq)
	if detect.FromContext(ctx).IsMobile() {
		t.Fatal("WithRequest on typed-nil *web.Request reported mobile")
	}
}

func ExamplePackage() {
	_ = detect.Package(blade.WithFS(views))
	// Output:
}

func ExampleBladeOption() {
	_ = blade.Package(blade.WithFS(views), detect.BladeOption())
	// Output:
}

func ExampleWithRequest() {
	ctx := detect.WithRequest(context.Background(), nil)
	fmt.Println(detect.FromContext(ctx).IsMobile())
	// Output: false
}
