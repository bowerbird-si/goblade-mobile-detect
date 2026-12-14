package mobiledetect_test

import (
	"context"
	"fmt"
	"net/http"

	"github.com/bowerbird-si/goblade"
	"github.com/bowerbird-si/goblade-mobile-detect"
)

func Example() {
	d := mobiledetect.FromUserAgent("Mozilla/5.0 (iPhone) Mobile Safari/604.1")
	fmt.Println(d.IsMobile(), d.IsTablet())
	// Output: true false
}

func ExampleFromRequest() {
	req, _ := http.NewRequest(http.MethodGet, "https://example.test/", nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X)")
	d := mobiledetect.FromRequest(req)
	fmt.Println(d.IsMobile(), d.Is("iPhone"))
	// Output: true true
}

func ExampleOption() {
	engine := goblade.New(mobiledetect.Option())
	ctx := mobiledetect.WithDetector(context.Background(), mobiledetect.FromUserAgent("iPad"))
	html, err := engine.RenderString("@tablet Tablet @elsetablet Other @endtablet", nil, goblade.WithContext(ctx))
	if err != nil {
		panic(err)
	}
	fmt.Print(html)
	// Output: Tablet
}
