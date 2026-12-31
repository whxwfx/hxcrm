package ecode

import (
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestKindHTTPStatus(t *testing.T) {
	cases := []struct {
		kind   Kind
		status int
		reason string
	}{
		{InvalidArgument, http.StatusBadRequest, "invalid_request"},
		{Unauthenticated, http.StatusUnauthorized, "unauthorized"},
		{Forbidden, http.StatusForbidden, "permission_denied"},
		{NotFound, http.StatusNotFound, "resource_not_found"},
		{Conflict, http.StatusConflict, "resource_conflict"},
		{Precondition, http.StatusPreconditionFailed, "precondition_failed"},
		{RateLimited, http.StatusTooManyRequests, "rate_limited"},
		{Internal, http.StatusInternalServerError, "internal_error"},
	}
	seen := map[Kind]bool{}
	for _, tc := range cases {
		seen[tc.kind] = true
		if statusOfKind(tc.kind) != tc.status {
			t.Errorf("%s status %d, want %d", tc.kind, statusOfKind(tc.kind), tc.status)
		}
		err := New(tc.kind, tc.reason)
		if err.Code != byReason[reasonKey{tc.kind, tc.reason}] {
			t.Errorf("%s/%s code %d", tc.kind, tc.reason, err.Code)
		}
		for _, lang := range []string{"zh", "en"} {
			status, text := ClientText(err, lang)
			if status != tc.status || text == "" || text == tc.reason {
				t.Errorf("%s %s: %d %q", tc.kind, lang, status, text)
			}
		}
	}
	if len(seen) != 8 {
		t.Fatalf("kind table %d", len(seen))
	}
}

func TestRegistryHTTPMatchesKind(t *testing.T) {
	if len(registry) == 0 {
		t.Fatal("empty registry")
	}
	kinds := map[Kind]bool{}
	for code, item := range registry {
		kinds[item.Kind] = true
		want := statusOfKind(item.Kind)
		if code == ErrCodePayloadTooLarge {
			want = http.StatusRequestEntityTooLarge
		}
		if code == ErrCodeIAMUnavailable {
			want = http.StatusServiceUnavailable
		}
		if item.HTTP != want || StatusOf(code) != want {
			t.Errorf("code %d kind %s http %d, want %d", code, item.Kind, item.HTTP, want)
		}
		if item.Reason == "" || item.Msg["zh"] == "" || item.Msg["en"] == "" {
			t.Errorf("code %d missing reason or text", code)
		}
		if byReason[reasonKey{item.Kind, item.Reason}] != code {
			t.Errorf("reason %s/%s maps to %d, registry code %d", item.Kind, item.Reason, byReason[reasonKey{item.Kind, item.Reason}], code)
		}
		status, text := ClientText(E("op", code, "secret", nil), "zh")
		if status != want || text == "" || strings.Contains(text, "secret") {
			t.Errorf("client text %d %q for %d", status, text, code)
		}
	}
	for _, kind := range []Kind{InvalidArgument, Unauthenticated, Forbidden, NotFound, Conflict, Precondition, RateLimited, Internal} {
		if !kinds[kind] {
			t.Errorf("no code for %s", kind)
		}
	}
	for _, code := range []Code{ErrCodeMissingFile, ErrCodeFailedToUpload} {
		if StatusOf(code) != http.StatusBadRequest {
			t.Errorf("upload code %d status %d", code, StatusOf(code))
		}
	}
}

func TestSourceReasonsRegistered(t *testing.T) {
	root := moduleRoot(t)
	names := map[string]Kind{
		"InvalidArgument": InvalidArgument, "Conflict": Conflict, "NotFound": NotFound,
		"Forbidden": Forbidden, "RateLimited": RateLimited, "Unauthenticated": Unauthenticated,
		"Precondition": Precondition, "Internal": Internal,
	}
	var missing []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			if d != nil && (d.Name() == "vendor" || d.Name() == "frontend" || d.Name() == "node_modules" || d.Name() == ".git") {
				return filepath.SkipDir
			}
			return err
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		pkgs := ecodeImportNames(file)
		if len(pkgs) == 0 {
			return nil
		}
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) < 2 {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || (sel.Sel.Name != "New" && sel.Sel.Name != "WrapReason") {
				return true
			}
			pkg, ok := sel.X.(*ast.Ident)
			if !ok || !pkgs[pkg.Name] {
				return true
			}
			kindSel, ok := call.Args[0].(*ast.SelectorExpr)
			lit, isLit := call.Args[1].(*ast.BasicLit)
			if !ok || !isLit || lit.Kind != token.STRING {
				return true
			}
			reason, err := strconv.Unquote(lit.Value)
			if err != nil {
				missing = append(missing, fset.Position(lit.Pos()).String())
				return true
			}
			kind, known := names[kindSel.Sel.Name]
			if !known {
				missing = append(missing, fset.Position(lit.Pos()).String()+" "+kindSel.Sel.Name)
				return true
			}
			if _, ok := byReason[reasonKey{kind, reason}]; !ok {
				missing = append(missing, fset.Position(lit.Pos()).String()+" "+string(kind)+" "+reason)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(missing) > 0 {
		t.Fatalf("unregistered reasons:\n%s", strings.Join(missing, "\n"))
	}
}

func ecodeImportNames(file *ast.File) map[string]bool {
	names := map[string]bool{}
	for _, imp := range file.Imports {
		path, err := strconv.Unquote(imp.Path.Value)
		if err != nil || path != "github.com/whxwfx/hxgoai-scaffold/internal/domain/ecode" {
			continue
		}
		switch {
		case imp.Name == nil:
			names["ecode"] = true
		case imp.Name.Name != "_" && imp.Name.Name != ".":
			names[imp.Name.Name] = true
		}
	}
	return names
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}
