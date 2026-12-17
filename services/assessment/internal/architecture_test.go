package internal_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestDomainDependencies(t *testing.T) {
	err := filepath.WalkDir("domain", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		t.Run(path, func(t *testing.T) {
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			for _, item := range file.Imports {
				imported, err := strconv.Unquote(item.Path.Value)
				if err != nil {
					t.Fatal(err)
				}
				own := strings.HasPrefix(imported, "github.com/krackl1n/careeria/services/assessment/internal/domain")
				standard := !strings.Contains(strings.Split(imported, "/")[0], ".")
				if !(own || standard || imported == "github.com/google/uuid") {
					t.Errorf("domain depends on outer layer %s", imported)
				}
				if imported == "context" || imported == "database/sql" || imported == "os" || imported == "net/http" {
					t.Errorf("domain depends on I/O %s", imported)
				}
			}
			ast.Inspect(file, func(n ast.Node) bool {
				structure, ok := n.(*ast.StructType)
				if !ok {
					return true
				}
				for _, field := range structure.Fields.List {
					if len(field.Names) == 0 {
						t.Error("domain must declare its own explicit fields")
					}
				}
				return true
			})
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestUsecaseDependencies(t *testing.T) {
	err := filepath.WalkDir("usecase", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		t.Run(path, func(t *testing.T) {
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			for _, item := range file.Imports {
				imported, err := strconv.Unquote(item.Path.Value)
				if err != nil {
					t.Fatal(err)
				}
				own := strings.HasPrefix(imported, "github.com/krackl1n/careeria/services/assessment/internal/domain")
				applicationError := imported == "github.com/krackl1n/careeria/services/assessment/internal/usecase/apperr"
				standard := !strings.Contains(strings.Split(imported, "/")[0], ".")
				if !(own || applicationError || standard || imported == "github.com/google/uuid") {
					t.Errorf("usecase depends on another layer or usecase: %s", imported)
				}
				if imported == "database/sql" || imported == "net/http" {
					t.Errorf("usecase depends on I/O client %s", imported)
				}
			}
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
