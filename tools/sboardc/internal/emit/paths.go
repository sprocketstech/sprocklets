package emit

import (
	"fmt"
	"os"
	"path/filepath"
)

// BoardSourceDir is the directory containing the .sboard source file.
func BoardSourceDir(boardPath string) string {
	return filepath.Dir(boardPath)
}

// FindBoardDirByName locates boards/<category>/<name>/ under repoRoot.
func FindBoardDirByName(repoRoot, boardName string) (string, error) {
	for _, sub := range []string{"cogs", "controllers", "power", "structure"} {
		dir := filepath.Join(repoRoot, "boards", sub, boardName)
		if st, err := os.Stat(filepath.Join(dir, boardName+".sboard")); err == nil && !st.IsDir() {
			return dir, nil
		}
	}
	return "", fmt.Errorf("board %q not found under boards/", boardName)
}
