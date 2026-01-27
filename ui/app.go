package ui

import (
	"fmt"
	"space_finder/scanner"
	"space_finder/types"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// App represents the TUI application
type App struct {
	app       *tview.Application
	tree      *tview.TreeView
	statusBar *tview.TextView
	root      *types.TreeNode
	sortMode  types.SortMode
}

// NewApp creates a new TUI application
func NewApp(root *types.TreeNode) *App {
	return &App{
		app:      tview.NewApplication(),
		root:     root,
		sortMode: types.BySize,
	}
}

// Run starts the TUI application
func (a *App) Run() error {
	// Create the tree view
	a.tree = tview.NewTreeView()
	a.tree.SetBorder(true)
	a.tree.SetTitle(" Space Finder ")

	// Create status bar
	a.statusBar = tview.NewTextView()
	a.statusBar.SetDynamicColors(true)
	a.statusBar.SetTextAlign(tview.AlignCenter)
	a.updateStatusBar()

	// Create help bar
	helpBar := tview.NewTextView()
	helpBar.SetDynamicColors(true)
	helpBar.SetText("[yellow]↑/↓[white]: Navigate  [yellow]Enter/Space[white]: Expand/Collapse  [yellow]s[white]: Toggle Sort  [yellow]q[white]: Quit")
	helpBar.SetTextAlign(tview.AlignCenter)

	// Build the tree
	a.buildTree()

	// Set up tree selection handler (Enter key)
	a.tree.SetSelectedFunc(func(node *tview.TreeNode) {
		a.toggleExpansion(node)
	})

	// Create layout
	flex := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(a.tree, 0, 1, true).
		AddItem(a.statusBar, 1, 0, false).
		AddItem(helpBar, 1, 0, false)

	// Set up keyboard shortcuts
	a.app.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Rune() {
		case 'q', 'Q':
			a.app.Stop()
			return nil
		case 's', 'S':
			a.toggleSort()
			return nil
		case ' ':
			// Handle Space key for expand/collapse
			currentNode := a.tree.GetCurrentNode()
			if currentNode != nil {
				a.toggleExpansion(currentNode)
			}
			return nil
		}
		return event
	})

	// Set root and run
	a.app.SetRoot(flex, true)
	return a.app.Run()
}

// buildTree constructs the tview TreeView from the TreeNode structure
func (a *App) buildTree() {
	// Sort the tree first
	scanner.SortNodes(a.root, a.sortMode)

	// Create root tree node
	rootTreeNode := tview.NewTreeNode(a.formatNode(a.root))
	rootTreeNode.SetColor(tcell.ColorBlue)
	rootTreeNode.SetReference(a.root)
	rootTreeNode.SetExpanded(true)

	// Add children recursively
	a.addChildren(rootTreeNode, a.root)

	// Set root
	a.tree.SetRoot(rootTreeNode)
	a.tree.SetCurrentNode(rootTreeNode)
}

// addChildren recursively adds child nodes to the tree
func (a *App) addChildren(treeNode *tview.TreeNode, node *types.TreeNode) {
	for _, child := range node.Children {
		childTreeNode := tview.NewTreeNode(a.formatNode(child))
		childTreeNode.SetReference(child)

		// Set color based on type
		if child.IsDir {
			childTreeNode.SetColor(tcell.ColorBlue)
			// Collapse directories by default
			childTreeNode.SetExpanded(false)
		} else {
			// Color files based on size
			if child.Size > 100*1024*1024 { // > 100 MB
				childTreeNode.SetColor(tcell.ColorRed)
			} else if child.Size > 10*1024*1024 { // > 10 MB
				childTreeNode.SetColor(tcell.ColorYellow)
			} else {
				childTreeNode.SetColor(tcell.ColorWhite)
			}
		}

		treeNode.AddChild(childTreeNode)

		// Recursively add grandchildren if it's a directory
		if child.IsDir && len(child.Children) > 0 {
			a.addChildren(childTreeNode, child)
		}
	}
}

// formatNode formats a node for display
func (a *App) formatNode(node *types.TreeNode) string {
	sizeStr := humanReadableSize(node.Size)
	percentStr := fmt.Sprintf("%.1f%%", node.GetPercentage())

	warning := ""
	if node.IsCacheFolder() {
		warning = " ⚠"
	}

	dirIndicator := ""
	if node.IsDir {
		dirIndicator = "/"
	}

	return fmt.Sprintf("%8s (%6s)%s %s%s", sizeStr, percentStr, warning, node.Name, dirIndicator)
}

// humanReadableSize converts bytes to human-readable format
func humanReadableSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}

	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}

	units := []string{"KB", "MB", "GB", "TB", "PB"}
	return fmt.Sprintf("%.1f %s", float64(bytes)/float64(div), units[exp])
}

// toggleSort toggles between size and name sorting
func (a *App) toggleSort() {
	if a.sortMode == types.BySize {
		a.sortMode = types.ByName
	} else {
		a.sortMode = types.BySize
	}

	a.updateStatusBar()
	a.buildTree()
}

// toggleExpansion toggles the expansion state of a tree node
func (a *App) toggleExpansion(node *tview.TreeNode) {
	node.SetExpanded(!node.IsExpanded())
}

// updateStatusBar updates the status bar text
func (a *App) updateStatusBar() {
	sortModeStr := "Size"
	if a.sortMode == types.ByName {
		sortModeStr = "Name"
	}
	a.statusBar.SetText(fmt.Sprintf("[green]Sort Mode: [white]%s", sortModeStr))
}
