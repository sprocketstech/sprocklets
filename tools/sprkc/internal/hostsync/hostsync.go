// Package hostsync copies the generated SDK headers into a host integration (esphome-sprocklets).
//
// The integration keeps one header per cog device_version (G-LED-WS.v3.h), because it has to drive cogs
// with older firmware too. A header may be replaced only while its registers stay the same; a change in
// the registers needs a new device_version, which adds a file.
package hostsync

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Config controls Sync.
type Config struct {
	SDKDir  string
	HostDir string // root of the integration; headers live in components/*/
	Check   bool   // only report; write nothing
	Force   bool   // replace a header even though its registers differ
}

// Result lists what was done, or with Check what is wrong.
type Result struct {
	Written  []string // changed files (with Check: files that are out of date)
	Missing  []string // version headers that no register map uses
	NotFound []string // SDK headers the integration has no component for
}

// OK reports whether the integration is up to date and drives every version it has a header for.
func (r Result) OK() bool { return len(r.Written) == 0 && len(r.Missing) == 0 }

var versionRe = regexp.MustCompile(`(?m)^#define \w+_DEVICE_VERSION (0[xX][0-9a-fA-F]+|\d+)`)

// Sync brings the integration's headers up to date with the SDK directory.
func Sync(cfg Config) (Result, error) {
	var res Result
	headers, err := filepath.Glob(filepath.Join(cfg.SDKDir, "*.h"))
	if err != nil {
		return res, err
	}
	if len(headers) == 0 {
		return res, fmt.Errorf("no headers in %s", cfg.SDKDir)
	}
	if dirs, _ := filepath.Glob(filepath.Join(cfg.HostDir, "components", "*")); len(dirs) == 0 {
		return res, fmt.Errorf("no components in %s", cfg.HostDir)
	}

	type write struct {
		path string
		data []byte
	}
	var writes []write
	for _, src := range headers {
		data, err := read(src)
		if err != nil {
			return res, err
		}
		name := filepath.Base(src)
		pattern, target := name, name
		if m := versionRe.FindStringSubmatch(data); m != nil {
			v, err := strconv.ParseUint(m[1], 0, 16)
			if err != nil {
				return res, fmt.Errorf("%s: %w", name, err)
			}
			board := strings.TrimSuffix(name, ".h")
			pattern, target = board+".v*.h", fmt.Sprintf("%s.v%d.h", board, v)
		}
		existing, err := filepath.Glob(filepath.Join(cfg.HostDir, "components", "*", pattern))
		if err != nil {
			return res, err
		}
		if len(existing) == 0 {
			res.NotFound = append(res.NotFound, name)
			continue
		}
		dst := filepath.Join(filepath.Dir(existing[0]), target)
		old, err := read(dst)
		switch {
		case err == nil && old == data:
			continue
		case err == nil && pattern != target && registers(old) != registers(data) && !cfg.Force:
			return res, fmt.Errorf("%s: the registers changed but device_version didn't. "+
				"Raise device_version in %s, or use -force if this version was never on a cog",
				target, strings.TrimSuffix(name, ".h")+".sprk")
		case err != nil && !os.IsNotExist(err):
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
	res.Missing, err = unusedVersions(cfg.HostDir)
	return res, err
}

// unusedVersions finds version headers that no .cpp file next to them includes: those cogs would be
// reported as unsupported.
func unusedVersions(hostDir string) ([]string, error) {
	headers, err := filepath.Glob(filepath.Join(hostDir, "components", "*", "*.v*.h"))
	if err != nil {
		return nil, err
	}
	var out []string
	for _, h := range headers {
		sources, err := filepath.Glob(filepath.Join(filepath.Dir(h), "*.cpp"))
		if err != nil {
			return nil, err
		}
		used := false
		for _, s := range sources {
			text, err := read(s)
			if err != nil {
				return nil, err
			}
			used = used || strings.Contains(text, `#include "`+filepath.Base(h)+`"`)
		}
		if !used {
			out = append(out, h)
		}
	}
	return out, nil
}

var commentRe = regexp.MustCompile(`(?s)/\*.*?\*/`)

// registers is the header without comments and layout: what a cog and a host must agree on.
func registers(header string) string {
	return strings.Join(strings.Fields(commentRe.ReplaceAllString(header, "")), " ")
}

func read(path string) (string, error) {
	b, err := os.ReadFile(path)
	return strings.ReplaceAll(string(b), "\r\n", "\n"), err
}
