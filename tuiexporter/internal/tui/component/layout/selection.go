package layout

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func selectedStyle() tcell.Style {
	return tcell.StyleDefault.Foreground(tcell.ColorBlack).Background(tview.Styles.PrimaryTextColor)
}

func NewSelectableTable() *tview.Table {
	return tview.NewTable().SetSelectable(true, false).SetSelectedStyle(selectedStyle())
}

func NewTreeNode(text string) *tview.TreeNode {
	return tview.NewTreeNode(text).SetSelectedTextStyle(selectedStyle())
}
