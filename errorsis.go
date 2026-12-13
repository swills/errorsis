// Package errorsis is the library used to implement the errorsis command-line tool.
package errorsis

import (
	"go/ast"
	"go/token"
	"go/types"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"
)

// NoErrorIsStruct is the analyzer shared by the standalone and plugin entry points.
//
//nolint:gochecknoglobals,exhaustruct_v5 // Analyzer identity is shared; unused optional analysis hooks stay unset.
var NoErrorIsStruct = &analysis.Analyzer{
	Name: "noerrorsisstruct",
	Doc:  "Avoid using errors.Is() with struct or struct pointer",
	Run:  noErrorIsStruct,
}

//nolint:ireturn // analysis.Analyzer.Run requires an any result.
func noErrorIsStruct(pass *analysis.Pass) (any, error) {
	var errorsIsType types.Type

	for _, pkg := range pass.Pkg.Imports() {
		if pkg.Path() == "errors" {
			errorsIsType = pkg.Scope().Lookup("Is").Type()

			break
		}
	}

	if errorsIsType == nil {
		return nil, nil //nolint:nilnil // This analyzer reports diagnostics, not a result.
	}

	for _, file := range pass.Files {
		ast.Inspect(file, func(node ast.Node) bool {
			call, valid := node.(*ast.CallExpr)
			if !valid || len(call.Args) != 2 || pass.TypesInfo.TypeOf(call.Fun) != errorsIsType {
				return true
			}

			arg := call.Args[1]
			if isAddressOfLiteral(arg) && pointerOnlyError(pass.TypesInfo.TypeOf(arg)) {
				pass.Reportf(arg.Pos(), "incorrect usage of errors.Is: &T{} used where only *T implements error")
			}

			return true
		})
	}

	return nil, nil //nolint:nilnil // This analyzer reports diagnostics, not a result.
}

func isAddressOfLiteral(expr ast.Expr) bool {
	address, ok := expr.(*ast.UnaryExpr)
	if !ok || address.Op != token.AND {
		return false
	}

	_, literal := address.X.(*ast.CompositeLit)

	return literal
}

func pointerOnlyError(typ types.Type) bool {
	ptr, isPointer := typ.(*types.Pointer)
	if !isPointer {
		return false
	}

	named, isNamed := ptr.Elem().(*types.Named)
	if !isNamed {
		return false
	}

	errType, ok := types.Universe.Lookup("error").Type().Underlying().(*types.Interface)

	return ok && types.Implements(ptr, errType) && !types.Implements(named, errType)
}

type errorIsCheck struct {
}

//nolint:gochecknoinits // golangci-lint discovers module plugins through registration at import time.
func init() {
	register.Plugin("errorsis", New)
}

// New constructs the golangci-lint module plugin.
func New(_ any) (register.LinterPlugin, error) { //nolint:ireturn // required by golangci-lint
	return &errorIsCheck{}, nil
}

// BuildAnalyzers supplies the same analyzer used by the standalone command.
func (*errorIsCheck) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return []*analysis.Analyzer{NoErrorIsStruct}, nil
}

// GetLoadMode requests type information to identify errors.Is and its argument types.
func (*errorIsCheck) GetLoadMode() string {
	return register.LoadModeTypesInfo
}
