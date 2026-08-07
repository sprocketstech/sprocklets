package emit

import "path/filepath"

// BoardSourceDir is the directory containing the .sboard source file.
func BoardSourceDir(boardPath string) string {
	return filepath.Dir(boardPath)
}
