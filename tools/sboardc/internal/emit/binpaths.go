package emit

import (
	"path/filepath"
	"strings"
)

// BoardBinDir is repo-root bin/<board>/.
func BoardBinDir(binRoot, board string) string {
	return filepath.Join(binRoot, board)
}

// BOMVariantSuffix maps build names to bin filename suffixes (tht, 0805, 0402).
func BOMVariantSuffix(buildName string) string {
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

// BOMPath is bin/<board>/<board>-<suffix>.bom.xlsx for a build target.
func BOMPath(binRoot, board, buildName string) string {
	return filepath.Join(BoardBinDir(binRoot, board), board+"-"+BOMVariantSuffix(buildName)+".bom.xlsx")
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
