package sdk

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	sboardComment = regexp.MustCompile(`//.*`)
	sboardBuild   = regexp.MustCompile(`\bbuild\s+\S+\s*\{([^}]*)\}`)
	unpublished   = regexp.MustCompile(`\bunpublished\b`)
)

// Unpublished returns the cogs of which every build in the .sboard has the flag "unpublished". sboardc checks
// the syntax. A cog that is published in at least one build has a host integration like any other.
func Unpublished(repoRoot string) (map[string]bool, error) {
	files, err := filepath.Glob(filepath.Join(repoRoot, "boards", "cogs", "G-*", "*.sboard"))
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		builds := sboardBuild.FindAllStringSubmatch(sboardComment.ReplaceAllString(string(data), ""), -1)
		hidden := len(builds) > 0
		for _, b := range builds {
			hidden = hidden && unpublished.MatchString(b[1])
		}
		if hidden {
			out[strings.TrimSuffix(filepath.Base(f), ".sboard")] = true
		}
	}
	return out, nil
}
