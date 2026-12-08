package convention

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	MostEndToEndTests     = 664
	MostBrowserTests      = 369
	browserLaunchCall     = "NewExecAllocator"
	browserPackagePath    = "internal/testing/browser"
	endToEndSetupFunction = "TestMain"
)

var EndToEndTests = filepath.Join("internal", "e2e")

type EndToEndCount struct {
	Total            int
	ReachingABrowser int
}

type endToEndFunction struct {
	name          string
	isTest        bool
	launches      bool
	calledNames   []string
	reachesLaunch bool
}

func CountEndToEndTests(root string) (EndToEndCount, error) {
	var functions []*endToEndFunction

	err := filepath.WalkDir(filepath.Join(root, EndToEndTests), func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(path, "_test.go") {
			return nil
		}
		read, parseErr := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if parseErr != nil {
			return parseErr
		}
		browserImports := namesImporting(read, browserPackagePath)
		for _, declared := range read.Decls {
			function, isFunction := declared.(*ast.FuncDecl)
			if !isFunction || function.Body == nil {
				continue
			}
			functions = append(functions, describeEndToEndFunction(function, browserImports))
		}
		return nil
	})
	if err != nil {
		return EndToEndCount{}, err
	}

	callers := map[string][]*endToEndFunction{}
	var pending []*endToEndFunction
	for _, function := range functions {
		for _, called := range function.calledNames {
			callers[called] = append(callers[called], function)
		}
		if function.launches {
			function.reachesLaunch = true
			pending = append(pending, function)
		}
	}
	for len(pending) > 0 {
		reached := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		for _, caller := range callers[reached.name] {
			if !caller.reachesLaunch {
				caller.reachesLaunch = true
				pending = append(pending, caller)
			}
		}
	}

	var count EndToEndCount
	for _, function := range functions {
		if !function.isTest {
			continue
		}
		count.Total++
		if function.reachesLaunch {
			count.ReachingABrowser++
		}
	}
	return count, nil
}

func describeEndToEndFunction(function *ast.FuncDecl, browserImports map[string]bool) *endToEndFunction {
	described := &endToEndFunction{
		name:   function.Name.Name,
		isTest: function.Recv == nil && strings.HasPrefix(function.Name.Name, "Test") && function.Name.Name != endToEndSetupFunction,
	}
	ast.Inspect(function.Body, func(node ast.Node) bool {
		called, isCall := node.(*ast.CallExpr)
		if !isCall {
			return true
		}
		callee := called.Fun
		if indexed, isIndexed := callee.(*ast.IndexExpr); isIndexed {
			callee = indexed.X
		}
		if indexed, isIndexed := callee.(*ast.IndexListExpr); isIndexed {
			callee = indexed.X
		}
		switch target := callee.(type) {
		case *ast.Ident:
			described.calledNames = append(described.calledNames, target.Name)
		case *ast.SelectorExpr:
			if target.Sel.Name == browserLaunchCall {
				described.launches = true
			}
			if qualifier, isIdent := target.X.(*ast.Ident); isIdent && browserImports[qualifier.Name] {
				described.launches = true
			}
			described.calledNames = append(described.calledNames, target.Sel.Name)
		}
		return true
	})
	return described
}

func namesImporting(file *ast.File, pathSuffix string) map[string]bool {
	names := map[string]bool{}
	for _, imported := range file.Imports {
		path, err := strconv.Unquote(imported.Path.Value)
		if err != nil || !strings.HasSuffix(path, pathSuffix) {
			continue
		}
		if imported.Name != nil {
			names[imported.Name.Name] = true
			continue
		}
		names[filepath.Base(path)] = true
	}
	return names
}
