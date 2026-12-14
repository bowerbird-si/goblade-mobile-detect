package mobiledetect

import (
	"fmt"
	"strings"

	"github.com/bowerbird-si/goblade"
)

type directive struct {
	name string
	test string
}

// This order is the order of the PHP provider and its eight directive classes.
var directives = [...]directive{
	{"desktop", "!mobile_detect.is_mobile()"},
	{"handheld", "mobile_detect.is_mobile()"},
	{"tablet", "mobile_detect.is_tablet()"},
	{"nottablet", "!mobile_detect.is_tablet()"},
	{"mobile", "mobile_detect.is_mobile() && !mobile_detect.is_tablet()"},
	{"notmobile", "!mobile_detect.is_mobile() || mobile_detect.is_tablet()"},
	{"android", `mobile_detect.is("Android")`},
	{"ios", `mobile_detect.is("iOS")`},
}

var tags = func() map[string]string {
	out := make(map[string]string, 3*(len(directives)+3))
	for _, directive := range directives {
		out[directive.name] = "@if(" + directive.test + ")"
		out["else"+directive.name] = "@else"
		out["end"+directive.name] = "@endif"
	}
	// Convenience variants requested for rule-key based detection. Mobile
	// Detect uses a single is(key) namespace for all three.
	for _, name := range []string{"browser", "os", "device"} {
		out[name] = ""
		out["else"+name] = "@else"
		out["end"+name] = "@endif"
	}
	return out
}()

// Rewrite lowers the provider's directive tags to GoBlade conditional blocks.
// Use Option for standalone installations, or pair Rewrite with Helpers in a
// custom precompiler pipeline.
func Rewrite(source goblade.Source) (string, error) {
	text := source.Text
	var out strings.Builder
	start := 0
	for i := 0; i < len(text); {
		tail := text[i:]
		// Treat echoes, comments and raw blocks as opaque to directive
		// expansion. GoBlade owns their syntax and diagnostics.
		open, end := protected(tail)
		if open != 0 {
			stop := delimitedEnd(tail, open, end)
			if stop < 0 {
				break
			}
			i += stop
			continue
		}
		if tail[0] != '@' {
			i++
			continue
		}
		if strings.HasPrefix(tail, "@@") {
			i += 2
			continue
		}
		j := i + 1
		for j < len(text) && word(text[j]) {
			j++
		}
		if strings.HasPrefix(text[j:], "::") && j+2 < len(text) && word(text[j+2]) {
			j += 2
			for j < len(text) && word(text[j]) {
				j++
			}
		}
		name := text[i+1 : j]
		var replacement string
		var ok bool
		if len(name) <= len("elsenotmobile") {
			replacement, ok = tags[strings.ToLower(name)]
		}
		if i > 0 && word(text[i-1]) {
			i = j
			continue
		}

		argStart := j
		for argStart < len(text) && (text[argStart] == ' ' || text[argStart] == '\t') {
			argStart++
		}
		arg := ""
		if argStart < len(text) && text[argStart] == '(' {
			end := argumentEnd(text, argStart)
			if end < 0 && ok {
				return "", fmt.Errorf("unclosed @%s argument", name)
			}
			if end >= 0 {
				arg = text[argStart+1 : end-1]
				j = end
			}
		}
		if !ok {
			i = j
			continue
		}
		if replacement == "" {
			if strings.TrimSpace(arg) == "" {
				return "", fmt.Errorf("@%s requires a Mobile Detect rule key", name)
			}
			replacement = "@if(mobile_detect.is(" + arg + "))"
		}
		out.WriteString(text[start:i])
		out.WriteString(replacement)
		start = j
		i = j
	}
	if start == 0 {
		return text, nil
	}
	out.WriteString(text[start:])
	return out.String(), nil
}

func word(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || b == '_'
}

func protected(source string) (int, string) {
	switch {
	case strings.HasPrefix(source, "{{--"):
		return 4, "--}}"
	case strings.HasPrefix(source, "{{{"):
		return 3, "}}}"
	case strings.HasPrefix(source, "{{"):
		return 2, "}}"
	case strings.HasPrefix(source, "{!!"):
		return 3, "!!}"
	case rawTag(source, "@verbatim"):
		return len("@verbatim"), "@endverbatim"
	case rawTag(source, "@code"):
		return len("@code"), "@endcode"
	case rawTag(source, "@php") && !strings.HasPrefix(strings.TrimLeft(source[len("@php"):], " \t"), "("):
		return len("@php"), "@endphp"
	default:
		return 0, ""
	}
}

func rawTag(source, tag string) bool {
	return len(source) >= len(tag) && strings.EqualFold(source[:len(tag)], tag) &&
		(len(source) == len(tag) || !word(source[len(tag)]) && source[len(tag)] != ':')
}

func delimitedEnd(source string, start int, end string) int {
	if end == "--}}" {
		i := strings.Index(source[start:], end)
		if i >= 0 {
			return start + i + len(end)
		}
		return -1
	}
	if end[0] == '@' {
		for i := start; i < len(source); {
			if rawTag(source[i:], end) {
				return i + len(end)
			}
			if end == "@endcode" || end == "@endphp" {
				i = skipQuoted(source, i)
			} else {
				i++
			}
		}
		return -1
	}

	// Consecutive braces inside a nested map expression belong to the
	// expression until its braces are balanced.
	depth := 0
	for i := start; i < len(source); {
		if depth == 0 && strings.HasPrefix(source[i:], end) {
			return i + len(end)
		}
		switch source[i] {
		case '{':
			depth++
		case '}':
			depth = max(0, depth-1)
		}
		i = skipQuoted(source, i)
	}
	return -1
}

func argumentEnd(source string, start int) int {
	depth := 0
	for i := start; i < len(source); {
		switch source[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i + 1
			}
		}
		i = skipQuoted(source, i)
	}
	return -1
}

func skipQuoted(source string, i int) int {
	quote := source[i]
	if quote != '\'' && quote != '"' && quote != 96 {
		return i + 1
	}
	for i++; i < len(source); i++ {
		switch source[i] {
		case '\\':
			if quote != 96 {
				i++
			}
		case quote:
			return i + 1
		}
	}
	return len(source)
}
