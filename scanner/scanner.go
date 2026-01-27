package scanner

import (
	"fmt"
	"os"
	"path/filepath"
	"space_finder/types"
)

// ScanDirectory scans a directory and builds a tree structure with size information
func ScanDirectory(rootPath string, progressCallback func(string)) (*types.TreeNode, error) {
	// Validate that the path exists
	info, err := os.Stat(rootPath)
	if err != nil {
		return nil, fmt.Errorf("cannot access path: %w", err)
	}

	// Clean the path
	rootPath = filepath.Clean(rootPath)

	// Create root node
	root := &types.TreeNode{
		Path:   rootPath,
		Name:   filepath.Base(rootPath),
		IsDir:  info.IsDir(),
		Parent: nil,
	}

	// If it's a file, just return it
	if !info.IsDir() {
		root.Size = info.Size()
		return root, nil
	}

	// Scan the directory recursively
	scanNode(root, progressCallback)

	return root, nil
}

// scanNode recursively scans a directory node and its children
func scanNode(node *types.TreeNode, progressCallback func(string)) {
	if progressCallback != nil {
		progressCallback(node.Path)
	}

	// Read directory contents
	entries, err := os.ReadDir(node.Path)
	if err != nil {
		// Handle permission errors gracefully
		return
	}

	var totalSize int64
	var fileCount int

	for _, entry := range entries {
		childPath := filepath.Join(node.Path, entry.Name())

		// Get file info
		info, err := entry.Info()
		if err != nil {
			// Skip files we can't stat
			continue
		}

		// Create child node
		child := &types.TreeNode{
			Path:   childPath,
			Name:   entry.Name(),
			IsDir:  entry.IsDir(),
			Parent: node,
		}

		if entry.IsDir() {
			// Recursively scan subdirectory
			scanNode(child, progressCallback)
			totalSize += child.Size
			fileCount += child.FileCount
		} else {
			// It's a file
			child.Size = info.Size()
			totalSize += child.Size
			fileCount++
		}

		node.Children = append(node.Children, child)
	}

	node.Size = totalSize
	node.FileCount = fileCount
}

// SortNodes sorts the children of a node according to the specified sort mode
func SortNodes(node *types.TreeNode, mode types.SortMode) {
	if node == nil || len(node.Children) == 0 {
		return
	}

	// Sort children based on mode
	switch mode {
	case types.BySize:
		// Sort by size (descending)
		for i := 0; i < len(node.Children); i++ {
			for j := i + 1; j < len(node.Children); j++ {
				if node.Children[i].Size < node.Children[j].Size {
					node.Children[i], node.Children[j] = node.Children[j], node.Children[i]
				}
			}
		}
	case types.ByName:
		// Sort by name (ascending)
		for i := 0; i < len(node.Children); i++ {
			for j := i + 1; j < len(node.Children); j++ {
				if node.Children[i].Name > node.Children[j].Name {
					node.Children[i], node.Children[j] = node.Children[j], node.Children[i]
				}
			}
		}
	}

	// Recursively sort children
	for _, child := range node.Children {
		SortNodes(child, mode)
	}
}
