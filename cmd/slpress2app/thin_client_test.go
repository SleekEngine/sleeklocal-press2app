package main

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

func TestThinClientHasZeroSQLiteOrStateImports(t *testing.T) {
	dirs := []string{
		".",
		filepath.Join("..", "slpress2app-desktop"),
		filepath.Join("..", "..", "internal", "mcp"),
	}
	fset := token.NewFileSet()
	for _, dir := range dirs {
		matches, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil {
			continue
		}
		for _, file := range matches {
			if strings.HasSuffix(file, "_test.go") {
				continue
			}
			parsed, err := parser.ParseFile(fset, file, nil, parser.ImportsOnly)
			if err != nil {
				t.Fatalf("parse %s: %v", file, err)
			}
			for _, imp := range parsed.Imports {
				path := strings.Trim(imp.Path.Value, `"`)
				if strings.Contains(path, "modernc.org/sqlite") || strings.Contains(path, "/internal/state") {
					t.Fatalf("thin client file %s illegally imports %s", file, path)
				}
			}
		}
	}
}
