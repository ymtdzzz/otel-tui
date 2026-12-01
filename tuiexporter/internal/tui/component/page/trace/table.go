package trace

import (
	"log"
	"slices"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/ymtdzzz/otel-tui/tuiexporter/internal/telemetry"
	"github.com/ymtdzzz/otel-tui/tuiexporter/internal/tui/component/filter"
	"github.com/ymtdzzz/otel-tui/tuiexporter/internal/tui/component/layout"
	"github.com/ymtdzzz/otel-tui/tuiexporter/internal/tui/component/navigation"
	ctable "github.com/ymtdzzz/otel-tui/tuiexporter/internal/tui/component/table"
)

type table struct {
	store    *telemetry.Store
	view     *tview.Flex
	table    *tview.Table
	spanData *ctable.SpanDataForTable
	filter   *filter.Filter
	detail   *detail
	selected *telemetry.SpanData
	// following is set while the table moves the selection to the row its
	// selected item moved to. The item is the same, so the panes are left alone.
	following bool
}

func newTable(
	commands *tview.TextView,
	onSelectTableRow func(row, column int),
	store *telemetry.Store,
	detail *detail,
	resizeManager *layout.ResizeManager,
) *table {
	container := tview.NewFlex().SetDirection(tview.FlexRow)
	container.SetTitle("Traces (t)").SetBorder(true)

	t := tview.NewTable().
		SetBorders(false).
		SetSelectable(true, false).
		SetSelectedFunc(onSelectTableRow).
		SetFixed(1, 0)

	filter := filter.NewFilter(
		commands,
		"Filter by service or span name (/): ",
		func(inputConfirmed string, sortType telemetry.SortType) {
			store.ApplyFilterTraces(inputConfirmed, sortType)
		},
		func() {
			navigation.Focus(t)
		},
		nil,
		func(inputConfirmed string, sortType telemetry.SortType) {
			store.ApplyFilterTraces(inputConfirmed, sortType)
		},
	)

	spanData := ctable.NewSpanDataForTable(store.GetTraceCache(), store.GetFilteredSvcSpans(), filter.SortType())
	t.SetContent(&spanData)
	stable := &table{
		store:    store,
		view:     container,
		table:    t,
		spanData: &spanData,
		filter:   filter,
		detail:   detail,
	}

	t.SetSelectionChangedFunc(stable.onSelectionChangedFunc())
	store.SetOnSpanAdded(stable.onSpanAdded)

	container.
		AddItem(filter.View(), 1, 0, false).
		AddItem(t, 0, 1, true)

	stable.registerCommands(commands, resizeManager)

	return stable
}

func (t *table) registerCommands(commands *tview.TextView, resizeManager *layout.ResizeManager) {
	keyMaps := layout.KeyMaps{
		{
			Key:         tcell.NewEventKey(tcell.KeyRune, '/', tcell.ModNone),
			Description: "Search traces",
			Handler: func(_ *tcell.EventKey) *tcell.EventKey {
				if !t.filter.View().HasFocus() {
					navigation.Focus(t.filter.View())
				}
				return nil
			},
		},
		{
			Key:         tcell.NewEventKey(tcell.KeyCtrlS, ' ', tcell.ModNone),
			Description: "Toggle sort (Latency)",
			Handler: func(_ *tcell.EventKey) *tcell.EventKey {
				t.filter.RotateSortType()
				return nil
			},
		},
		{
			Key:         tcell.NewEventKey(tcell.KeyCtrlF, ' ', tcell.ModNone),
			Description: "Toggle full datetime",
			Handler: func(_ *tcell.EventKey) *tcell.EventKey {
				t.spanData.SetFullDatetime(!t.spanData.IsFullDatetime())
				return nil
			},
		},
		{
			Key:         tcell.NewEventKey(tcell.KeyRune, 'R', tcell.ModNone),
			Description: "Recalculate service root span",
			Handler: func(_ *tcell.EventKey) *tcell.EventKey {
				log.Println("Recalculate service root span")
				row, _ := t.table.GetSelection()
				if row == 0 {
					return nil
				}
				log.Printf("Recalculating service root spans")
				t.store.RecalculateServiceRootSpanByIdx(row - 1)

				return nil
			},
		},
		{
			Key:         tcell.NewEventKey(tcell.KeyCtrlX, ' ', tcell.ModNone),
			Description: "Clear all data",
			Handler: func(_ *tcell.EventKey) *tcell.EventKey {
				t.store.Flush()
				t.table.Select(0, 0)
				return nil
			},
		},
	}
	keyMaps.Merge(resizeManager.KeyMaps())
	layout.RegisterCommandList(commands, t.table, nil, keyMaps)
}

func (t *table) onSelectionChangedFunc() func(row, col int) {
	return func(row, _ int) {
		if row == 0 {
			return
		}
		spans := t.store.GetFilteredServiceSpansByIdx(row - 1)
		if spans == nil {
			return
		}
		if svcSpans := *t.store.GetFilteredSvcSpans(); row-1 < len(svcSpans) {
			t.selected = svcSpans[row-1]
		}
		if t.following {
			return
		}
		t.detail.update(spans)
		log.Printf("selected row(original): %d", row)
	}
}

// onSpanAdded keeps the selected trace selected when the new traces sort in above it.
// A row is a trace and service pair. Its span can change when a better service
// root span arrives, so the row is matched by trace ID and service name.
func (t *table) onSpanAdded() {
	if t.detail.tree.GetRoot() == nil {
		// Select the first data row (row 1), not the header (row 0)
		t.table.Select(1, 0)
		return
	}
	if t.selected == nil {
		return
	}
	traceID, svc := t.selected.Span.TraceID(), t.selected.GetServiceName()
	idx := slices.IndexFunc(*t.store.GetFilteredSvcSpans(), func(sd *telemetry.SpanData) bool {
		return sd.Span.TraceID() == traceID && sd.GetServiceName() == svc
	})
	if row, _ := t.table.GetSelection(); idx >= 0 && row != idx+1 {
		t.following = true
		t.table.Select(idx+1, 0)
		t.following = false
	}
}
