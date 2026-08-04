package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"sprockets.tech/sprocklets/sboardc/internal/compile"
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
	case "validate":
		validateCmd(os.Args[2:])
	case "compile":
		compileCmd(os.Args[2:])
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", os.Args[1])
		usage()
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, `sboardc — Sprocklet board compiler (sboard/part DSL → atopile)

Usage:
  sboardc version
  sboardc validate <path>...
  sboardc compile <file.sboard> -o <out-dir>

Examples:
  sboardc validate ./components ./lib
  sboardc compile boards/cogs/G-EXAMPLE/G-EXAMPLE.sboard -o obj/G-EXAMPLE
`)
}

func validateCmd(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "validate: missing path")
		os.Exit(1)
	}
	if err := compile.ValidateRoots(args...); err != nil {
		fmt.Fprintf(os.Stderr, "validate: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("ok")
}

func compileCmd(args []string) {
	fs := flag.NewFlagSet("compile", flag.ExitOnError)
	out := fs.String("o", "", "output directory under obj/")
	fs.Parse(args)
	rest := fs.Args()
	if len(rest) != 1 {
		fmt.Fprintln(os.Stderr, "compile: expected exactly one .sboard file")
		os.Exit(1)
	}
	boardPath := rest[0]
	if *out == "" {
		fmt.Fprintln(os.Stderr, "compile: -o required")
		os.Exit(1)
	}
	repoRoot, err := findRepoRoot()
	if err != nil {
		fmt.Fprintf(os.Stderr, "compile: %v\n", err)
		os.Exit(1)
	}
	outAbs, err := filepath.Abs(*out)
	if err != nil {
		fmt.Fprintf(os.Stderr, "compile: %v\n", err)
		os.Exit(1)
	}
	boardAbs, err := filepath.Abs(boardPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "compile: %v\n", err)
		os.Exit(1)
	}
	if err := compile.Board(boardAbs, compile.Config{
		RepoRoot: repoRoot,
		OutDir:   outAbs,
	}); err != nil {
		fmt.Fprintf(os.Stderr, "compile: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("wrote %s\n", outAbs)
}

func findRepoRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "components")); err == nil {
			if _, err2 := os.Stat(filepath.Join(dir, "tools", "sboardc")); err2 == nil {
				return dir, nil
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("could not find sprocklets repo root (need components/ and tools/sboardc/)")
		}
		dir = parent
	}
}
