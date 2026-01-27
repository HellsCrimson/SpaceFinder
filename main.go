package main

import (
	"fmt"
	"os"
	"space_finder/scanner"
	"space_finder/ui"
)

func main() {
	// Parse command-line arguments
	if len(os.Args) < 2 {
		fmt.Println("Usage: space_finder <directory>")
		fmt.Println("\nExample:")
		fmt.Println("  space_finder /home/user")
		fmt.Println("  space_finder .")
		os.Exit(1)
	}

	rootPath := os.Args[1]

	// Validate that the path exists
	info, err := os.Stat(rootPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Cannot access path '%s': %v\n", rootPath, err)
		os.Exit(1)
	}

	if !info.IsDir() {
		fmt.Fprintf(os.Stderr, "Error: '%s' is not a directory\n", rootPath)
		os.Exit(1)
	}

	// Show scanning message
	fmt.Printf("Scanning directory: %s\n", rootPath)
	fmt.Println("This may take a moment for large directories...")

	// Scan the directory with progress updates
	lastProgress := ""
	root, err := scanner.ScanDirectory(rootPath, func(path string) {
		// Only print if path changed (to avoid too much output)
		if path != lastProgress {
			fmt.Printf("\rScanning: %s", truncate(path, 60))
			lastProgress = path
		}
	})

	if err != nil {
		fmt.Fprintf(os.Stderr, "\nError scanning directory: %v\n", err)
		os.Exit(1)
	}

	// Clear the progress line
	fmt.Print("\r" + clearLine(80) + "\r")
	fmt.Println("Scan complete! Starting TUI...")

	// Create and run the TUI application
	app := ui.NewApp(root)
	if err := app.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running application: %v\n", err)
		os.Exit(1)
	}
}

// truncate truncates a string to the specified length
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

// clearLine returns a string of spaces to clear a line
func clearLine(length int) string {
	result := ""
	for i := 0; i < length; i++ {
		result += " "
	}
	return result
}
