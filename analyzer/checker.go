package analyzer

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
)

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			node, ok := n.(*ast.FuncDecl)
			if !ok || node.Type == nil || node.Type.Params == nil {
				return true
			}
			if node.Type.Params.NumFields() > 3 {
				pass.Reportf(node.Type.Params.Pos(), "fn %s has more than 3 fields", node.Name.Name)
			}
			return true
		})
	}
	return nil, nil
}
