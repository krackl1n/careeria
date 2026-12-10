package internal_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestDependencyDirection(t *testing.T) {
	const root = "github.com/krackl1n/careeria/services/hiring/internal/"
	for _, layer := range []string{"domain", "usecase", "repository", "integrations", "transport", "app"} {
		t.Run(layer, func(t *testing.T) {
			err := filepath.WalkDir(layer, func(path string, d fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
					return nil
				}
				f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
				if err != nil {
					return err
				}
				for _, im := range f.Imports {
					dep, err := strconv.Unquote(im.Path.Value)
					if err != nil {
						return err
					}
					if strings.Contains(dep, "/apperr") && layer != "usecase" {
						t.Errorf("%s imports application errors: %s", path, dep)
					}
					if layer == "domain" && strings.HasPrefix(dep, root) && !strings.HasPrefix(dep, root+"domain/") {
						t.Errorf("domain imports an outer layer: %s", dep)
					}
					if layer == "usecase" && strings.HasPrefix(dep, root) && !strings.HasPrefix(dep, root+"domain/") && dep != root+"usecase/apperr" {
						t.Errorf("use case imports an implementation or another use case: %s", dep)
					}
					if layer == "repository" && strings.HasPrefix(dep, root) && !strings.HasPrefix(dep, root+"domain/") && !strings.HasPrefix(dep, root+"repository") {
						t.Errorf("repository imports an outer layer: %s", dep)
					}
					if layer == "transport" && (strings.HasPrefix(dep, root+"usecase/") || strings.HasPrefix(dep, root+"repository/")) {
						t.Errorf("transport imports a concrete application or repository layer: %s", dep)
					}
					if layer == "repository" && dep == "github.com/krackl1n/careeria/txmanager" {
						t.Errorf("repository manages a transaction: %s", path)
					}
					if dep == "github.com/krackl1n/careeria/apperr" {
						t.Errorf("Hiring uses a shared application error package: %s", path)
					}
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
