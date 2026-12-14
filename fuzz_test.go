package mobiledetect

import (
	"slices"
	"strings"
	"testing"
)

func FuzzUserAgent(f *testing.F) {
	f.Add("Mozilla/5.0 (iPhone) Safari/604.1")
	f.Add("Android Silk/123 like Chrome/5 Mobile")
	f.Add("\x00\xff Version EdgiOS Mobile Safari \x0b")
	f.Add(strings.Repeat("a", UserAgentLimit-1) + "\nMobile")
	f.Fuzz(func(t *testing.T, ua string) {
		d := FromUserAgent(ua)
		got, present := d.UserAgent()
		if want := strings.Trim(ua, trimBytes); got != want[:min(UserAgentLimit, len(want))] && ua != "0" ||
			present != given(ua) {
			t.Fatal("User-Agent preparation differs from trim and cut")
		}
		for _, rule := range []string{"iPhone", "Safari", "Xiaomi", "Wiko", "Kindle", "AsusTablet", "GenericTablet"} {
			if d.Is(rule) != d.Is(strings.ToUpper(rule)) {
				t.Fatalf("rule %q changes under ASCII case folding", rule)
			}
		}
	})
}

func FuzzHeaderJoin(f *testing.F) {
	f.Add("iPhone", "Device_Stock_Ua", "iPad", "text/html")
	f.Add("0", "CloudFront-Is-Tablet-Viewer", "true", "")
	f.Add(strings.Repeat(" ", 520), "X-Original-User-Agent", "\xffiPad\x00", "text/vnd.wap.wml")
	f.Fuzz(func(t *testing.T, ua, name, fallback, accept string) {
		headers := []Header{{"User-Agent", ua}, {name, fallback}, {"Accept", accept}}
		d := FromHeaders(headers...)
		// Independent, unbounded reference join used only by the fuzz test.
		names := UAHeaders()
		values := make([]string, len(names))
		cloud := false
		for _, header := range headers {
			key := strings.ToUpper(strings.ReplaceAll(header.Name, "_", "-"))
			cloud = cloud || strings.HasPrefix(key, "CLOUDFRONT-")
			for i, name := range names {
				if isASCII(header.Name) && key == strings.ToUpper(name) {
					values[i] = header.Value
				}
			}
		}
		values = slices.DeleteFunc(values, func(s string) bool { return !given(s) })
		want := strings.Trim(strings.Join(values, " "), trimBytes)
		present := len(values) != 0
		if !present && cloud {
			want, present = cloudfrontUA, true
		}
		if got, ok := d.UserAgent(); got != want[:min(len(want), UserAgentLimit)] || ok != present {
			t.Fatal("header joining differs from the reference join")
		}
		_ = d.IsMobile()
		_ = d.IsTablet()
	})
}
