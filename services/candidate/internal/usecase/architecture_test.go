package usecase_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestUseCaseDependencies(t *testing.T) {
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		t.Run(path, func(t *testing.T) {
			f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
			if err != nil {
				t.Fatal(err)
			}
			for _, i := range f.Imports {
				dep, err := strconv.Unquote(i.Path.Value)
				if err != nil {
					t.Fatal(err)
				}
				if strings.Contains(strings.Split(dep, "/")[0], ".") && dep != "github.com/google/uuid" && dep != "github.com/krackl1n/careeria/apperr" && !strings.HasPrefix(dep, "github.com/krackl1n/careeria/services/candidate/internal/domain") {
					t.Errorf("use case depends on another application layer: %s", dep)
				}
			}
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
