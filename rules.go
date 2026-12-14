package mobiledetect

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

type ruleSpec struct {
	key       string
	pattern   string
	lookahead func(string) bool
}

type rule struct {
	key       string
	regex     *regexp.Regexp
	lookahead func(string) bool
}

func (r rule) matches(ua string) bool {
	return r.regex.MatchString(ua) || r.lookahead != nil && r.lookahead(ua)
}

var compiledRules, rulesByKey, maxRuleKey = compileRules()

func compileRules() ([]rule, map[string]rule, int) {
	ordered := make([]rule, 0, len(ruleSpecs))
	keyed := make(map[string]rule, len(ruleSpecs))
	maxKey := 0
	for _, spec := range ruleSpecs {
		rule := rule{spec.key, regexp.MustCompile("(?is)" + spec.pattern), spec.lookahead}
		ordered = append(ordered, rule)
		keyed[strings.ToLower(spec.key)] = rule
		maxKey = max(maxKey, len(spec.key))
	}
	return ordered, keyed, maxKey
}

func isASCII(s string) bool {
	for i := range len(s) {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

func ruleInput(ua string) string {
	// The patterns contain only ASCII literals and classes. Give each high
	// byte its own non-ASCII, non-word rune so RE2 cannot fold a Unicode
	// character onto an ASCII letter, or match a dot across several bytes.
	if isASCII(ua) {
		return ua
	}
	bytes := []byte(ua)
	for i, b := range bytes {
		if b >= utf8.RuneSelf {
			bytes[i] = 0xff // regexp decodes each invalid byte as one RuneError.
		}
	}
	return string(bytes)
}

var (
	x11      = regexp.MustCompile(`\bx11\b`)
	silkTail = regexp.MustCompile(`silk/[0-9.]+ like chrome/[0-9.]+ `)
	edgeIOS  = regexp.MustCompile(`\bedgios\b`)
)

func asciiLower(value string) string {
	var out [UserAgentLimit]byte
	for i := range len(value) {
		c := value[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		out[i] = c
	}
	return string(out[:len(value)])
}

// ^(?!.*\bx11\b).*xiaomi.*$
func xiaomi(ua string) bool {
	ua = asciiLower(ua)
	return strings.Contains(ua, "xiaomi") && !x11.MatchString(ua)
}

// Android.*Silk/[0-9.]+ like Chrome/[0-9.]+ (?!Mobile)
func kindle(ua string) bool {
	ua = asciiLower(ua)
	_, tail, ok := strings.Cut(ua, "android")
	if !ok {
		return false
	}
	for _, location := range silkTail.FindAllStringIndex(tail, -1) {
		if !strings.HasPrefix(tail[location[1]:], "mobile") {
			return true
		}
	}
	return false
}

// ^.*PadFone((?!Mobile).)*$
func asusTablet(ua string) bool { return withoutLater(ua, "padfone", "mobile") }

// Tablet(?!.*PC)
func genericTablet(ua string) bool { return withoutLater(ua, "tablet", "pc") }

func withoutLater(ua, token, forbidden string) bool {
	ua = asciiLower(ua)
	at := strings.LastIndex(ua, token)
	return at >= 0 && strings.LastIndex(ua, forbidden) < at+len(token)
}

// Version((?!\bEdgiOS\b).)*Mobile.*Safari
func safari(ua string) bool {
	ua = asciiLower(ua)
	lastSafari := strings.LastIndex(ua, "safari")
	if lastSafari < 0 {
		return false
	}

	// Track the nearest Version and the nearest blocking Edge iOS token.
	// All cursors advance monotonically as the scan reaches each Mobile.
	edges := edgeIOS.FindAllStringIndex(ua, -1)
	versionEnd, edgeStart := -1, -1
	for i := 0; i < lastSafari; i++ {
		tail := ua[i:]
		if strings.HasPrefix(tail, "version") {
			versionEnd = i + len("version")
		}
		if len(edges) > 0 && i == edges[0][0] {
			edgeStart = i
			edges = edges[1:]
		}
		if strings.HasPrefix(tail, "mobile") && i+len("mobile") <= lastSafari &&
			versionEnd >= 0 && versionEnd <= i && edgeStart < versionEnd {
			return true
		}
	}
	return false
}
