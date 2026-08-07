package emit

import (
	"path/filepath"
	"strings"
)

// BoardBinDir is repo-root bin/<board>/.
func BoardBinDir(binRoot, board string) string {
	return filepath.Join(binRoot, board)
}

// BOMVariantDir maps build names to bin subfolders (tht, 0805, 0402).
func BOMVariantDir(buildName string) string {
	switch buildName {
	case "tht":
		return "tht"
	case "smt_0805":
		return "0805"
	case "smt_0402":
		return "0402"
	default:
		if strings.HasPrefix(buildName, "smt_") {
			return strings.TrimPrefix(buildName, "smt_")
		}
		return buildName
	}
}

// BOMDir is bin/<board>/<variant>/ for a build target.
func BOMDir(binRoot, board, buildName string) string {
	return filepath.Join(BoardBinDir(binRoot, board), BOMVariantDir(buildName))
}

// BOMPath is the .xlsx path for a build target.
func BOMPath(binRoot, board, buildName string) string {
	return filepath.Join(BOMDir(binRoot, board, buildName), board+".bom.xlsx")
}

// ResolveBinRoot returns BinRoot or RepoRoot/bin.
func ResolveBinRoot(opts Options) string {
	if opts.BinRoot != "" {
		return opts.BinRoot
	}
	if opts.RepoRoot != "" {
		return filepath.Join(opts.RepoRoot, "bin")
	}
	return ""
}
