package trace

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/ymtdzzz/otel-tui/tuiexporter/internal/test"
	"go.opentelemetry.io/collector/pdata/pcommon"
	"go.opentelemetry.io/collector/pdata/ptrace"
)

func traceAt(t *testing.T, traceID int, start time.Time) ptrace.Traces {
	t.Helper()
	payload, _ := test.GenerateOTLPTracesPayload(t, traceID, 1, []int{1}, [][]int{{1}})
	span := payload.ResourceSpans().At(0).ScopeSpans().At(0).Spans().At(0)
	span.SetStartTimestamp(pcommon.NewTimestampFromTime(start))
	span.SetEndTimestamp(pcommon.NewTimestampFromTime(start.Add(time.Millisecond)))
	return payload
}

func TestTableKeepsSelectedTraceWhenOlderTracesArrive(t *testing.T) {
	_, page, screen, store := setupTracePage(t)
	base := time.Date(2025, 11, 9, 12, 0, 0, 0, time.UTC)

	newer := traceAt(t, 1, base.Add(2*time.Second))
	store.AddSpan(&newer)
	test.Render(t, page.view, screen)
	row, _ := page.table.table.GetSelection()
	assert.Equal(t, 1, row)

	older := traceAt(t, 2, base.Add(time.Second))
	store.AddSpan(&older)
	test.Render(t, page.view, screen)

	row, _ = page.table.table.GetSelection()
	assert.Equal(t, 2, row)
	assert.Equal(t, newer.ResourceSpans().At(0).ScopeSpans().At(0).Spans().At(0).TraceID().String(), store.GetTraceIDByFilteredIdx(row-1))
}

func TestTableKeepsDetailsWhenSelectedTraceMoves(t *testing.T) {
	_, page, screen, store := setupTracePage(t)
	base := time.Date(2025, 11, 9, 12, 0, 0, 0, time.UTC)

	newer := traceAt(t, 1, base.Add(2*time.Second))
	store.AddSpan(&newer)
	test.Render(t, page.view, screen)
	tree := page.table.detail.tree

	older := traceAt(t, 2, base.Add(time.Second))
	store.AddSpan(&older)
	test.Render(t, page.view, screen)

	row, _ := page.table.table.GetSelection()
	assert.Equal(t, 2, row)
	// The selected trace is the same, so the Details pane keeps its folding and scroll position.
	assert.Same(t, tree, page.table.detail.tree)
}

func TestTableUpdatesDetailsWhenAnotherTraceIsSelected(t *testing.T) {
	_, page, screen, store := setupTracePage(t)
	base := time.Date(2025, 11, 9, 12, 0, 0, 0, time.UTC)

	newer := traceAt(t, 1, base.Add(2*time.Second))
	store.AddSpan(&newer)
	older := traceAt(t, 2, base.Add(time.Second))
	store.AddSpan(&older)
	test.Render(t, page.view, screen)
	// The selection followed the newer trace to row 2.
	row, _ := page.table.table.GetSelection()
	assert.Equal(t, 2, row)
	tree := page.table.detail.tree

	// The user moves the selection to the older trace.
	page.table.table.Select(1, 0)
	test.Render(t, page.view, screen)

	assert.NotSame(t, tree, page.table.detail.tree)
	assert.Equal(t, (*store.GetFilteredSvcSpans())[0], page.table.selected)
}

// parentOf returns a copy of child whose span ID is the parent span ID of
// child, so it becomes the service root span of child's trace and service.
func parentOf(child ptrace.Traces, start time.Time) ptrace.Traces {
	parent := ptrace.NewTraces()
	child.CopyTo(parent)
	span := parent.ResourceSpans().At(0).ScopeSpans().At(0).Spans().At(0)
	span.SetSpanID(span.ParentSpanID())
	span.SetParentSpanID([8]byte{})
	span.SetStartTimestamp(pcommon.NewTimestampFromTime(start))
	span.SetEndTimestamp(pcommon.NewTimestampFromTime(start.Add(time.Millisecond)))
	return parent
}

func TestTableKeepsDetailsWhenSelectedTraceMovesToANewerRootSpan(t *testing.T) {
	_, page, screen, store := setupTracePage(t)
	base := time.Date(2025, 11, 9, 12, 0, 0, 0, time.UTC)

	child := traceAt(t, 1, base.Add(2*time.Second))
	store.AddSpan(&child)
	test.Render(t, page.view, screen)
	row, _ := page.table.table.GetSelection()
	assert.Equal(t, 1, row)
	tree := page.table.detail.tree
	selected := page.table.selected

	// The parent of the selected span arrives and replaces the row's span.
	parent := parentOf(child, base.Add(2*time.Second))
	store.AddSpan(&parent)
	// An older trace sorts in above the selected row, so the selection moves
	// from row 1 to row 2.
	older := traceAt(t, 2, base.Add(time.Second))
	store.AddSpan(&older)
	test.Render(t, page.view, screen)

	row, _ = page.table.table.GetSelection()
	assert.Equal(t, 2, row)
	svcSpans := *store.GetFilteredSvcSpans()
	parentSpanID := parent.ResourceSpans().At(0).ScopeSpans().At(0).Spans().At(0).SpanID()
	assert.Equal(t, parentSpanID, svcSpans[row-1].Span.SpanID())
	// t.selected picks up the newer span of the same row.
	assert.NotSame(t, selected, page.table.selected)
	assert.Same(t, svcSpans[row-1], page.table.selected)
	// The row is the same trace and service, so the Details pane is left alone.
	assert.Same(t, tree, page.table.detail.tree)
}
