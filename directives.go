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
	return rewriteWithNamespaces(source, nil)
}

func rewriteWithNamespaces(source goblade.Source, namespaces map[string]string) (string, error) {
	text := source.Text
	var out strings.Builder
	start := 0
	for i := 0; i < len(text); {
		tail := text[i:]
		// Treat echoes, comments and raw blocks as opaque to directive
		// expansion. GoBlade owns their syntax and diagnostics.
		open, end := protected(text, i)
		if open != 0 {
			stop := delimitedEnd(tail, open, end)
			if stop < 0 {
				break
			}
			i += stop
			continue
		}
		if tail[0] == '<' {
			if next := skipComponentTag(text, i, namespaces); next > i {
				i = next
				continue
			}
			i++
			continue
		}
		if tail[0] != '@' {
			i++
			continue
		}
		if strings.HasPrefix(tail, "@@") {
			i = skipEscapedDirective(text, i)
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
		} else if j < len(text) && word(replacement[len(replacement)-1]) && needsTagBoundary(text, j) {
			// Discarding an argument list on @else/@endif must not fuse the
			// rewritten tag with a following word, directive, or parenthesized text.
			replacement += `{{ "" }}`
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

func byteAt(s string, i int) byte {
	if i >= 0 && i < len(s) {
		return s[i]
	}
	return 0
}

func space(b byte) bool { return b == ' ' || b >= '\t' && b <= '\r' }

func needsTagBoundary(text string, j int) bool {
	if word(text[j]) || text[j] == '@' {
		return true
	}
	k := j
	for k < len(text) && (text[k] == ' ' || text[k] == '\t') {
		k++
	}
	return k < len(text) && text[k] == '('
}

func skipEscapedDirective(text string, i int) int {
	// Advance past @@ and any immediately following escaped directive name and
	// parenthesized argument list so content like @@device("@desktop") stays literal.
	j := i + 2
	if j >= len(text) || !word(text[j]) {
		return j
	}
	for j < len(text) && word(text[j]) {
		j++
	}
	if strings.HasPrefix(text[j:], "::") && j+2 < len(text) && word(text[j+2]) {
		j += 2
		for j < len(text) && word(text[j]) {
			j++
		}
	}
	argStart := j
	for argStart < len(text) && (text[argStart] == ' ' || text[argStart] == '\t') {
		argStart++
	}
	if argStart < len(text) && text[argStart] == '(' {
		if end := argumentEnd(text, argStart); end >= 0 {
			return end
		}
	}
	return j
}

func skipComponentTag(text string, start int, namespaces map[string]string) int {
	i := start + 1
	if byteAt(text, i) == '/' {
		i++
	}
	n := i
	for b := byteAt(text, i); word(b) || b == '-' || b == '.'; b = byteAt(text, i) {
		i++
	}
	switch {
	case strings.HasPrefix(text[n:], "x-"):
		i = n + 2
	case byteAt(text, i) == ':':
		ns := text[n:i]
		if ns != "x" {
			if _, ok := namespaces[ns]; !ok {
				return start
			}
		}
		i++
	default:
		return start
	}
	name := i
	for b := byteAt(text, i); word(b) || b == '-' || b == '.' || b == ':'; b = byteAt(text, i) {
		i++
	}
	b := byteAt(text, i)
	if i == name || (b != '>' && b != '/' && !space(b)) {
		return start
	}
	for i < len(text) {
		if open, end := protected(text, i); open != 0 {
			stop := delimitedEnd(text[i:], open, end)
			if stop < 0 {
				return start
			}
			i += stop
			continue
		}
		c := text[i]
		if c == '>' {
			return i + 1
		}
		if c == '\'' || c == '"' {
			i = skipQuoted(text, i)
			continue
		}
		i++
	}
	return start
}

func protected(text string, i int) (int, string) {
	source := text[i:]
	notEscaped := i == 0 || text[i-1] != '@'
	boundary := i == 0 || (!word(text[i-1]) && text[i-1] != '@')
	switch {
	case strings.HasPrefix(source, "{{--"):
		return 4, "--}}"
	case strings.HasPrefix(source, "{{{"):
		return 3, "}}}"
	case strings.HasPrefix(source, "{{"):
		return 2, "}}"
	case strings.HasPrefix(source, "{!!"):
		return 3, "!!}"
	case notEscaped && rawTag(source, "@verbatim"):
		return len("@verbatim"), "@endverbatim"
	case boundary && rawTag(source, "@code") && !strings.HasPrefix(strings.TrimLeft(source[len("@code"):], " \t"), "("):
		return len("@code"), "@endcode"
	case boundary && rawTag(source, "@php") && !strings.HasPrefix(strings.TrimLeft(source[len("@php"):], " \t"), "("):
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
			if end == "@endverbatim" {
				if len(source)-i >= len(end) && strings.EqualFold(source[i:i+len(end)], end) {
					return i + len(end)
				}
				i++
				continue
			}
			if (i == 0 || (!word(source[i-1]) && source[i-1] != '@')) && rawTag(source[i:], end) {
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
