package mobiledetect

import (
	"context"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/bowerbird-si/goblade"
)

func TestLookaheadsAndASCII(t *testing.T) {
	for _, tc := range []struct {
		key, ua string
		want    bool
	}{
		{"Xiaomi", "x11 xiaomi", false},
		{"Xiaomi", "x11_ xiaomi", true},
		{"Kindle", "Android Silk/1 like Chrome/1 Mobile Silk/2 like Chrome/2 Desktop", true},
		{"Kindle", "Silk/1 like Chrome/1 Desktop Android", false},
		{"AsusTablet", "PadFone Mobile PadFone", true},
		{"AsusTablet", "PadFone Mobile", false},
		{"GenericTablet", "Tablet PC Tablet", true},
		{"GenericTablet", "Tablet PC", false},
		{"Safari", "Version EdgiOS Mobile Safari Version Mobile Safari", true},
		{"Safari", "Version EdgiOS Mobile Safari", false},
		{"Safari", "Version EdgiOS_ Mobile Safari", true},
		{"Wiko", "GoAnna", false},
		{"Wiko", "GoAnn", true},
		{"Samsung", "ſamsung", false},
		{"iPhone", "éiPhoneé", true},
		{"iPhone", "\xffiPhone\xff", true},
		{"NexusTablet", "Android Nexus\v7", true},
		{"Opera", "Mobile OPR/12" + strings.Repeat(".", 486) + "\nfoo", true},
	} {
		if got := FromUserAgent(tc.ua).Is(tc.key); got != tc.want {
			t.Errorf("Is(%q) for %q = %t, want %t", tc.key, tc.ua, got, tc.want)
		}
	}
}

func TestHeaderBounds(t *testing.T) {
	large := strings.Repeat(" ", 1<<20)
	d := FromHeaders(Header{"user_agent", large + "iPhone" + large}, Header{"X-Device-User-Agent", "iPad"})
	ua, present := d.UserAgent()
	if !present || ua != "iPhone"+strings.Repeat(" ", UserAgentLimit-len("iPhone")) || d.IsTablet() {
		t.Fatal("joining trimmed the first header's interior whitespace or looked beyond the cut")
	}
	d = FromHeaders(Header{"User-Agent", " " + large}, Header{"X-Device-User-Agent", "iPad"})
	if ua, _ := d.UserAgent(); ua != "iPad" || !d.IsTablet() {
		t.Fatalf("leading whitespace blocked the fallback: %q", ua)
	}
	d = FromHeaders(Header{"X-Orange-Id" + large, "irrelevant"})
	if d.IsMobile() {
		t.Fatal("overlong name aliased to a recognized field")
	}
	d = FromHeaders(Header{"CloudFront_" + large, "yes"}, Header{"CloudFront-Is-Tablet-Viewer", "true"})
	if ua, _ := d.UserAgent(); ua != cloudfrontUA || !d.IsTablet() || d.IsMobile() {
		t.Fatalf("unexpected CloudFront verdict for %q", ua)
	}
}

func TestHeaderDuplicatesAndOverrides(t *testing.T) {
	headers := []Header{
		{"User-Agent", "iPhone"},
		{"user_agent", "iPad"},
		{"Accept", "text/vnd.wap.wml"},
		{"ACCEPT", "text/html"},
		{"Ua-Cpu", "ARM"},
	}
	d := FromHeaders(headers...)
	if ua, _ := d.UserAgent(); ua != "iPad" || !d.IsTablet() || d.CheckHTTPHeadersForMobile() {
		t.Fatalf("unexpected duplicate header precedence for %q", ua)
	}
	override := FromHeadersAndUserAgent("desktop", headers...)
	if override.IsTablet() || override.IsMobile() || !d.IsTablet() {
		t.Fatal("the override must change only the new detector")
	}
	if zero := FromHeadersAndUserAgent("0", headers...); !zero.IsTablet() {
		t.Fatal("PHP's empty explicit User-Agent should preserve the fallback")
	}
	request := &http.Request{Header: http.Header{
		"User-Agent": {"iPad", "iPhone"},
		"Accept":     {"text/vnd.wap.wml", "text/html"},
	}}
	d = FromRequest(request)
	if !d.Is("iPhone") || d.IsTablet() || d.CheckHTTPHeadersForMobile() {
		t.Fatal("request field did not use the last header value")
	}
	for i := 0; i < 10; i++ {
		request.Header["user_agent"] = []string{"iPad"}
		if !FromRequest(request).IsTablet() {
			t.Fatal("normalized spelling tie depends on map iteration")
		}
	}
}

func TestImmutableDetector(t *testing.T) {
	before := FromUserAgent("iPhone")
	after := FromUserAgent("iPad")
	if !before.Is("iPhone") || after.Is("iPhone") || !after.IsTablet() || before.IsTablet() {
		t.Fatal("the detectors share verdict state")
	}
	rules := before.MatchingRules()
	rules[0] = "changed"
	if before.MatchingRules()[0] != "iPhone" {
		t.Fatal("matching rules are mutable through a returned slice")
	}
	headers := MobileHeaders()
	headers[0].Contains[0] = "changed"
	ua := UAHeaders()
	ua[0] = "changed"
	if MobileHeaders()[0].Contains[0] == "changed" || UAHeaders()[0] == "changed" {
		t.Fatal("header lists are mutable through a returned slice")
	}
	if got := fmt.Sprintf("%v %+v %#v", before, before, before); strings.Contains(got, "iPhone") {
		t.Fatalf("formatting leaked header data: %s", got)
	}
}

func TestConcurrentStandalone(t *testing.T) {
	engine := goblade.New(Option())
	template := "@tablet T @elsemobile @mobile M @else D @endmobile @endtablet"
	tablet := FromUserAgent("iPad")
	phone := FromUserAgent("iPhone")
	var group sync.WaitGroup
	for i := range 48 {
		group.Go(func() {
			var d *Detector
			want := "D"
			switch i % 3 {
			case 0:
				d, want = tablet, "T"
			case 1:
				d, want = phone, "M"
			}
			ctx := WithDetector(t.Context(), d)
			got, err := engine.RenderString(template, nil, goblade.WithContext(ctx))
			if strings.TrimSpace(got) != want || err != nil {
				t.Errorf("parallel render = %q, %v; want %q", got, err, want)
			}
		})
	}
	group.Wait()
}

func TestKeyedBladeDirectives(t *testing.T) {
	engine := goblade.New(Option())
	ctx := WithDetector(t.Context(), FromUserAgent("Android Pixel Chrome/124 Mobile"))
	template := `@browser("Chrome") C @elsebrowser X @endbrowser @os(os) A @elseos X @endos @device("iPhone") X @elsedevice N @enddevice`
	html, err := engine.RenderString(template, map[string]any{"os": "AndroidOS"}, goblade.WithContext(ctx))
	if strings.Join(strings.Fields(html), "") != "CAN" || err != nil {
		t.Fatalf("rendered %q, %v; want C A N", html, err)
	}
	if _, err := engine.RenderString("@device A @enddevice", nil); err == nil {
		t.Fatal("keyed directive without a key compiled")
	}
}

func TestDirectiveSourceBoundaries(t *testing.T) {
	engine := goblade.New(Option())
	source := `@verbatim @mobile @endmobile @endverbatim|{{-- @tablet --}}{{ "@elsedesktop ) }}" }}|@if("@ios" == "@ios")yes @endif|@@nottablet`
	html, err := engine.RenderString(source, nil)
	if html != "@mobile @endmobile |@elsedesktop ) }}|yes |@nottablet" || err != nil {
		t.Fatalf("protected source rendered %q, %v", html, err)
	}
}

func TestDetectionAPIScope(t *testing.T) {
	detector := reflect.TypeFor[*Detector]()
	for _, method := range []string{"Version", "GetProperties", "PrepareVersionNo", "MobileGrade"} {
		if _, ok := detector.MethodByName(method); ok {
			t.Errorf("%s is now public; update the PHP ability matrix", method)
		}
	}
}

func TestRewritePreservesNonDirectiveSource(t *testing.T) {
	source := goblade.Source{Text: `{{ select({x: {y: 1}}, "@desktop") }} @VERBATIM @tablet @ENDVERBATIM @mobile::unknown @code label := "@ios" @endcode`}
	got, err := Rewrite(source)
	if got != source.Text || err != nil {
		t.Fatalf("transformed protected source to %q, %v", got, err)
	}
}

func TestGateRegressions(t *testing.T) {
	t.Run("inline-code-directive", func(t *testing.T) {
		engine := goblade.New(Option())
		ctx := WithDetector(t.Context(), FromUserAgent("iPhone"))
		got, err := engine.RenderString(`@code(n := 1)@mobile Phone @elsemobile Other @endmobile`, nil, goblade.WithContext(ctx))
		if err != nil || strings.TrimSpace(got) != "Phone" {
			t.Fatalf("got %q, %v; want Phone", got, err)
		}
		got, err = engine.RenderString(`@mobile @code(n := 1)Phone @endmobile`, nil, goblade.WithContext(ctx))
		if err != nil || strings.TrimSpace(got) != "Phone" {
			t.Fatalf("nested inline @code: got %q, %v; want Phone", got, err)
		}
	})

	t.Run("escaped-and-component-attributes", func(t *testing.T) {
		got, err := Rewrite(goblade.Source{Text: `@@device("@desktop")`})
		if err != nil || got != `@@device("@desktop")` {
			t.Fatalf("escaped directive: got %q, %v", got, err)
		}
		engine := goblade.New(
			Option(),
			goblade.WithLoader(goblade.FSLoader(fstest.MapFS{
				"components/label.blade.html":   {Data: []byte(`[{{ title }}]`)},
				"components/ui-card.blade.html": {Data: []byte(`({{ title }})`)},
			})),
			goblade.WithTagNamespace("ui", "ui"),
		)
		out, err := engine.RenderString(`<x-label title="@os" /><ui:card title="@mobile" />`, nil)
		if err != nil || out != `[@os](@mobile)` {
			t.Fatalf("component attributes: got %q, %v; want [@os](@mobile)", out, err)
		}
	})

	t.Run("discarded-args-preserve-boundaries", func(t *testing.T) {
		engine := goblade.New(Option())
		ctx := WithDetector(t.Context(), FromUserAgent("iPhone"))
		got, err := engine.RenderString(`@mobile(true)Phone @endmobile()suffix`, nil, goblade.WithContext(ctx))
		if err != nil || got != "Phone suffix" {
			t.Fatalf("endmobile()suffix: got %q, %v; want %q", got, err, "Phone suffix")
		}
		got, err = engine.RenderString(`@desktop Desktop @elsedesktop()Phone @enddesktop`, nil, goblade.WithContext(ctx))
		if err != nil || got != "Phone " {
			t.Fatalf("elsedesktop()Phone: got %q, %v; want %q", got, err, "Phone ")
		}
		got, err = engine.RenderString(`@mobile A @endmobile()@mobile B @endmobile`, nil, goblade.WithContext(ctx))
		if err != nil || strings.Join(strings.Fields(got), " ") != "A B" {
			t.Fatalf("endmobile()@mobile: got %q, %v; want A B", got, err)
		}
		got, err = engine.RenderString(`@mobile A @endmobile()(Hello)`, nil, goblade.WithContext(ctx))
		if err != nil || !strings.HasSuffix(got, "(Hello)") || strings.TrimSpace(got) != "A (Hello)" {
			t.Fatalf("endmobile()(Hello): got %q, %v; want A (Hello)", got, err)
		}
	})

	t.Run("endverbatim-prefix-closer", func(t *testing.T) {
		engine := goblade.New(Option())
		ctx := WithDetector(t.Context(), FromUserAgent("iPhone"))
		got, err := engine.RenderString(`@verbatim Raw @endverbatimText @mobile Phone @endmobile`, nil, goblade.WithContext(ctx))
		if err != nil || got != "Raw Text  Phone " {
			t.Fatalf("endverbatimText: got %q, %v; want %q", got, err, "Raw Text  Phone ")
		}
		got, err = engine.RenderString(`word@verbatim @os @endverbatim`, nil, goblade.WithContext(ctx))
		if err != nil || strings.TrimSpace(got) != "word @os" {
			t.Fatalf("word@verbatim: got %q, %v; want word @os", got, err)
		}
		got, err = engine.RenderString(`@@device(unclosed @mobile Phone @endmobile`, nil, goblade.WithContext(ctx))
		if err != nil || !strings.Contains(got, "Phone") || strings.Contains(got, "@mobile") {
			t.Fatalf("incomplete escaped arg: got %q, %v", got, err)
		}
		got, err = engine.RenderString(`<x-card title="unclosed @mobile Phone @endmobile`, nil, goblade.WithContext(ctx))
		if err != nil || !strings.Contains(got, "Phone") || strings.Contains(got, "@mobile") {
			t.Fatalf("incomplete component tag: got %q, %v", got, err)
		}
	})

	t.Run("nil-safety", func(t *testing.T) {
		var nilDet *Detector
		if nilDet.IsMobile() || nilDet.IsTablet() || nilDet.Is("iPhone") || nilDet.CheckHTTPHeadersForMobile() {
			t.Fatal("nil detector reported match")
		}
		if ua, ok := nilDet.UserAgent(); ua != "" || ok {
			t.Fatalf("nil UserAgent = %q, %v", ua, ok)
		}
		if len(nilDet.MatchingRules()) != 0 {
			t.Fatal("nil MatchingRules non-empty")
		}
		if nilDet.String() != "MobileDetect(0 User-Agent bytes)" {
			t.Fatalf("nil String = %q", nilDet.String())
		}
		var nilCtx context.Context
		ctx := WithDetector(nilCtx, FromUserAgent("iPhone"))
		if !FromContext(ctx).IsMobile() {
			t.Fatal("WithDetector(nil, d) did not bind detector")
		}
	})
}
