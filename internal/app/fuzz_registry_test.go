package app

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"testing"

	"github.com/Gaurav-Gosain/tuios/internal/fuzz"
)

var oracleFiles = []string{"fuzz_oracle_test.go", "fuzz_oracle_scope_test.go"}

func emittedRules(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{}
	fset := token.NewFileSet()
	for _, name := range oracleFiles {
		f, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			id, ok := call.Fun.(*ast.Ident)
			if !ok || id.Name != "vio" || len(call.Args) == 0 {
				return true
			}
			lit, ok := call.Args[0].(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				t.Errorf("%s: vio called with a non-literal rule name; the registry cannot be checked against it",
					fset.Position(call.Pos()))
				return true
			}
			rule, err := strconv.Unquote(lit.Value)
			if err != nil {
				t.Fatalf("%s: %v", fset.Position(lit.Pos()), err)
			}
			out[rule] = fset.Position(lit.Pos()).String()
			return true
		})
	}
	if len(out) == 0 {
		t.Fatal("found no vio calls, so this test is checking nothing")
	}
	return out
}

func ruleNames(rs []fuzz.RuleInfo) []string {
	out := make([]string, len(rs))
	for i, r := range rs {
		out[i] = r.Name
	}
	return out
}
