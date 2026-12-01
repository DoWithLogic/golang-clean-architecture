package users_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestCleanArchitectureDependencyRule mechanically enforces Uncle Bob's Dependency Rule:
// inner layers (entities, dtos, domain ports, usecase) must NEVER import frameworks,
// ORMs, SQL drivers, HTTP response builders, delivery handlers, or infrastructure adapters.
func TestCleanArchitectureDependencyRule(t *testing.T) {
	modulePrefix := "github.com/DoWithLogic/golang-clean-architecture/"

	rules := []struct {
		name               string
		dir                string
		forbiddenPrefixes  []string
		onlyStdlibAndAllow []string
	}{
		{
			name: "entities must be pure domain Go (stdlib only)",
			dir:  "entities",
			onlyStdlibAndAllow: []string{
				modulePrefix + "internal/app/users/entities",
			},
		},
		{
			name: "dtos must stay transport-agnostic (no echo, gorm, validation, net/url, or outer layers)",
			dir:  "dtos",
			forbiddenPrefixes: []string{
				"net/url",
				"gorm.io/",
				"github.com/labstack/echo",
				"github.com/invopop/validation",
				modulePrefix + "pkg/",
				modulePrefix + "internal/app/users/delivery",
				modulePrefix + "internal/app/users/repository",
				modulePrefix + "internal/app/users/adapters",
				modulePrefix + "internal/app/users/usecase",
			},
		},
		{
			name: "domain ports must not leak database/sql, ORMs, frameworks, or outer layers",
			dir:  ".",
			forbiddenPrefixes: []string{
				"database/sql",
				"gorm.io/",
				"github.com/labstack/echo",
				modulePrefix + "pkg/",
				modulePrefix + "internal/app/users/delivery",
				modulePrefix + "internal/app/users/repository",
				modulePrefix + "internal/app/users/adapters",
				modulePrefix + "internal/app/users/usecase",
			},
		},
		{
			name: "usecase must depend inward only (no gorm, echo, jwt, crypto, sql, http response, or adapters)",
			dir:  "usecase",
			forbiddenPrefixes: []string{
				"database/sql",
				"gorm.io/",
				"github.com/labstack/echo",
				"github.com/golang-jwt/",
				"github.com/invopop/validation",
				"go.opentelemetry.io/",
				modulePrefix + "pkg/",
				modulePrefix + "internal/app/users/delivery",
				modulePrefix + "internal/app/users/repository",
				modulePrefix + "internal/app/users/adapters",
			},
		},
		{
			name: "repository must not import HTTP delivery or HTTP response packages",
			dir:  "repository",
			forbiddenPrefixes: []string{
				"github.com/labstack/echo",
				modulePrefix + "pkg/response",
				modulePrefix + "internal/app/users/delivery",
				modulePrefix + "internal/app/users/usecase",
			},
		},
	}

	for _, rule := range rules {
		t.Run(rule.name, func(t *testing.T) {
			entries, err := os.ReadDir(rule.dir)
			require.NoError(t, err)

			fset := token.NewFileSet()
			for _, entry := range entries {
				if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
					continue
				}

				filePath := filepath.Join(rule.dir, entry.Name())
				fileAST, err := parser.ParseFile(fset, filePath, nil, parser.ImportsOnly)
				require.NoError(t, err)

				for _, imp := range fileAST.Imports {
					importPath := strings.Trim(imp.Path.Value, `"`)

					if len(rule.onlyStdlibAndAllow) > 0 {
						if isExternalOrModuleImport(importPath) && !hasAnyPrefix(importPath, rule.onlyStdlibAndAllow) {
							t.Errorf("%s imports forbidden package %q (entities must stay pure Go)", filePath, importPath)
						}
					}

					for _, forbidden := range rule.forbiddenPrefixes {
						if strings.HasPrefix(importPath, forbidden) {
							t.Errorf("%s imports forbidden package %q (violates Clean Architecture boundary)", filePath, importPath)
						}
					}
				}
			}
		})
	}
}

func isExternalOrModuleImport(importPath string) bool {
	firstSegment := strings.Split(importPath, "/")[0]
	return strings.Contains(firstSegment, ".")
}

func hasAnyPrefix(s string, prefixes []string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}
