package models

import (
	"time"
)

// CoverageResult represents the complete coverage analysis result for a project
type CoverageResult struct {
	ProjectPath        string              `json:"project_path"`
	Timestamp         time.Time           `json:"timestamp"`
	OverallCoverage   float64             `json:"overall_coverage"`
	PackageCoverage   map[string]*Package `json:"packages"`
	UncoveredFunctions []*Function        `json:"uncovered_functions"`
	Summary           *Summary            `json:"summary"`
	Metadata          *Metadata           `json:"metadata"`
}

// Package represents coverage information for a Go package
type Package struct {
	Name            string              `json:"name"`
	Path            string              `json:"path"`
	Coverage        float64             `json:"coverage"`
	Files           map[string]*File    `json:"files"`
	TotalLines      int                 `json:"total_lines"`
	CoveredLines    int                 `json:"covered_lines"`
	UncoveredLines  int                 `json:"uncovered_lines"`
}

// File represents coverage information for a Go source file
type File struct {
	Name            string      `json:"name"`
	Path            string      `json:"path"`
	Coverage        float64     `json:"coverage"`
	Functions       []*Function `json:"functions"`
	TotalLines      int         `json:"total_lines"`
	CoveredLines    int         `json:"covered_lines"`
	UncoveredLines  int         `json:"uncovered_lines"`
	CoverageBlocks  []*Block    `json:"coverage_blocks"`
}

// Function represents a function or method that can be tested
type Function struct {
	Name           string    `json:"name"`
	Signature      string    `json:"signature"`
	File           string    `json:"file"`
	Package        string    `json:"package"`
	StartLine      int       `json:"start_line"`
	EndLine        int       `json:"end_line"`
	Coverage       float64   `json:"coverage"`
	IsCovered      bool      `json:"is_covered"`
	IsTestable     bool      `json:"is_testable"`
	IsMethod       bool      `json:"is_method"`
	ReceiverType   string    `json:"receiver_type,omitempty"`
	Parameters     []*Param  `json:"parameters"`
	ReturnTypes    []string  `json:"return_types"`
	Complexity     int       `json:"complexity"`
	HasTests       bool      `json:"has_tests"`
	TestFiles      []string  `json:"test_files,omitempty"`
}

// Param represents a function parameter
type Param struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

// Block represents a coverage block (statement or branch)
type Block struct {
	StartLine   int     `json:"start_line"`
	StartCol    int     `json:"start_col"`
	EndLine     int     `json:"end_line"`
	EndCol      int     `json:"end_col"`
	NumStmts    int     `json:"num_statements"`
	Count       int64   `json:"count"`
	IsCovered   bool    `json:"is_covered"`
}

// Summary provides high-level coverage statistics
type Summary struct {
	TotalPackages      int     `json:"total_packages"`
	TotalFiles         int     `json:"total_files"`
	TotalFunctions     int     `json:"total_functions"`
	TestedFunctions    int     `json:"tested_functions"`
	UntestedFunctions  int     `json:"untested_functions"`
	TotalLines         int     `json:"total_lines"`
	CoveredLines       int     `json:"covered_lines"`
	UncoveredLines     int     `json:"uncovered_lines"`
	OverallCoverage    float64 `json:"overall_coverage"`
	FunctionCoverage   float64 `json:"function_coverage"`
	
	// Coverage by category
	PublicFunctionCoverage  float64 `json:"public_function_coverage"`
	PrivateFunctionCoverage float64 `json:"private_function_coverage"`
	MethodCoverage          float64 `json:"method_coverage"`
	
	// Quality metrics
	AvgComplexity          float64 `json:"avg_complexity"`
	HighComplexityFunctions int    `json:"high_complexity_functions"`
}

// Metadata contains information about the analysis execution
type Metadata struct {
	Version         string        `json:"version"`
	AnalysisTime    time.Duration `json:"analysis_time"`
	GoVersion       string        `json:"go_version"`
	ModulePath      string        `json:"module_path"`
	BuildConstraints []string     `json:"build_constraints,omitempty"`
	ExcludedDirs    []string      `json:"excluded_dirs"`
	IncludedPackages []string     `json:"included_packages"`
	Configuration   interface{}   `json:"configuration,omitempty"`
}

// TestableFunction represents a function that can have tests generated for it
type TestableFunction struct {
	*Function
	SuggestedTestName string   `json:"suggested_test_name"`
	TestType          string   `json:"test_type"` // unit, integration, benchmark
	MockableTypes     []string `json:"mockable_types,omitempty"`
	TestData          interface{} `json:"test_data,omitempty"`
}

// GetUncoveredFunctions returns all functions that lack test coverage
func (cr *CoverageResult) GetUncoveredFunctions() []*Function {
	var uncovered []*Function
	
	for _, pkg := range cr.PackageCoverage {
		for _, file := range pkg.Files {
			for _, function := range file.Functions {
				if !function.IsCovered && function.IsTestable {
					uncovered = append(uncovered, function)
				}
			}
		}
	}
	
	return uncovered
}

// GetPackageByName returns a package by name
func (cr *CoverageResult) GetPackageByName(name string) *Package {
	return cr.PackageCoverage[name]
}

// GetLowCoveragePackages returns packages below the specified threshold
func (cr *CoverageResult) GetLowCoveragePackages(threshold float64) []*Package {
	var lowCoverage []*Package
	
	for _, pkg := range cr.PackageCoverage {
		if pkg.Coverage < threshold {
			lowCoverage = append(lowCoverage, pkg)
		}
	}
	
	return lowCoverage
}

// GetHighComplexityFunctions returns functions with complexity above threshold
func (cr *CoverageResult) GetHighComplexityFunctions(threshold int) []*Function {
	var highComplexity []*Function
	
	for _, pkg := range cr.PackageCoverage {
		for _, file := range pkg.Files {
			for _, function := range file.Functions {
				if function.Complexity > threshold {
					highComplexity = append(highComplexity, function)
				}
			}
		}
	}
	
	return highComplexity
}