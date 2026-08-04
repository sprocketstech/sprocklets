package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"sprockets.tech/sprocklets/sprkc/internal/codegen"
	"sprockets.tech/sprocklets/sprkc/internal/resolve"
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

Kinds:
  registers   C++ register map (registers.h)

Flags:
  -include path   Add import search path (repeatable)
  -t template     Template file (default: built-in registers.tmpl when added)
  -o output       Output file path (required)

Example:
  sprkc generate registers \
    -include firmware/lib/definitions \
    -o firmware/G-LED-5V/lib/registers.h \
    firmware/G-LED-5V/G-LED-5V.sprk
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

func defaultTemplate(kind string) (string, error) {
	root, err := findRepoRoot()
	if err != nil {
		return "", err
	}
	switch kind {
	case "registers":
		return filepath.Join(root, "firmware", "lib", "templates", "registers.tmpl"), nil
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
