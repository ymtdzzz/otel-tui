package telemetry

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseFilter(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  parsedFilter
	}{
		{
			name:  "empty",
			input: "",
			want:  parsedFilter{},
		},
		{
			name:  "text only is kept as typed",
			input: " failed  to connect ",
			want:  parsedFilter{text: " failed  to connect "},
		},
		{
			name:  "attribute term",
			input: "@session.id=abc",
			want:  parsedFilter{attributes: []attributeTerm{{key: "session.id", value: "abc"}}},
		},
		{
			name:  "attribute terms around text",
			input: "@a=1 failed to connect @b=2",
			want: parsedFilter{
				text:       "failed to connect",
				attributes: []attributeTerm{{key: "a", value: "1"}, {key: "b", value: "2"}},
			},
		},
		{
			name:  "value keeps later equals signs",
			input: "@query=a=b",
			want:  parsedFilter{attributes: []attributeTerm{{key: "query", value: "a=b"}}},
		},
		{
			name:  "empty value",
			input: "@user.id=",
			want:  parsedFilter{attributes: []attributeTerm{{key: "user.id", value: ""}}},
		},
		{
			name:  "equals without @ is text",
			input: "status=500",
			want:  parsedFilter{text: "status=500"},
		},
		{
			name:  "@ without equals is text",
			input: "@channel",
			want:  parsedFilter{text: "@channel"},
		},
		{
			name:  "@ inside a term is text",
			input: "user@example.com a=b",
			want:  parsedFilter{text: "user@example.com a=b"},
		},
		{
			name:  "text around terms is joined with single spaces",
			input: "retry  @a=1  in 5s",
			want: parsedFilter{
				text:       "retry in 5s",
				attributes: []attributeTerm{{key: "a", value: "1"}},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, parseFilter(tt.input))
		})
	}
}
