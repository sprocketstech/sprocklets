package hostsync

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const v1 = "#define X_DEVICE_VERSION 0x0001\n/* the state */\n#define X_STATE_REGISTER 5\n"

func setup(t *testing.T) (Config, func(path, data string), func(path string) string) {
	t.Helper()
	root := t.TempDir()
	write := func(path, data string) {
		t.Helper()
		p := filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	readBack := func(path string) string {
		b, _ := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
		return string(b)
	}
	write("sdk/G-X.h", v1)
	write("sdk/switch.h", "enum S { A };\n")
	write("sdk/G-NEW.h", strings.ReplaceAll(v1, "X_", "NEW_"))
	write("host/components/x/G-X.v1.h", strings.ReplaceAll(v1, "\n", "\r\n"))
	write("host/components/x/RegistersV1.cpp", `#include "G-X.v1.h"`)
	write("host/components/sw/switch.h", "enum S { A };\n")
	return Config{SDKDir: filepath.Join(root, "sdk"), HostDir: filepath.Join(root, "host")}, write, readBack
}

func TestUpToDate(t *testing.T) {
	cfg, _, _ := setup(t)
	cfg.Check = true
	res, err := Sync(cfg)
	if err != nil || !res.OK() {
		t.Fatalf("got %+v, %v", res, err)
	}
	if len(res.NotFound) != 1 || res.NotFound[0] != "G-NEW.h" {
		t.Fatalf("NotFound: %v", res.NotFound)
	}
}

func TestNewVersionKeepsTheOldOne(t *testing.T) {
	cfg, write, read := setup(t)
	v2 := strings.ReplaceAll(strings.ReplaceAll(v1, "0x0001", "0x0002"), "REGISTER 5", "REGISTER 9")
	write("sdk/G-X.h", v2)

	check := cfg
	check.Check = true
	if res, err := Sync(check); err != nil || len(res.Written) != 1 || read("host/components/x/G-X.v2.h") != "" {
		t.Fatalf("check: %+v, %v", res, err)
	}
	res, err := Sync(cfg)
	if err != nil || len(res.Written) != 1 {
		t.Fatalf("got %+v, %v", res, err)
	}
	if read("host/components/x/G-X.v2.h") != v2 || !strings.Contains(read("host/components/x/G-X.v1.h"), "REGISTER 5") {
		t.Fatal("want both versions")
	}
	if len(res.Missing) != 1 || filepath.Base(res.Missing[0]) != "G-X.v2.h" {
		t.Fatalf("v2 has no register map yet: %v", res.Missing)
	}
	write("host/components/x/RegistersV2.cpp", `#include "G-X.v2.h"`)
	if res, err := Sync(check); err != nil || !res.OK() {
		t.Fatalf("got %+v, %v", res, err)
	}
}

func TestChangedRegistersNeedANewVersion(t *testing.T) {
	cfg, write, read := setup(t)
	write("sdk/G-X.h", strings.ReplaceAll(v1, "REGISTER 5", "REGISTER 9"))
	if _, err := Sync(cfg); err == nil || !strings.Contains(err.Error(), "device_version") {
		t.Fatalf("got %v", err)
	}
	if !strings.Contains(read("host/components/x/G-X.v1.h"), "REGISTER 5") {
		t.Fatal("file was changed")
	}
	cfg.Force = true
	if _, err := Sync(cfg); err != nil || !strings.Contains(read("host/components/x/G-X.v1.h"), "REGISTER 9") {
		t.Fatalf("force: %v", err)
	}
}

func TestChangedCommentIsFine(t *testing.T) {
	cfg, write, read := setup(t)
	write("sdk/G-X.h", strings.ReplaceAll(v1, "the state", "the state of the LED"))
	if _, err := Sync(cfg); err != nil || !strings.Contains(read("host/components/x/G-X.v1.h"), "of the LED") {
		t.Fatalf("got %v", err)
	}
}
