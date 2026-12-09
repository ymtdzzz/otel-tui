package telemetry

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseFilter(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  filter
	}{
		{
			name:  "empty",
			input: "",
			want:  filter{},
		},
		{
			name:  "text only is kept as typed",
			input: " failed  to connect ",
			want:  filter{text: " failed  to connect "},
		},
		{
			name:  "attribute term",
			input: "@session.id=abc",
			want:  filter{attributes: []attributeTerm{{key: "session.id", value: "abc"}}},
		},
		{
			name:  "attribute terms around text",
			input: "@a=1 failed to connect @b=2",
			want: filter{
				text:       "failed to connect",
				attributes: []attributeTerm{{key: "a", value: "1"}, {key: "b", value: "2"}},
			},
		},
		{
			name:  "value keeps later equals signs",
			input: "@query=a=b",
			want:  filter{attributes: []attributeTerm{{key: "query", value: "a=b"}}},
		},
		{
			name:  "empty value",
			input: "@user.id=",
			want:  filter{attributes: []attributeTerm{{key: "user.id", value: ""}}},
		},
		{
			name:  "equals without @ is text",
			input: "status=500",
			want:  filter{text: "status=500"},
		},
		{
			name:  "@ without equals is text",
			input: "@channel",
			want:  filter{text: "@channel"},
		},
		{
			name:  "@ inside a term is text",
			input: "user@example.com a=b",
			want:  filter{text: "user@example.com a=b"},
		},
		{
			name:  "text between terms keeps its spacing",
			input: "retry  @a=1  in 5s",
			want: filter{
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
