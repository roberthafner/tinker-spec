package analyzer

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/example/go-coverage-analyzer/pkg/models"
)

// Options contains configuration for the analysis
type Options struct {
	ProjectPath   string
	ExcludeDirs   []string
	IncludeTests  bool
	PackageFilter string
	Verbose       bool
}

// Analyze performs coverage analysis on the specified Go project
func Analyze(opts *Options) (*models.CoverageResult, error) {
	startTime := time.Now()
	
	// Validate project path
	if _, err := os.Stat(opts.ProjectPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("project path does not exist: %s", opts.ProjectPath)
	}
	
	// Initialize result structure
	result := &models.CoverageResult{
		ProjectPath:     opts.ProjectPath,
		Timestamp:      startTime,
		PackageCoverage: make(map[string]*models.Package),
		Metadata: &models.Metadata{
			Version:      "0.1.0",
			ExcludedDirs: opts.ExcludeDirs,
		},
	}
	
	// Discover Go packages
	packages, err := discoverPackages(opts.ProjectPath, opts.ExcludeDirs, opts.PackageFilter)
	if err != nil {
		return nil, fmt.Errorf("failed to discover packages: %w", err)
	}
	
	if opts.Verbose {
		fmt.Printf("Found %d packages to analyze\n", len(packages))
	}
	
	// Analyze each package
	totalCoveredLines := 0
	totalLines := 0
	
	for _, pkgPath := range packages {
		if opts.Verbose {
			fmt.Printf("Analyzing package: %s\n", pkgPath)
		}
		
		pkg, err := analyzePackage(pkgPath, opts)
		if err != nil {
			if opts.Verbose {
				fmt.Printf("Warning: Failed to analyze package %s: %v\n", pkgPath, err)
			}
			continue
		}
		
		result.PackageCoverage[pkg.Name] = pkg
		totalCoveredLines += pkg.CoveredLines
		totalLines += pkg.TotalLines
	}
	
	// Calculate overall coverage
	if totalLines > 0 {
		result.OverallCoverage = float64(totalCoveredLines) / float64(totalLines) * 100
	}
	
	// Generate summary
	result.Summary = generateSummary(result)
	result.Metadata.AnalysisTime = time.Since(startTime)
	
	// Get uncovered functions
	result.UncoveredFunctions = result.GetUncoveredFunctions()
	
	return result, nil
}

// discoverPackages finds all Go packages in the project
func discoverPackages(projectPath string, excludeDirs []string, packageFilter string) ([]string, error) {
	var packages []string
	excludeMap := make(map[string]bool)
	
	for _, dir := range excludeDirs {
		excludeMap[dir] = true
	}
	
	err := filepath.Walk(projectPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		
		if !info.IsDir() {
			return nil
		}
		
		// Skip excluded directories
		dirName := filepath.Base(path)
		if excludeMap[dirName] || strings.HasPrefix(dirName, ".") {
			return filepath.SkipDir
		}
		
		// Check if directory contains Go files
		hasGoFiles, err := hasGoFiles(path)
		if err != nil {
			return err
		}
		
		if hasGoFiles {
			// Apply package filter if specified
			if packageFilter == "" || strings.Contains(path, packageFilter) {
				packages = append(packages, path)
			}
		}
		
		return nil
	})
	
	return packages, err
}

// hasGoFiles checks if a directory contains Go source files
func hasGoFiles(dir string) (bool, error) {
	files, err := os.ReadDir(dir)
	if err != nil {
		return false, err
	}
	
	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".go") {
			// Skip test files for now (will be handled separately)
			if !strings.HasSuffix(file.Name(), "_test.go") {
				return true, nil
			}
		}
	}
	
	return false, nil
}

// analyzePackage analyzes a single Go package
func analyzePackage(pkgPath string, opts *Options) (*models.Package, error) {
	pkg := &models.Package{
		Path:  pkgPath,
		Files: make(map[string]*models.File),
	}
	
	// Get package name
	pkgName, err := getPackageName(pkgPath)
	if err != nil {
		return nil, err
	}
	pkg.Name = pkgName
	
	// Find Go source files
	files, err := findGoFiles(pkgPath, opts.IncludeTests)
	if err != nil {
		return nil, err
	}
	
	// Analyze each file (simplified - no actual coverage data yet)
	for _, filePath := range files {
		file, err := analyzeFile(filePath)
		if err != nil {
			if opts.Verbose {
				fmt.Printf("Warning: Failed to analyze file %s: %v\n", filePath, err)
			}
			continue
		}
		
		pkg.Files[filepath.Base(filePath)] = file
		pkg.TotalLines += file.TotalLines
		pkg.CoveredLines += file.CoveredLines
		pkg.UncoveredLines += file.UncoveredLines
	}
	
	// Calculate package coverage
	if pkg.TotalLines > 0 {
		pkg.Coverage = float64(pkg.CoveredLines) / float64(pkg.TotalLines) * 100
	}
	
	return pkg, nil
}

// getPackageName extracts the package name from a directory
func getPackageName(pkgPath string) (string, error) {
	files, err := os.ReadDir(pkgPath)
	if err != nil {
		return "", err
	}
	
	for _, file := range files {
		if strings.HasSuffix(file.Name(), ".go") && !strings.HasSuffix(file.Name(), "_test.go") {
			filePath := filepath.Join(pkgPath, file.Name())
			fset := token.NewFileSet()
			node, err := parser.ParseFile(fset, filePath, nil, parser.PackageClauseOnly)
			if err != nil {
				continue
			}
			return node.Name.Name, nil
		}
	}
	
	return filepath.Base(pkgPath), nil
}

// findGoFiles finds all Go source files in a directory
func findGoFiles(dir string, includeTests bool) ([]string, error) {
	var files []string
	
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		
		name := entry.Name()
		if strings.HasSuffix(name, ".go") {
			if !includeTests && strings.HasSuffix(name, "_test.go") {
				continue
			}
			files = append(files, filepath.Join(dir, name))
		}
	}
	
	return files, nil
}

// analyzeFile analyzes a single Go source file (simplified version)
func analyzeFile(filePath string) (*models.File, error) {
	file := &models.File{
		Name: filepath.Base(filePath),
		Path: filePath,
	}
	
	// Parse the Go file
	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, filePath, nil, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	
	// Extract functions
	visitor := &functionVisitor{
		fset: fset,
		file: file,
	}
	
	ast.Walk(visitor, node)
	
	// Calculate file coverage (simplified - all functions are uncovered for now)
	if file.TotalLines > 0 {
		file.Coverage = 0.0 // No coverage data yet
	}
	
	return file, nil
}

// functionVisitor implements ast.Visitor to extract function information
type functionVisitor struct {
	fset *token.FileSet
	file *models.File
}

func (v *functionVisitor) Visit(node ast.Node) ast.Visitor {
	switch n := node.(type) {
	case *ast.FuncDecl:
		function := v.analyzeFuncDecl(n)
		v.file.Functions = append(v.file.Functions, function)
	}
	
	return v
}

func (v *functionVisitor) analyzeFuncDecl(fn *ast.FuncDecl) *models.Function {
	pos := v.fset.Position(fn.Pos())
	end := v.fset.Position(fn.End())
	
	function := &models.Function{
		Name:        fn.Name.Name,
		File:        v.file.Path,
		StartLine:   pos.Line,
		EndLine:     end.Line,
		IsTestable:  isTestableFunction(fn),
		IsMethod:    fn.Recv != nil,
		Parameters:  extractParameters(fn),
		ReturnTypes: extractReturnTypes(fn),
		Complexity:  calculateComplexity(fn),
		IsCovered:   false, // Default to uncovered
		Coverage:    0.0,
	}
	
	// Set receiver type for methods
	if fn.Recv != nil && len(fn.Recv.List) > 0 {
		function.ReceiverType = extractTypeString(fn.Recv.List[0].Type)
	}
	
	// Update file line counts (simplified)
	lines := end.Line - pos.Line + 1
	v.file.TotalLines += lines
	v.file.UncoveredLines += lines // All functions are uncovered for now
	
	return function
}

// isTestableFunction determines if a function can be tested
func isTestableFunction(fn *ast.FuncDecl) bool {
	// Skip test functions themselves
	if strings.HasPrefix(fn.Name.Name, "Test") || strings.HasPrefix(fn.Name.Name, "Benchmark") {
		return false
	}
	
	// Skip unexported functions for now (can be configurable)
	if !ast.IsExported(fn.Name.Name) {
		return false
	}
	
	return true
}

// extractParameters extracts function parameters
func extractParameters(fn *ast.FuncDecl) []*models.Param {
	var params []*models.Param
	
	if fn.Type.Params != nil {
		for _, field := range fn.Type.Params.List {
			typeStr := extractTypeString(field.Type)
			
			if len(field.Names) == 0 {
				// Anonymous parameter
				params = append(params, &models.Param{
					Name: "",
					Type: typeStr,
				})
			} else {
				for _, name := range field.Names {
					params = append(params, &models.Param{
						Name: name.Name,
						Type: typeStr,
					})
				}
			}
		}
	}
	
	return params
}

// extractReturnTypes extracts function return types
func extractReturnTypes(fn *ast.FuncDecl) []string {
	var returnTypes []string
	
	if fn.Type.Results != nil {
		for _, field := range fn.Type.Results.List {
			returnTypes = append(returnTypes, extractTypeString(field.Type))
		}
	}
	
	return returnTypes
}

// extractTypeString converts an AST type to a string representation
func extractTypeString(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.SelectorExpr:
		return extractTypeString(t.X) + "." + t.Sel.Name
	case *ast.StarExpr:
		return "*" + extractTypeString(t.X)
	case *ast.ArrayType:
		return "[]" + extractTypeString(t.Elt)
	case *ast.MapType:
		return "map[" + extractTypeString(t.Key) + "]" + extractTypeString(t.Value)
	case *ast.ChanType:
		return "chan " + extractTypeString(t.Value)
	case *ast.InterfaceType:
		return "interface{}"
	case *ast.StructType:
		return "struct{}"
	case *ast.FuncType:
		return "func"
	default:
		return "unknown"
	}
}

// calculateComplexity calculates cyclomatic complexity (simplified)
func calculateComplexity(fn *ast.FuncDecl) int {
	complexity := 1 // Base complexity
	
	ast.Inspect(fn, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt:
			complexity++
		case *ast.CaseClause:
			complexity++
		}
		return true
	})
	
	return complexity
}

// generateSummary creates a summary of the coverage analysis
func generateSummary(result *models.CoverageResult) *models.Summary {
	summary := &models.Summary{}
	
	totalFunctions := 0
	testedFunctions := 0
	totalComplexity := 0
	highComplexityCount := 0
	const highComplexityThreshold = 10
	
	for _, pkg := range result.PackageCoverage {
		summary.TotalPackages++
		summary.TotalFiles += len(pkg.Files)
		summary.TotalLines += pkg.TotalLines
		summary.CoveredLines += pkg.CoveredLines
		summary.UncoveredLines += pkg.UncoveredLines
		
		for _, file := range pkg.Files {
			for _, function := range file.Functions {
				if function.IsTestable {
					totalFunctions++
					totalComplexity += function.Complexity
					
					if function.IsCovered {
						testedFunctions++
					}
					
					if function.Complexity > highComplexityThreshold {
						highComplexityCount++
					}
				}
			}
		}
	}
	
	summary.TotalFunctions = totalFunctions
	summary.TestedFunctions = testedFunctions
	summary.UntestedFunctions = totalFunctions - testedFunctions
	summary.OverallCoverage = result.OverallCoverage
	summary.HighComplexityFunctions = highComplexityCount
	
	if totalFunctions > 0 {
		summary.FunctionCoverage = float64(testedFunctions) / float64(totalFunctions) * 100
		summary.AvgComplexity = float64(totalComplexity) / float64(totalFunctions)
	}
	
	return summary
}