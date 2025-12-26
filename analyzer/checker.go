package analyzer

import (
	"go/ast"
	"strings"

	"golang.org/x/tools/go/analysis"
)

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.FuncDecl:
				if node.Type == nil || node.Type.Params == nil {
					return true
				}
				if node.Type.Params.NumFields() > 3 {
					pass.Reportf(node.Type.Params.Pos(), "fn %s has more than 3 fields", node.Name.Name)
				}

				if isSnakeCase(node.Name.Name) {
					pass.Reportf(node.Name.Pos(), "fn %s is in snake case", node.Name.Name)
				}
			case *ast.ValueSpec:
				for _, ident := range node.Names {
					checkVarName(pass, ident)
				}
			case *ast.AssignStmt:
				for _, expr := range node.Lhs {
					if ident, ok := expr.(*ast.Ident); ok {
						checkVarName(pass, ident)
					}
				}
			case *ast.RangeStmt:
				if ident, ok := node.Key.(*ast.Ident); ok {
					checkVarName(pass, ident)
				}
				if ident, ok := node.Value.(*ast.Ident); ok {
					checkVarName(pass, ident)
				}
			}
			return true
		})
	}
	return nil, nil
}

func checkVarName(pass *analysis.Pass, ident *ast.Ident) {
	if isSnakeCase(ident.Name) {
		pass.Reportf(ident.Pos(), "var %s is in snake case", ident.Name)
	}
}

func isSnakeCase(s string) bool {
	if s == "_" {
		return false
	}
	return strings.Contains(s, "_")
}
