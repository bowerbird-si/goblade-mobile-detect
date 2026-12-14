package mobiledetect

import (
	"iter"
	"net/http"
	"slices"
	"strings"
)

const (
	trimBytes    = " \t\n\r\x00\x0b" // PHP trim() defaults.
	cloudfrontUA = "Amazon CloudFront"
	cloudfront   = "CLOUDFRONT-"
)

// Header is an HTTP field and value for new MobileDetect(headers).
type Header struct {
	// Name is the HTTP header field name (case-insensitive, hyphens or underscores).
	Name string
	// Value is the raw HTTP header field value.
	Value string
}

var uaHeaders = [...]string{
	"User-Agent",
	"X-Operamini-Phone-Ua",
	"X-Device-User-Agent",
	"X-Original-User-Agent",
	"X-Skyfire-Phone",
	"X-Bolt-Phone-Ua",
	"Device-Stock-Ua",
	"X-Ucbrowser-Device-Ua",
}

// UAHeaders returns the ordered names from getUaHttpHeaders().
func UAHeaders() []string { return slices.Clone(uaHeaders[:]) }

// MobileHeader describes one entry in Mobile Detect's getMobileHeaders().
// A nil Contains slice means the field's presence is enough.
type MobileHeader struct {
	// Name is the HTTP header field name checked for mobile indicators.
	Name string
	// Contains lists substrings that must appear in the header value, or nil if presence alone matches.
	Contains []string
}

var mobileHeaders = [...]MobileHeader{
	{"Accept", []string{"application/x-obml2d", "application/vnd.rim.html", "text/vnd.wap.wml", "application/vnd.wap.xhtml+xml"}},
	{"X-Wap-Profile", nil},
	{"X-Wap-Clientid", nil},
	{"Wap-Connection", nil},
	{"Profile", nil},
	{"X-Operamini-Phone-Ua", nil},
	{"X-Nokia-Gateway-Id", nil},
	{"X-Orange-Id", nil},
	{"X-Vodafone-3gpdpcontext", nil},
	{"X-Huawei-Userid", nil},
	{"Ua-Os", nil},
	{"X-Mobile-Gateway", nil},
	{"X-Att-Deviceid", nil},
	{"Ua-Cpu", []string{"ARM"}},
}

// MobileHeaders returns a copy of the ordered fields from getMobileHeaders().
func MobileHeaders() []MobileHeader {
	fields := slices.Clone(mobileHeaders[:])
	for i := range fields {
		fields[i].Contains = slices.Clone(fields[i].Contains)
	}
	return fields
}

// FromHeaders is new MobileDetect(headers). Field names are case-insensitive
// and accept hyphens or underscores. The last occurrence of a field wins.
func FromHeaders(headers ...Header) *Detector {
	return fromHeaders(slices.Values(headers), false)
}

// FromHeadersAndUserAgent is new MobileDetect(headers, userAgent). A nonempty
// explicit User-Agent other than "0" overrides the joined header value.
func FromHeadersAndUserAgent(userAgent string, headers ...Header) *Detector {
	d := FromHeaders(headers...)
	d.setUserAgent(userAgent)
	return d
}

// FromRequest builds Mobile Detect from a net/http request's headers. Repeated
// values use the last entry. If a map contains several spellings of a normalized
// name, the lexically greatest spelling wins so map order cannot change results.
func FromRequest(r *http.Request) *Detector {
	if r == nil {
		return new(Detector)
	}
	return fromHeaders(func(yield func(Header) bool) {
		for name, values := range r.Header {
			if len(values) != 0 && !yield(Header{name, values[len(values)-1]}) {
				return
			}
		}
	}, true)
}

func given(value string) bool { return value != "" && value != "0" }

func normalizedName(name string) string {
	var buf [32]byte
	n := len(name)
	if n > len(buf) {
		n = len(cloudfront)
	}
	for i := range n {
		c := name[i]
		switch {
		case c >= 'a' && c <= 'z':
			c -= 'a' - 'A'
		case c == '_':
			c = '-'
		}
		buf[i] = c
	}
	if len(name) > len(buf) && string(buf[:n]) != cloudfront {
		return ""
	}
	return string(buf[:n])
}

var uaIndex = func() map[string]int {
	index := make(map[string]int, len(uaHeaders))
	for i, name := range uaHeaders {
		index[normalizedName(name)] = i
	}
	return index
}()

var headerPresence = func() map[string]bool {
	fields := make(map[string]bool)
	for _, header := range mobileHeaders {
		if header.Contains == nil {
			fields[normalizedName(header.Name)] = true
		}
	}
	return fields
}()

func fromHeaders(headers iter.Seq[Header], unordered bool) *Detector {
	const (
		accept = len(uaHeaders) + iota
		cpu
		cfMobile
		cfTablet
	)
	var ua [len(uaHeaders)]string
	var names [cfTablet + 1]string
	keep := func(i int, name string) bool {
		if unordered && names[i] > name {
			return false
		}
		names[i] = name
		return true
	}

	d := new(Detector)
	var hasAccept, acceptsMobile, arm, present, hasCloudFront bool
	for header := range headers {
		name, value := normalizedName(header.Name), header.Value
		if i, ok := uaIndex[name]; ok && keep(i, header.Name) {
			ua[i] = value
		}
		present = present || headerPresence[name]
		hasCloudFront = hasCloudFront || strings.HasPrefix(name, cloudfront)
		switch name {
		case "ACCEPT":
			if keep(accept, header.Name) {
				hasAccept = true
				acceptsMobile = slices.ContainsFunc(mobileHeaders[0].Contains, func(mark string) bool {
					return strings.Contains(value, mark)
				})
			}
		case "UA-CPU":
			if keep(cpu, header.Name) {
				arm = strings.Contains(value, "ARM")
			}
		case "CLOUDFRONT-IS-MOBILE-VIEWER":
			if keep(cfMobile, header.Name) {
				d.cloudfrontMobile = value == "true"
			}
		case "CLOUDFRONT-IS-TABLET-VIEWER":
			if keep(cfTablet, header.Name) {
				d.cloudfrontTablet = value == "true"
			}
		}
	}

	d.headerMobile = acceptsMobile || !hasAccept && (present || arm)
	d.ua, d.hasUA = joinUserAgent(ua[:])
	if !d.hasUA && hasCloudFront {
		d.ua, d.hasUA = cloudfrontUA, true
	}
	return d
}

func joinUserAgent(values []string) (string, bool) {
	// PHP joins the slots with ASCII spaces and trims the whole string. The
	// parts at either edge can be trimmed independently up to the first and
	// last non-trimmed byte, before copying at most 500 bytes.
	first, last, hasUA := -1, -1, false
	for i, value := range values {
		if !given(value) {
			continue
		}
		hasUA = true
		if strings.Trim(value, trimBytes) != "" {
			if first == -1 {
				first = i
			}
			last = i
		}
	}
	if first == -1 {
		return "", hasUA
	}

	var out strings.Builder
	for i := first; i <= last && out.Len() < UserAgentLimit; i++ {
		value := values[i]
		if !given(value) {
			continue
		}
		if i == first {
			value = strings.TrimLeft(value, trimBytes)
		} else {
			out.WriteByte(' ')
		}
		if i == last {
			value = strings.TrimRight(value, trimBytes)
		}
		out.WriteString(value[:min(len(value), UserAgentLimit-out.Len())])
	}
	return out.String(), true
}
