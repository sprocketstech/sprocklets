package hostsync

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const mapV1 = `{"id": 57005, "version": 1, "registers": [{"name": "led_state", "number": 5, "size": 1, "readonly": false, "description": "on"}]}`

func setupMaps(t *testing.T) (MapsConfig, func(path, data string), func(path string) string) {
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
	write("json/G-X.json", mapV1)
	write("host/src/sprocklet_pi/maps/G-X.v1.json", strings.ReplaceAll(mapV1, "\n", "\r\n"))
	if MapsDirOf(filepath.Join(root, "host")) == "" {
		t.Fatal("MapsDirOf: not found")
	}
	return MapsConfig{JSONDir: filepath.Join(root, "json"), MapsDir: MapsDirOf(filepath.Join(root, "host"))}, write, readBack
}

func TestMapsUpToDate(t *testing.T) {
	cfg, _, _ := setupMaps(t)
	cfg.Check = true
	if res, err := SyncMaps(cfg); err != nil || !res.OK() {
		t.Fatalf("got %+v, %v", res, err)
	}
}

func TestMapsNewVersionKeepsTheOldOne(t *testing.T) {
	cfg, write, read := setupMaps(t)
	v2 := strings.ReplaceAll(strings.ReplaceAll(mapV1, `"version": 1`, `"version": 2`), `"number": 5`, `"number": 9`)
	write("json/G-X.json", v2)
	res, err := SyncMaps(cfg)
	if err != nil || len(res.Written) != 1 {
		t.Fatalf("got %+v, %v", res, err)
	}
	if read("host/src/sprocklet_pi/maps/G-X.v2.json") != v2 || read("host/src/sprocklet_pi/maps/G-X.v1.json") == "" {
		t.Fatal("v2 not written, or v1 removed")
	}
}

func TestMapsChangedRegistersNeedANewVersion(t *testing.T) {
	cfg, write, read := setupMaps(t)
	write("json/G-X.json", strings.ReplaceAll(mapV1, `"number": 5`, `"number": 6`))
	if _, err := SyncMaps(cfg); err == nil || !strings.Contains(err.Error(), "device_version") {
		t.Fatalf("want a device_version error, got %v", err)
	}
	cfg.Force = true
	if _, err := SyncMaps(cfg); err != nil || !strings.Contains(read("host/src/sprocklet_pi/maps/G-X.v1.json"), `"number": 6`) {
		t.Fatalf("force: %v", err)
	}
}

func TestMapsDescriptionChangeNeedsNoNewVersion(t *testing.T) {
	cfg, write, read := setupMaps(t)
	write("json/G-X.json", strings.ReplaceAll(mapV1, `"on"`, `"the LED"`))
	if res, err := SyncMaps(cfg); err != nil || len(res.Written) != 1 || !strings.Contains(read("host/src/sprocklet_pi/maps/G-X.v1.json"), "the LED") {
		t.Fatalf("got %+v, %v", res, err)
	}
}
