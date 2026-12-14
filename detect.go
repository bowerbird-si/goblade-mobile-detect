package mobiledetect

import (
	"fmt"
	"strings"
	"sync"
)

// ScriptVersion is Mobile_Detect::VERSION and getScriptVersion().
const ScriptVersion = "2.8.47"

// UserAgentLimit is the 500-byte limit in Mobile Detect's prepareUserAgent().
const UserAgentLimit = 500

// Detector is one immutable Mobile_Detect instance. Its zero value reports
// desktop. Share a pointer between goroutines and build a new detector when
// the request inputs change.
type Detector struct {
	ua               string
	hasUA            bool
	headerMobile     bool
	cloudfrontMobile bool
	cloudfrontTablet bool
	mobileOnce       sync.Once
	tabletOnce       sync.Once
	mobile           bool
	tablet           bool
}

// FromUserAgent is new MobileDetect([], userAgent). An empty string or "0"
// leaves the detector without a User-Agent.
func FromUserAgent(userAgent string) *Detector {
	d := new(Detector)
	d.setUserAgent(userAgent)
	return d
}

func (d *Detector) setUserAgent(ua string) {
	if given(ua) {
		ua = strings.Trim(ua, trimBytes)
		d.ua = strings.Clone(ua[:min(len(ua), UserAgentLimit)])
		d.hasUA = true
	}
}

// UserAgent returns getUserAgent(), with a separate presence flag for PHP null.
// The string stores bytes and may contain invalid UTF-8.
func (d *Detector) UserAgent() (value string, present bool) {
	if d == nil {
		return "", false
	}
	return d.ua, d.hasUA
}

// CheckHTTPHeadersForMobile is Mobile Detect's checkHttpHeadersForMobile().
func (d *Detector) CheckHTTPHeadersForMobile() bool {
	if d == nil {
		return false
	}
	return d.headerMobile
}

// IsMobile is Mobile Detect's isMobile(), which includes tablets.
func (d *Detector) IsMobile() bool {
	if d == nil {
		return false
	}
	d.mobileOnce.Do(func() {
		d.mobile = d.headerMobile || d.cloudfrontMobile && d.ua == cloudfrontUA ||
			d.matchesAny(0, mobileEnd)
	})
	return d.mobile
}

// IsTablet is Mobile Detect's isTablet(). CloudFront's tablet flag is
// independent of its mobile flag.
func (d *Detector) IsTablet() bool {
	if d == nil {
		return false
	}
	d.tabletOnce.Do(func() {
		d.tablet = d.cloudfrontTablet && d.ua == cloudfrontUA || d.matchesAny(tabletStart, tabletEnd)
	})
	return d.tablet
}

// Is is Mobile Detect's is(key). Use the rule name, such as "AndroidOS" or
// "iPhone". Keys are ASCII case-insensitive. Unknown keys return false.
func (d *Detector) Is(key string) bool {
	if d == nil || !d.hasUA || len(key) > maxRuleKey {
		return false
	}
	rule, ok := rulesByKey[strings.ToLower(key)]
	return ok && isASCII(key) && rule.matches(ruleInput(d.ua))
}

// MatchingRules lists every matching rule in Mobile Detect's extended rule
// order (the order behind is(key)). It returns an independent slice.
func (d *Detector) MatchingRules() []string {
	var matches []string
	if d != nil && d.hasUA {
		ua := ruleInput(d.ua)
		for _, rule := range compiledRules {
			if rule.matches(ua) {
				matches = append(matches, rule.key)
			}
		}
	}
	return matches
}

func (d *Detector) matchesAny(start, end int) bool {
	if d == nil || !d.hasUA {
		return false
	}
	ua := ruleInput(d.ua)
	for _, rule := range compiledRules[start:end] {
		if rule.matches(ua) {
			return true
		}
	}
	return false
}

// String describes the detector without exposing the request's User-Agent.
func (d *Detector) String() string {
	if d == nil {
		return "MobileDetect(0 User-Agent bytes)"
	}
	return fmt.Sprintf("MobileDetect(%d User-Agent bytes)", len(d.ua))
}

// GoString keeps User-Agent bytes out of Go-syntax formatting as well.
func (d *Detector) GoString() string { return d.String() }
