package timeline

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/ymtdzzz/otel-tui/tuiexporter/internal/datetime"
	"github.com/ymtdzzz/otel-tui/tuiexporter/internal/telemetry"
	"github.com/ymtdzzz/otel-tui/tuiexporter/internal/tui/component/layout"
	"go.opentelemetry.io/collector/pdata/ptrace"
)

type detail struct {
	commands      *tview.TextView
	view          *tview.Flex
	tree          *tview.TreeView
	resizeManager *layout.ResizeManager
}

func newDetail(
	commands *tview.TextView,
	resizeManager *layout.ResizeManager,
) *detail {
	container := tview.NewFlex().SetDirection(tview.FlexRow)
	container.SetTitle("Details (d)").SetBorder(true)

	detail := &detail{
		commands:      commands,
		view:          container,
		resizeManager: resizeManager,
	}

	detail.update(nil)

	return detail
}

func (d *detail) update(span *telemetry.SpanData) {
	d.view.Clear()
	d.tree = d.getSpanInfoTree(span)
	d.updateCommands()
	d.view.AddItem(d.tree, 0, 1, true)
}

func (d *detail) getSpanInfoTree(span *telemetry.SpanData) *tview.TreeView {
	if span == nil {
		return tview.NewTreeView()
	}
	traceID := span.Span.TraceID().String()
	sname := telemetry.GetServiceNameFromResource(span.ResourceSpan.Resource())
	root := layout.NewTreeNode(fmt.Sprintf("%s (%s)", sname, traceID))
	tree := tview.NewTreeView().SetRoot(root).SetCurrentNode(root)

	spanID := span.Span.SpanID().String()
	spanNode := layout.NewTreeNode(fmt.Sprintf("span id: %s", spanID))
	root.AddChild(spanNode)

	parentSpanID := span.Span.ParentSpanID().String()
	parentSpanNode := layout.NewTreeNode(fmt.Sprintf("parent span id: %s", parentSpanID))
	root.AddChild(parentSpanNode)

	state := span.Span.TraceState().AsRaw()
	stateNode := layout.NewTreeNode(fmt.Sprintf("trace state: %s", state))
	root.AddChild(stateNode)

	status := layout.NewTreeNode("Status")
	smessage := span.Span.Status().Message()
	smessageNode := layout.NewTreeNode(fmt.Sprintf("message: %s", smessage))
	status.AddChild(smessageNode)
	scode := span.Span.Status().Code()
	scodeText := ""
	if scode == ptrace.StatusCodeError {
		scodeText = fmt.Sprintf("code: %s ⚠️", scode)
	} else {
		scodeText = fmt.Sprintf("code: %s", scode)
	}
	scodeNode := layout.NewTreeNode(scodeText)
	status.AddChild(scodeNode)
	root.AddChild(status)

	flags := span.Span.Flags()
	flagsNode := layout.NewTreeNode(fmt.Sprintf("flags: %d", flags))
	root.AddChild(flagsNode)

	name := span.Span.Name()
	nameNode := layout.NewTreeNode(fmt.Sprintf("name: %s", name))
	root.AddChild(nameNode)

	kind := span.Span.Kind()
	kindNode := layout.NewTreeNode(fmt.Sprintf("kind: %s", kind))
	root.AddChild(kindNode)

	duration := span.Span.EndTimestamp().AsTime().Sub(span.Span.StartTimestamp().AsTime())
	durationNode := layout.NewTreeNode(fmt.Sprintf("duration: %s", duration.String()))
	root.AddChild(durationNode)

	startTime := datetime.GetFullTime(span.Span.StartTimestamp().AsTime())
	startTimeNode := layout.NewTreeNode(fmt.Sprintf("start time: %s", startTime))
	root.AddChild(startTimeNode)

	endTime := datetime.GetFullTime(span.Span.EndTimestamp().AsTime())
	endTimeNode := layout.NewTreeNode(fmt.Sprintf("end time: %s", endTime))
	root.AddChild(endTimeNode)

	dropped := span.Span.DroppedAttributesCount()
	droppedNode := layout.NewTreeNode(fmt.Sprintf("dropped attributes count: %d", dropped))
	root.AddChild(droppedNode)

	droppedEvents := span.Span.DroppedEventsCount()
	droppedEventsNode := layout.NewTreeNode(fmt.Sprintf("dropped events count: %d", droppedEvents))
	root.AddChild(droppedEventsNode)

	droppedLinks := span.Span.DroppedLinksCount()
	droppedLinksNode := layout.NewTreeNode(fmt.Sprintf("dropped links count: %d", droppedLinks))
	root.AddChild(droppedLinksNode)

	attrs := layout.NewTreeNode("Attributes")
	layout.AppendAttrsSorted(attrs, span.Span.Attributes())
	root.AddChild(attrs)

	// events
	events := layout.NewTreeNode("Events")
	for ei := 0; ei < span.Span.Events().Len(); ei++ {
		event := span.Span.Events().At(ei)
		name := event.Name()
		eventNode := layout.NewTreeNode(name)

		timestamp := datetime.GetFullTime(event.Timestamp().AsTime())
		timestampNode := layout.NewTreeNode(fmt.Sprintf("timestamp: %s", timestamp))
		eventNode.AddChild(timestampNode)

		dropped := event.DroppedAttributesCount()
		droppedNode := layout.NewTreeNode(fmt.Sprintf("dropped attributes count: %d", dropped))
		eventNode.AddChild(droppedNode)

		attrs := layout.NewTreeNode("Attributes")
		layout.AppendAttrsSorted(attrs, event.Attributes())
		eventNode.AddChild(attrs)

		events.AddChild(eventNode)
	}
	root.AddChild(events)

	// links
	links := layout.NewTreeNode("Links")
	for li := 0; li < span.Span.Links().Len(); li++ {
		link := span.Span.Links().At(li)
		linkNode := layout.NewTreeNode(fmt.Sprintf("link %d", li))

		linkTraceID := link.TraceID().String()
		linkTraceIDNode := layout.NewTreeNode(fmt.Sprintf("trace id: %s", linkTraceID))
		linkNode.AddChild(linkTraceIDNode)

		linkSpanID := link.SpanID().String()
		linkSpanIDNode := layout.NewTreeNode(fmt.Sprintf("span id: %s", linkSpanID))
		linkNode.AddChild(linkSpanIDNode)

		linkFlags := link.Flags()
		linkFlagsNode := layout.NewTreeNode(fmt.Sprintf("flags: %d", linkFlags))
		linkNode.AddChild(linkFlagsNode)

		linkState := link.TraceState().AsRaw()
		linkStateNode := layout.NewTreeNode(fmt.Sprintf("trace state: %s", linkState))
		linkNode.AddChild(linkStateNode)

		linkDropped := link.DroppedAttributesCount()
		linkDroppedNode := layout.NewTreeNode(fmt.Sprintf("dropped attributes count: %d", linkDropped))
		linkNode.AddChild(linkDroppedNode)

		attrs := layout.NewTreeNode("Attributes")
		layout.AppendAttrsSorted(attrs, link.Attributes())
		linkNode.AddChild(attrs)

		links.AddChild(linkNode)
	}
	root.AddChild(links)

	// resource info
	rs := span.ResourceSpan
	r := rs.Resource()
	resource := layout.NewTreeNode("Resource")
	root.AddChild(resource)
	rdropped := layout.NewTreeNode(fmt.Sprintf("dropped attributes count: %d", r.DroppedAttributesCount()))
	resource.AddChild(rdropped)
	rschema := layout.NewTreeNode(fmt.Sprintf("schema url: %s", rs.SchemaUrl()))
	resource.AddChild(rschema)

	rattrs := layout.NewTreeNode("Attributes")
	layout.AppendAttrsSorted(rattrs, r.Attributes())
	resource.AddChild(rattrs)

	// scope info
	scopes := layout.NewTreeNode("Scopes")
	for si := 0; si < rs.ScopeSpans().Len(); si++ {
		ss := rs.ScopeSpans().At(si)
		scope := layout.NewTreeNode(ss.Scope().Name())
		sschema := layout.NewTreeNode(fmt.Sprintf("schema url: %s", ss.SchemaUrl()))
		scope.AddChild(sschema)

		scope.AddChild(layout.NewTreeNode(fmt.Sprintf("version: %s", ss.Scope().Version())))
		scope.AddChild(layout.NewTreeNode(fmt.Sprintf("dropped attributes count: %d", ss.Scope().DroppedAttributesCount())))

		attrs := layout.NewTreeNode("Attributes")
		layout.AppendAttrsSorted(attrs, ss.Scope().Attributes())
		scope.AddChild(attrs)

		scopes.AddChild(scope)
	}
	resource.AddChild(scopes)

	tree.SetSelectedFunc(func(node *tview.TreeNode) {
		node.SetExpanded(!node.IsExpanded())
	})

	layout.AttachModalForTreeAttributes(tree, d.updateCommands)

	return tree
}

func (d *detail) updateCommands() {
	keyMaps := layout.KeyMaps{
		{
			Key:         tcell.NewEventKey(tcell.KeyEnter, ' ', tcell.ModNone),
			Description: "Toggle folding (parent), Show full text (child)",
		},
	}
	keyMaps.Merge(d.resizeManager.KeyMaps())
	layout.RegisterCommandList(d.commands, d.tree, nil, keyMaps)
}
