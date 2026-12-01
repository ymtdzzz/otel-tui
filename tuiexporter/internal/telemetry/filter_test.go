package telemetry

import (
	"testing"

	"github.com/jonboulle/clockwork"
	"github.com/stretchr/testify/assert"
	"go.opentelemetry.io/collector/pdata/plog"
)

func TestParseFilter(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  Filter
	}{
		{
			name:  "empty",
			input: "",
			want:  Filter{},
		},
		{
			name:  "text only is kept as typed",
			input: " failed  to connect ",
			want:  Filter{Text: " failed  to connect "},
		},
		{
			name:  "attribute term",
			input: "@session.id=abc",
			want:  Filter{Attributes: []AttributeTerm{{Key: "session.id", Value: "abc"}}},
		},
		{
			name:  "attribute terms around text",
			input: "@a=1 failed to connect @b=2",
			want: Filter{
				Text:       "failed to connect",
				Attributes: []AttributeTerm{{Key: "a", Value: "1"}, {Key: "b", Value: "2"}},
			},
		},
		{
			name:  "value keeps later equals signs",
			input: "@query=a=b",
			want:  Filter{Attributes: []AttributeTerm{{Key: "query", Value: "a=b"}}},
		},
		{
			name:  "empty value",
			input: "@user.id=",
			want:  Filter{Attributes: []AttributeTerm{{Key: "user.id", Value: ""}}},
		},
		{
			name:  "equals without @ is text",
			input: "status=500",
			want:  Filter{Text: "status=500"},
		},
		{
			name:  "@ without equals is text",
			input: "@channel",
			want:  Filter{Text: "@channel"},
		},
		{
			name:  "@ inside a term is text",
			input: "user@example.com a=b",
			want:  Filter{Text: "user@example.com a=b"},
		},
		{
			name:  "text between terms keeps its spacing",
			input: "retry  @a=1  in 5s",
			want: Filter{
				Text:       "retry  in 5s",
				Attributes: []AttributeTerm{{Key: "a", Value: "1"}},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, ParseFilter(tt.input))
		})
	}
}

// addAttrLog adds one log with the given body and attributes on the record,
// scope and resource.
func addAttrLog(t *testing.T, store *Store, svc, body string, record, scope, resource map[string]any) {
	t.Helper()
	logs := plog.NewLogs()
	rl := logs.ResourceLogs().AppendEmpty()
	assert.NoError(t, rl.Resource().Attributes().FromRaw(mergeRaw(map[string]any{"service.name": svc}, resource)))
	sl := rl.ScopeLogs().AppendEmpty()
	assert.NoError(t, sl.Scope().Attributes().FromRaw(scope))
	lr := sl.LogRecords().AppendEmpty()
	lr.Body().SetStr(body)
	assert.NoError(t, lr.Attributes().FromRaw(record))
	store.AddLog(&logs)
}

func mergeRaw(a, b map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range a {
		out[k] = v
	}
	for k, v := range b {
		out[k] = v
	}
	return out
}

func filteredBodies(store *Store) []string {
	logs := *store.GetFilteredLogs()
	bodies := make([]string, 0, len(logs))
	for _, l := range logs {
		bodies = append(bodies, l.Log.Body().AsString())
	}
	return bodies
}

func TestStoreLogFiltersByAttributes(t *testing.T) {
	store := NewStore(clockwork.NewRealClock())
	addAttrLog(t, store, "checkout", "failed to connect", map[string]any{"session.id": "abc"}, nil, nil)
	addAttrLog(t, store, "checkout", "connected", nil, map[string]any{"session.id": "abc"}, nil)
	addAttrLog(t, store, "payment", "failed to connect", nil, nil, map[string]any{"session.id": "abc"})
	addAttrLog(t, store, "payment", "failed to connect", map[string]any{"session.id": "xyz"}, nil, nil)
	addAttrLog(t, store, "checkout", "retrying", map[string]any{"http.status_code": int64(500)}, nil, nil)
	// The record's value wins over the resource's for the same key.
	addAttrLog(t, store, "checkout", "shadowed", map[string]any{"session.id": "xyz"}, nil, map[string]any{"session.id": "abc"})

	tests := []struct {
		name   string
		filter string
		want   []string
	}{
		{
			name:   "record, scope and resource attributes",
			filter: "@session.id=abc",
			want:   []string{"failed to connect", "connected", "failed to connect"},
		},
		{
			name:   "attribute and text",
			filter: "checkout @session.id=abc",
			want:   []string{"failed to connect", "connected"},
		},
		{
			name:   "remaining text is one substring",
			filter: "@session.id=abc failed to connect",
			want:   []string{"failed to connect", "failed to connect"},
		},
		{
			name:   "all attribute terms must match",
			filter: "@session.id=abc @service.name=payment",
			want:   []string{"failed to connect"},
		},
		{
			name:   "non-string values compare as strings",
			filter: "@http.status_code=500",
			want:   []string{"retrying"},
		},
		{
			name:   "exact value match",
			filter: "@session.id=ab",
			want:   []string{},
		},
		{
			name:   "missing key",
			filter: "@user.id=abc",
			want:   []string{},
		},
		{
			name:   "text without attribute terms is unchanged",
			filter: "failed to connect",
			want:   []string{"failed to connect", "failed to connect", "failed to connect"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store.ApplyFilterLogs(tt.filter)
			assert.Equal(t, tt.want, filteredBodies(store))
		})
	}
}
