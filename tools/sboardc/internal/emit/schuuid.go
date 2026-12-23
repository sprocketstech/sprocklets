package emit

import (
	"os"
	"regexp"
)

var schRootUUIDRe = regexp.MustCompile(`(?m)^\s*\(uuid\s+"?([0-9a-fA-F-]+)"?\)`)

func readSchematicRootUUID(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	m := schRootUUIDRe.FindSubmatch(data)
	if len(m) < 2 {
		return "", os.ErrNotExist
	}
	return string(m[1]), nil
}
