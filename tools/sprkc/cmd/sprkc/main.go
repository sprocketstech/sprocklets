package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"sprockets.tech/sprocklets/sprkc/internal/build"
	"sprockets.tech/sprocklets/sprkc/internal/codegen"
	"sprockets.tech/sprocklets/sprkc/internal/hostsync"
	"sprockets.tech/sprocklets/sprkc/internal/resolve"
	"sprockets.tech/sprocklets/sprkc/internal/sdk"
)

const version = "0.1.0"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}
	switch os.Args[1] {
	case "version":
		fmt.Println(version)
	case "generate":
		generateCmd(os.Args[2:])
	case "build":
		buildCmd(os.Args[2:])
	case "sdk":
		sdkCmd(os.Args[2:])
	case "sync-host":
		syncHostCmd(os.Args[2:])
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", os.Args[1])
		usage()
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, `sprkc — Sprocklet register-map compiler (.sprk)

Usage:
  sprkc version
  sprkc generate <kind> [flags] <file.sprk>
  sprkc build <firmware-project-dir>
  sprkc sdk [-o <out-dir>]
  sprkc sync-host [-check] [-force] <esphome-sprocklets-dir | sprocklet_pi-dir>

Kinds (generate):
  registers   C++ register map (registers.h)
  init        board init.cpp from sprk defaults
  json        host integration JSON schema
  sdk         host SDK header for one .sprk file

Flags:
  -include path   Add import search path (repeatable)
  -t template     Template file (default: built-in registers.tmpl when added)
  -o output       Output file path (required)

Example:
  sprkc generate registers \
    -include firmware/lib/definitions \
    -o boards/cogs/G-LED-5V/firmware/lib/registers.h \
    boards/cogs/G-LED-5V/firmware/G-LED-5V.sprk
`)
}

func generateCmd(args []string) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "generate: missing kind")
		os.Exit(1)
	}
	kind := args[0]
	fs := flag.NewFlagSet("generate", flag.ExitOnError)
	var includes multiFlag
	tmpl := fs.String("t", "", "template file")
	out := fs.String("o", "", "output file")
	fs.Var(&includes, "include", "import search path")
	fs.Parse(args[1:])
	rest := fs.Args()
	if len(rest) != 1 {
		fmt.Fprintln(os.Stderr, "generate: expected exactly one .sprk file")
		os.Exit(1)
	}
	if *out == "" {
		fmt.Fprintln(os.Stderr, "generate: -o required")
		os.Exit(1)
	}

	sprkPath, err := filepath.Abs(rest[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "generate: %v\n", err)
		os.Exit(1)
	}
	tmplPath := *tmpl
	if tmplPath == "" {
		tmplPath, err = defaultTemplate(kind)
		if err != nil {
			fmt.Fprintf(os.Stderr, "generate: %v\n", err)
			os.Exit(1)
		}
	}
	tmplPath, err = filepath.Abs(tmplPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "generate: %v\n", err)
		os.Exit(1)
	}
	outPath, err := filepath.Abs(*out)
	if err != nil {
		fmt.Fprintf(os.Stderr, "generate: %v\n", err)
		os.Exit(1)
	}

	prog, err := resolve.Program(sprkPath, resolve.Config{IncludePaths: includes})
	if err != nil {
		fmt.Fprintf(os.Stderr, "generate: %v\n", err)
		os.Exit(1)
	}
	if err := codegen.WriteFile(prog, tmplPath, outPath); err != nil {
		fmt.Fprintf(os.Stderr, "generate: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("wrote %s\n", outPath)
}

func buildCmd(args []string) {
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "build: expected firmware project directory")
		os.Exit(1)
	}
	projectDir, err := filepath.Abs(args[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "build: %v\n", err)
		os.Exit(1)
	}
	if err := build.Firmware(build.Config{ProjectDir: projectDir}); err != nil {
		fmt.Fprintf(os.Stderr, "build: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("codegen ok: %s\n", projectDir)
}

func sdkCmd(args []string) {
	fs := flag.NewFlagSet("sdk", flag.ExitOnError)
	out := fs.String("o", "", "output directory (default: firmware/sdk/sprocklets)")
	fs.Parse(args)

	repoRoot, err := findRepoRoot()
	if err != nil {
		fmt.Fprintf(os.Stderr, "sdk: %v\n", err)
		os.Exit(1)
	}
	if err := sdk.Generate(sdk.Config{RepoRoot: repoRoot, OutDir: *out}); err != nil {
		fmt.Fprintf(os.Stderr, "sdk: %v\n", err)
		os.Exit(1)
	}
	dir := *out
	if dir == "" {
		dir = filepath.Join(repoRoot, "firmware", "sdk", "sprocklets")
	}
	fmt.Printf("wrote SDK headers to %s\n", dir)
}

// syncHostCmd regenerates the SDK headers and copies them into a host integration.
func syncHostCmd(args []string) {
	fs := flag.NewFlagSet("sync-host", flag.ExitOnError)
	check := fs.Bool("check", false, "write nothing; exit 1 if the integration is out of date")
	force := fs.Bool("force", false, "replace a header whose registers changed without a new device_version")
	fs.Parse(args)
	fail := func(err error) {
		fmt.Fprintf(os.Stderr, "sync-host: %v\n", err)
		os.Exit(1)
	}
	if fs.NArg() != 1 {
		fail(fmt.Errorf("expected the integration's directory"))
	}
	hostDir, err := filepath.Abs(fs.Arg(0))
	if err != nil {
		fail(err)
	}
	repoRoot, err := findRepoRoot()
	if err != nil {
		fail(err)
	}
	skip, err := sdk.Unpublished(repoRoot)
	if err != nil {
		fail(err)
	}
	mapsDir := hostsync.MapsDirOf(hostDir)
	for board := range skip {
		left, _ := filepath.Glob(filepath.Join(hostDir, "components", "*", board+".v*.h"))
		if mapsDir != "" {
			left, _ = filepath.Glob(filepath.Join(mapsDir, board+".v*.json"))
		}
		if len(left) > 0 {
			fail(fmt.Errorf("%s is unpublished in its .sboard, but the integration has %s: remove it there, or publish the board",
				board, strings.Join(left, ", ")))
		}
	}
	if mapsDir != "" {
		syncMaps(repoRoot, mapsDir, skip, *check, *force, fail)
		return
	}
	// From the .sprk files, not from the committed headers, which may be old.
	sdkDir, err := os.MkdirTemp("", "sprklsdk")
	if err != nil {
		fail(err)
	}
	defer os.RemoveAll(sdkDir)
	if err := sdk.Generate(sdk.Config{RepoRoot: repoRoot, OutDir: sdkDir, Skip: skip}); err != nil {
		fail(err)
	}
	// Written by hand, so Generate doesn't make it.
	common, err := os.ReadFile(filepath.Join(repoRoot, "firmware", "sdk", "sprocklets", "sprocklets.h"))
	if err != nil {
		fail(err)
	}
	if err := os.WriteFile(filepath.Join(sdkDir, "sprocklets.h"), common, 0o644); err != nil {
		fail(err)
	}

	res, err := hostsync.Sync(hostsync.Config{SDKDir: sdkDir, HostDir: hostDir, Check: *check, Force: *force})
	if err != nil {
		fail(err)
	}
	for _, f := range res.Written {
		if *check {
			fmt.Printf("out of date: %s\n", f)
		} else {
			fmt.Printf("wrote %s\n", f)
		}
	}
	for _, f := range res.Missing {
		fmt.Printf("no register map: add a Registers .cpp that includes %s, and list it in REGISTER_MAPS\n", f)
	}
	for _, f := range res.NotFound {
		fmt.Printf("no component for %s\n", f)
	}
	if !res.OK() && *check {
		os.RemoveAll(sdkDir)
		os.Exit(1)
	}
}

// syncMaps brings the JSON register maps of an integration such as sprocklet_pi up to date.
func syncMaps(repoRoot, mapsDir string, skip map[string]bool, check, force bool, fail func(error)) {
	jsonDir, err := os.MkdirTemp("", "sprkljson")
	if err != nil {
		fail(err)
	}
	defer os.RemoveAll(jsonDir)
	if err := sdk.GenerateJSON(sdk.Config{RepoRoot: repoRoot, OutDir: jsonDir, Skip: skip}); err != nil {
		fail(err)
	}
	res, err := hostsync.SyncMaps(hostsync.MapsConfig{JSONDir: jsonDir, MapsDir: mapsDir, Check: check, Force: force})
	if err != nil {
		fail(err)
	}
	for _, f := range res.Written {
		if check {
			fmt.Printf("out of date: %s\n", f)
		} else {
			fmt.Printf("wrote %s\n", f)
		}
	}
	if !res.OK() && check {
		os.RemoveAll(jsonDir)
		os.Exit(1)
	}
}

func defaultTemplate(kind string) (string, error) {
	root, err := findRepoRoot()
	if err != nil {
		return "", err
	}
	switch kind {
	case "registers":
		return filepath.Join(root, "firmware", "lib", "templates", "registers.tmpl"), nil
	case "init":
		return filepath.Join(root, "firmware", "lib", "templates", "board_init.tmpl"), nil
	case "json":
		return filepath.Join(root, "firmware", "lib", "templates", "json.tmpl"), nil
	case "sdk":
		return filepath.Join(root, "firmware", "lib", "templates", "sdk.tmpl"), nil
	default:
		return "", fmt.Errorf("unknown generate kind %q", kind)
	}
}

func findRepoRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "tools", "sprkc")); err == nil {
			if _, err2 := os.Stat(filepath.Join(dir, "components")); err2 == nil {
				return dir, nil
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("could not find sprocklets repo root")
		}
		dir = parent
	}
}

type multiFlag []string

func (m *multiFlag) String() string { return fmt.Sprint([]string(*m)) }
func (m *multiFlag) Set(v string) error {
	*m = append(*m, v)
	return nil
}
