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

const modulePrefix = "github.com/DoWithLogic/golang-clean-architecture/"

type dependencyRule struct {
	name               string
	dir                string
	forbiddenPrefixes  []string
	onlyStdlibAndAllow []string
}

// TestCleanArchitectureDependencyRule mechanically enforces Uncle Bob's Dependency Rule:
// inner layers (entities, dtos, domain ports, usecase) must NEVER import frameworks,
// ORMs, SQL drivers, HTTP response builders, delivery handlers, or infrastructure adapters.
func TestCleanArchitectureDependencyRule(t *testing.T) {
	outerLayers := []string{
		modulePrefix + "pkg/",
		modulePrefix + "internal/app/users/delivery",
		modulePrefix + "internal/app/users/repository",
		modulePrefix + "internal/app/users/adapters",
	}

	rules := []dependencyRule{
		{
			name:               "entities must be pure domain Go (stdlib only)",
			dir:                "entities",
			onlyStdlibAndAllow: []string{modulePrefix + "internal/app/users/entities"},
		},
		{
			name: "dtos must stay transport-agnostic",
			dir:  "dtos",
			forbiddenPrefixes: append(
				[]string{"net/url", "gorm.io/", "github.com/labstack/echo", "github.com/invopop/validation", modulePrefix + "internal/app/users/usecase"},
				outerLayers...,
			),
		},
		{
			name: "domain ports must not leak database/sql, ORMs, frameworks, or outer layers",
			dir:  ".",
			forbiddenPrefixes: append(
				[]string{"database/sql", "gorm.io/", "github.com/labstack/echo", modulePrefix + "internal/app/users/usecase"},
				outerLayers...,
			),
		},
		{
			name: "usecase must depend inward only",
			dir:  "usecase",
			forbiddenPrefixes: append(
				[]string{"database/sql", "gorm.io/", "github.com/labstack/echo", "github.com/golang-jwt/", "github.com/invopop/validation", "go.opentelemetry.io/"},
				outerLayers...,
			),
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
			verifyDependencyRule(t, rule)
		})
	}
}

func verifyDependencyRule(t *testing.T, rule dependencyRule) {
	t.Helper()

	entries, err := os.ReadDir(rule.dir)
	require.NoError(t, err)

	fset := token.NewFileSet()
	for _, entry := range entries {
		if !isProductionGoFile(entry) {
			continue
		}
		verifyFileImports(t, fset, filepath.Join(rule.dir, entry.Name()), rule)
	}
}

func isProductionGoFile(entry os.DirEntry) bool {
	if entry.IsDir() {
		return false
	}
	name := entry.Name()
	return strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go")
}

func verifyFileImports(t *testing.T, fset *token.FileSet, filePath string, rule dependencyRule) {
	t.Helper()

	fileAST, err := parser.ParseFile(fset, filePath, nil, parser.ImportsOnly)
	require.NoError(t, err)

	for _, imp := range fileAST.Imports {
		importPath := strings.Trim(imp.Path.Value, `"`)
		verifyImport(t, filePath, importPath, rule)
	}
}

func verifyImport(t *testing.T, filePath, importPath string, rule dependencyRule) {
	t.Helper()

	if len(rule.onlyStdlibAndAllow) > 0 && isExternalOrModuleImport(importPath) && !hasAnyPrefix(importPath, rule.onlyStdlibAndAllow) {
		t.Errorf("%s imports forbidden package %q (entities must stay pure Go)", filePath, importPath)
	}

	if hasAnyPrefix(importPath, rule.forbiddenPrefixes) {
		t.Errorf("%s imports forbidden package %q (violates Clean Architecture boundary)", filePath, importPath)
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
