package telemetry

import (
	"strings"

	"go.opentelemetry.io/collector/pdata/pcommon"
)

// attributeTerm is an `@key=value` term of a filter.
type attributeTerm struct {
	key   string
	value string
}

// parsedFilter is the parsed input of a filter box.
type parsedFilter struct {
	// text is the input without its attribute terms. It is matched as one
	// substring, as the whole input was before attribute terms existed.
	text string
	// attributes are the `@key=value` terms. All of them must match.
	attributes []attributeTerm
}

// parseFilter splits a filter input into attribute terms and text.
// A whitespace-separated term is an attribute term only if it starts with `@`
// and contains `=`. The key is the part before the first `=`, and the value is
// the rest. There is no escaping. Input without attribute terms is kept as
// typed, so plain filters match exactly as before. When attribute terms are
// removed, the remaining words are joined with single spaces.
func parseFilter(input string) parsedFilter {
	var f parsedFilter
	var words []string
	for _, term := range strings.Fields(input) {
		if key, value, ok := strings.Cut(term, "="); ok && strings.HasPrefix(key, "@") {
			f.attributes = append(f.attributes, attributeTerm{key: key[1:], value: value})
			continue
		}
		words = append(words, term)
	}
	if len(f.attributes) == 0 {
		f.text = input
		return f
	}
	f.text = strings.Join(words, " ")
	return f
}

// matchAttributes reports whether every attribute term matches. For each term,
// the maps are searched in order and the first map that has the key decides,
// so pass the most specific attributes first (for example log record, scope,
// then resource). Values compare as strings (pcommon.Value.AsString), exactly.
func (f parsedFilter) matchAttributes(maps ...pcommon.Map) bool {
	for _, term := range f.attributes {
		if !matchAttribute(term, maps) {
			return false
		}
	}
	return true
}

func matchAttribute(term attributeTerm, maps []pcommon.Map) bool {
	for _, m := range maps {
		if v, ok := m.Get(term.key); ok {
			return v.AsString() == term.value
		}
	}
	return false
}
