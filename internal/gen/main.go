// Command gen reads specs/<category>/*.yaml and writes one Go file per
// material. Each file declares a function that returns material.Create.
// The function accepts option.Option values. option.WithColor replaces the colour.
//
//	go run ./internal/gen
//
// Files land in <category>/<name>.gen.go next to this module, for example
// metals/aluminum-2024.gen.go.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	specsDir := flag.String("specs", "", "directory of category folders containing material yaml (default: <module>/specs)")
	outDir := flag.String("out", "", "directory that receives <category>/<name>.gen.go (default: module root)")
	flag.Parse()

	root, err := moduleRoot(".")
	if err != nil {
		fatal(err)
	}
	if *specsDir == "" {
		*specsDir = filepath.Join(root, "specs")
	}
	if *outDir == "" {
		*outDir = root
	}

	n, err := generate(*specsDir, *outDir)
	if err != nil {
		fatal(err)
	}
	fmt.Printf("generated %d materials into %s\n", n, *outDir)
}

func generate(specsDir, outDir string) (int, error) {
	specs, err := loadSpecs(specsDir)
	if err != nil {
		return 0, err
	}
	seen := map[string]string{}
	for _, spec := range specs {
		fn, err := funcName(spec.base)
		if err != nil {
			return 0, fmt.Errorf("%s/%s: %w", spec.category, spec.base, err)
		}
		key := spec.category + "." + fn
		if prev, ok := seen[key]; ok {
			return 0, fmt.Errorf("%s/%s: function %s already generated from %s", spec.category, spec.base, fn, prev)
		}
		seen[key] = spec.base

		src, err := emit(spec)
		if err != nil {
			return 0, fmt.Errorf("%s/%s: %w", spec.category, spec.base, err)
		}
		dir := filepath.Join(outDir, spec.category)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return 0, err
		}
		path := filepath.Join(dir, spec.base+".gen.go")
		if err := os.WriteFile(path, src, 0o644); err != nil {
			return 0, err
		}
	}
	return len(specs), nil
}

func moduleRoot(start string) (string, error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("go.mod not found above %s", start)
		}
		dir = parent
	}
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "gen: %v\n", err)
	os.Exit(1)
}
