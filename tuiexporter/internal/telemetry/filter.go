package telemetry

import (
	"strings"
	"unicode"

	"go.opentelemetry.io/collector/pdata/pcommon"
)

// AttributeTerm is an `@key=value` term of a filter.
type AttributeTerm struct {
	Key   string
	Value string
}

// Filter is the parsed input of a filter box.
type Filter struct {
	// Text is the input without its attribute terms. It is matched as one
	// substring, as the whole input was before attribute terms existed.
	Text string
	// Attributes are the `@key=value` terms. All of them must match.
	Attributes []AttributeTerm
}

// ParseFilter splits a filter input into attribute terms and text.
// A whitespace-separated term is an attribute term only if it starts with `@`
// and contains `=`. The key is the part before the first `=`, and the value is
// the rest. There is no escaping. Input without attribute terms is kept as
// typed, so plain filters match exactly as before.
func ParseFilter(input string) Filter {
	var f Filter
	var text strings.Builder
	rest := input
	for rest != "" {
		// Each step takes the whitespace before a term, then the term.
		termStart := strings.IndexFunc(rest, func(r rune) bool { return !unicode.IsSpace(r) })
		if termStart < 0 {
			text.WriteString(rest)
			break
		}
		termEnd := strings.IndexFunc(rest[termStart:], unicode.IsSpace)
		if termEnd < 0 {
			termEnd = len(rest)
		} else {
			termEnd += termStart
		}
		space, term := rest[:termStart], rest[termStart:termEnd]
		rest = rest[termEnd:]

		if key, value, ok := strings.Cut(term, "="); ok && strings.HasPrefix(key, "@") {
			f.Attributes = append(f.Attributes, AttributeTerm{Key: key[1:], Value: value})
			continue
		}
		text.WriteString(space)
		text.WriteString(term)
	}
	if len(f.Attributes) == 0 {
		f.Text = input
		return f
	}
	f.Text = strings.TrimSpace(text.String())
	return f
}

// MatchAttributes reports whether every attribute term matches. For each term,
// the maps are searched in order and the first map that has the key decides,
// so pass the most specific attributes first (for example log record, scope,
// then resource). Values compare as strings (pcommon.Value.AsString), exactly.
func (f Filter) MatchAttributes(maps ...pcommon.Map) bool {
	for _, term := range f.Attributes {
		if !matchAttribute(term, maps) {
			return false
		}
	}
	return true
}

func matchAttribute(term AttributeTerm, maps []pcommon.Map) bool {
	for _, m := range maps {
		if v, ok := m.Get(term.Key); ok {
			return v.AsString() == term.Value
		}
	}
	return false
}
