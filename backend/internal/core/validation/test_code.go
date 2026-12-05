package validation

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"unicode"
	"unicode/utf8"
)

const MaxSolutionLength = 100_000

func GoTestCode(source string) error {
	if len(source) > MaxSolutionLength {
		return fmt.Errorf("testCode is too long")
	}
	file, err := parser.ParseFile(token.NewFileSet(), "solution_test.go", source, parser.SkipObjectResolution)
	if err != nil {
		return fmt.Errorf("testCode: %w", err)
	}
	if file.Name.Name != "main" {
		return fmt.Errorf("testCode must use package main")
	}
	for _, declaration := range file.Decls {
		fn, ok := declaration.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Name.Name == "TestMain" {
			continue
		}
		suffix, ok := strings.CutPrefix(fn.Name.Name, "Test")
		first, _ := utf8.DecodeRuneInString(suffix)
		if ok && !unicode.IsLower(first) {
			return nil
		}
	}
	return fmt.Errorf("testCode must define at least one Go test function, such as func TestSolution(t *testing.T)")
}
