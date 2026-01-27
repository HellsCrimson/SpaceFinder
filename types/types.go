package types

// SortMode represents the sorting mode for tree nodes
type SortMode int

const (
	BySize SortMode = iota
	ByName
)

// TreeNode represents a file or directory in the tree
type TreeNode struct {
	Path      string
	Name      string
	Size      int64
	IsDir     bool
	Children  []*TreeNode
	FileCount int
	Parent    *TreeNode
}

// IsCacheFolder determines if a directory is likely a cache folder
func (n *TreeNode) IsCacheFolder() bool {
	if !n.IsDir {
		return false
	}

	// Check file count threshold
	if n.FileCount > 500 {
		return true
	}

	// Check common cache folder names
	cacheFolders := []string{
		"node_modules", "cache", ".cache", "build", "dist",
		".npm", ".yarn", "vendor", "target", "__pycache__",
	}

	for _, folder := range cacheFolders {
		if n.Name == folder {
			return true
		}
	}

	return false
}

// GetPercentage calculates the percentage of this node's size relative to its parent
func (n *TreeNode) GetPercentage() float64 {
	if n.Parent == nil || n.Parent.Size == 0 {
		return 100.0
	}
	return (float64(n.Size) / float64(n.Parent.Size)) * 100.0
}
