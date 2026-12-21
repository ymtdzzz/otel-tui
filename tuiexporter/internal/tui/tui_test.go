package tui

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/stretchr/testify/assert"
	"github.com/ymtdzzz/otel-tui/tuiexporter/internal/tui/component/layout"
)

// Related issue: https://github.com/ymtdzzz/otel-tui/issues/361
func TestBoxBackgroundIsTerminalDefault(t *testing.T) {
	sw, sh := 20, 10
	screen := tcell.NewSimulationScreen("")
	if err := screen.Init(); err != nil {
		t.Fatalf("failed to initialize screen: %v", err)
	}
	screen.SetSize(sw, sh)

	// Prefill the screen with a distinct background. This makes the test
	// fail when a widget skips painting its background: an untouched cell
	// would keep the prefill color instead of the terminal default.
	prefill := tcell.StyleDefault.Background(tcell.ColorPurple)
	for y := 0; y < sh; y++ {
		for x := 0; x < sw; x++ {
			screen.SetContent(x, y, ' ', nil, prefill)
		}
	}

	// Draw an empty box that does not cover the whole screen, so that cells
	// outside of it keep the prefill color.
	bw, bh := sw-10, sh-4
	box := tview.NewBox()
	box.SetRect(0, 0, bw, bh)
	box.Draw(screen)

	// The interior of the box is painted with the terminal default
	// background, not with tview's opaque black default.
	_, _, style, _ := screen.GetContent(bw/2, bh/2)
	_, background, _ := style.Decompose()
	assert.Equal(t, tcell.ColorDefault, background)

	// The prefill is still visible outside of the box, which proves that
	// the box really painted the interior cell inspected above.
	_, _, style, _ = screen.GetContent(bw+(sw-bw)/2, bh+(sh-bh)/2)
	_, background, _ = style.Decompose()
	assert.Equal(t, tcell.ColorPurple, background)

	table := layout.NewSelectableTable().SetCell(0, 0, tview.NewTableCell("X"))
	node := layout.NewTreeNode("X")
	tree := tview.NewTreeView().SetRoot(node).SetCurrentNode(node)
	for name, widget := range map[string]tview.Primitive{"table": table, "tree": tree} {
		t.Run(name, func(t *testing.T) {
			screen.Clear()
			widget.SetRect(0, 0, bw, bh)
			widget.Draw(screen)
			ch, _, style, _ := screen.GetContent(0, 0)
			fg, bg, _ := style.Decompose()
			assert.Equal(t, 'X', ch)
			assert.Equal(t, tcell.ColorBlack, fg)
			assert.Equal(t, tview.Styles.PrimaryTextColor, bg)
		})
	}
}
