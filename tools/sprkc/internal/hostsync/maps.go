package hostsync

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// MapsConfig controls SyncMaps.
type MapsConfig struct {
	JSONDir string // <board>.json from sdk.GenerateJSON
	MapsDir string // the integration's map directory (sprocklet_pi: src/sprocklet_pi/maps)
	Check   bool
	Force   bool
}

// MapsDirOf returns the register-map directory of an integration that reads JSON maps at run time, or ""
// if hostDir isn't one.
func MapsDirOf(hostDir string) string {
	dir := filepath.Join(hostDir, "src", "sprocklet_pi", "maps")
	if st, err := os.Stat(dir); err == nil && st.IsDir() {
		return dir
	}
	return ""
}

type jsonMap struct {
	Version   int `json:"version"`
	Registers []struct {
		Name     string `json:"name"`
		Number   int    `json:"number"`
		Size     int    `json:"size"`
		Signed   bool   `json:"signed"`
		Readonly bool   `json:"readonly"`
		Command  bool   `json:"command"`
	} `json:"registers"`
}

// layout is what a cog and a host must agree on: names, numbers, sizes, signs, read-only and command flags.
func (m jsonMap) layout() string {
	var parts []string
	for _, r := range m.Registers {
		parts = append(parts, fmt.Sprintf("%s@%d/%d/%t/%t/%t", r.Name, r.Number, r.Size, r.Signed, r.Readonly, r.Command))
	}
	sort.Strings(parts)
	return strings.Join(parts, " ")
}

// SyncMaps copies each board's map to <board>.v<device_version>.json, keeping the files of older versions.
// Like Sync, it refuses to change the registers of an existing version.
func SyncMaps(cfg MapsConfig) (Result, error) {
	var res Result
	sources, err := filepath.Glob(filepath.Join(cfg.JSONDir, "*.json"))
	if err != nil {
		return res, err
	}
	if len(sources) == 0 {
		return res, fmt.Errorf("no register maps in %s", cfg.JSONDir)
	}
	type write struct {
		path string
		data []byte
	}
	var writes []write
	for _, src := range sources {
		data, err := read(src)
		if err != nil {
			return res, err
		}
		var m jsonMap
		if err := json.Unmarshal([]byte(data), &m); err != nil {
			return res, fmt.Errorf("%s: %w", filepath.Base(src), err)
		}
		board := strings.TrimSuffix(filepath.Base(src), ".json")
		dst := filepath.Join(cfg.MapsDir, fmt.Sprintf("%s.v%d.json", board, m.Version))
		old, err := read(dst)
		switch {
		case err == nil && old == data:
			continue
		case err == nil:
			var o jsonMap
			if json.Unmarshal([]byte(old), &o) == nil && o.layout() != m.layout() && !cfg.Force {
				return res, fmt.Errorf("%s: the registers changed but device_version didn't. "+
					"Raise device_version in %s.sprk, or use -force if this version was never on a cog",
					filepath.Base(dst), board)
			}
		case !os.IsNotExist(err):
			return res, err
		}
		res.Written = append(res.Written, dst)
		writes = append(writes, write{dst, []byte(data)})
	}
	if !cfg.Check {
		for _, w := range writes {
			if err := os.WriteFile(w.path, w.data, 0o644); err != nil {
				return res, err
			}
		}
	}
	return res, nil
}
