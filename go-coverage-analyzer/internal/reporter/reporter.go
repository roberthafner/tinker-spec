package reporter

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/example/go-coverage-analyzer/pkg/models"
)

// Options contains configuration for report generation
type Options struct {
	Format    string
	Threshold float64
	Verbose   bool
	Output    string
}

// Generate creates and outputs a coverage report based on the specified format
func Generate(result *models.CoverageResult, opts *Options) error {
	switch strings.ToLower(opts.Format) {
	case "json":
		return generateJSONReport(result, opts)
	case "html":
		return generateHTMLReport(result, opts)
	case "console", "":
		return generateConsoleReport(result, opts)
	default:
		return fmt.Errorf("unsupported output format: %s", opts.Format)
	}
}

// generateConsoleReport creates a human-readable console report
func generateConsoleReport(result *models.CoverageResult, opts *Options) error {
	fmt.Println("=" + strings.Repeat("=", 60) + "=")
	fmt.Println("            GO UNIT TEST COVERAGE ANALYSIS REPORT")
	fmt.Println("=" + strings.Repeat("=", 60) + "=")
	fmt.Printf("Project: %s\n", result.ProjectPath)
	fmt.Printf("Analysis Time: %v\n", result.Metadata.AnalysisTime)
	fmt.Printf("Timestamp: %s\n", result.Timestamp.Format("2006-01-02 15:04:05"))
	fmt.Println()

	// Overall Summary
	summary := result.Summary
	fmt.Println("OVERALL SUMMARY")
	fmt.Println("-" + strings.Repeat("-", 40))
	fmt.Printf("Overall Coverage:        %.1f%%\n", result.OverallCoverage)
	fmt.Printf("Function Coverage:       %.1f%%\n", summary.FunctionCoverage)
	fmt.Printf("Total Packages:          %d\n", summary.TotalPackages)
	fmt.Printf("Total Files:             %d\n", summary.TotalFiles)
	fmt.Printf("Total Functions:         %d\n", summary.TotalFunctions)
	fmt.Printf("Tested Functions:        %d\n", summary.TestedFunctions)
	fmt.Printf("Untested Functions:      %d\n", summary.UntestedFunctions)
	fmt.Printf("Total Lines:             %d\n", summary.TotalLines)
	fmt.Printf("Covered Lines:           %d\n", summary.CoveredLines)
	fmt.Printf("Uncovered Lines:         %d\n", summary.UncoveredLines)
	fmt.Printf("Average Complexity:      %.1f\n", summary.AvgComplexity)
	fmt.Printf("High Complexity Funcs:   %d\n", summary.HighComplexityFunctions)
	fmt.Println()

	// Coverage threshold check
	if result.OverallCoverage < opts.Threshold {
		fmt.Printf("⚠️  WARNING: Coverage %.1f%% is below threshold %.1f%%\n", result.OverallCoverage, opts.Threshold)
		fmt.Println()
	} else {
		fmt.Printf("✅ Coverage %.1f%% meets threshold %.1f%%\n", result.OverallCoverage, opts.Threshold)
		fmt.Println()
	}

	// Package Coverage Details
	if len(result.PackageCoverage) > 0 {
		fmt.Println("PACKAGE COVERAGE")
		fmt.Println("-" + strings.Repeat("-", 60))
		fmt.Printf("%-30s %8s %8s %8s %8s\n", "Package", "Coverage", "Functions", "Lines", "Files")
		fmt.Println(strings.Repeat("-", 70))

		// Sort packages by coverage (lowest first to highlight issues)
		packages := make([]*models.Package, 0, len(result.PackageCoverage))
		for _, pkg := range result.PackageCoverage {
			packages = append(packages, pkg)
		}
		sort.Slice(packages, func(i, j int) bool {
			return packages[i].Coverage < packages[j].Coverage
		})

		for _, pkg := range packages {
			functionCount := 0
			for _, file := range pkg.Files {
				functionCount += len(file.Functions)
			}

			coverageIcon := "✅"
			if pkg.Coverage < opts.Threshold {
				coverageIcon = "❌"
			}

			fmt.Printf("%-30s %7.1f%% %8d %8d %8d %s\n", 
				pkg.Name, pkg.Coverage, functionCount, pkg.TotalLines, len(pkg.Files), coverageIcon)
		}
		fmt.Println()
	}

	// Uncovered Functions (most important for developers)
	uncovered := result.GetUncoveredFunctions()
	if len(uncovered) > 0 {
		fmt.Printf("UNCOVERED FUNCTIONS (%d total)\n", len(uncovered))
		fmt.Println("-" + strings.Repeat("-", 70))
		
		// Sort by complexity (highest first)
		sort.Slice(uncovered, func(i, j int) bool {
			return uncovered[i].Complexity > uncovered[j].Complexity
		})

		// Show top 20 uncovered functions
		maxShow := len(uncovered)
		if maxShow > 20 {
			maxShow = 20
		}

		fmt.Printf("%-25s %-35s %8s %s\n", "Package", "Function", "Complex", "Location")
		fmt.Println(strings.Repeat("-", 80))
		
		for i := 0; i < maxShow; i++ {
			fn := uncovered[i]
			location := fmt.Sprintf("%s:%d-%d", fn.File, fn.StartLine, fn.EndLine)
			
			complexityIcon := ""
			if fn.Complexity > 10 {
				complexityIcon = " ⚠️"
			}
			
			fmt.Printf("%-25s %-35s %8d%s %s\n", 
				fn.Package, fn.Name, fn.Complexity, complexityIcon, location)
		}

		if len(uncovered) > maxShow {
			fmt.Printf("... and %d more uncovered functions\n", len(uncovered)-maxShow)
		}
		fmt.Println()
	}

	// High Complexity Functions
	highComplexity := result.GetHighComplexityFunctions(10)
	if len(highComplexity) > 0 && opts.Verbose {
		fmt.Printf("HIGH COMPLEXITY FUNCTIONS (%d total, complexity > 10)\n", len(highComplexity))
		fmt.Println("-" + strings.Repeat("-", 70))
		
		// Sort by complexity (highest first)
		sort.Slice(highComplexity, func(i, j int) bool {
			return highComplexity[i].Complexity > highComplexity[j].Complexity
		})

		fmt.Printf("%-25s %-35s %8s %8s\n", "Package", "Function", "Complex", "Covered")
		fmt.Println(strings.Repeat("-", 80))
		
		for _, fn := range highComplexity {
			covered := "❌"
			if fn.IsCovered {
				covered = "✅"
			}
			
			fmt.Printf("%-25s %-35s %8d %8s\n", 
				fn.Package, fn.Name, fn.Complexity, covered)
		}
		fmt.Println()
	}

	// Recommendations
	fmt.Println("RECOMMENDATIONS")
	fmt.Println("-" + strings.Repeat("-", 30))
	
	if summary.UntestedFunctions > 0 {
		fmt.Printf("• Add tests for %d untested functions\n", summary.UntestedFunctions)
	}
	
	if summary.HighComplexityFunctions > 0 {
		fmt.Printf("• Consider refactoring %d high complexity functions\n", summary.HighComplexityFunctions)
	}
	
	lowCoveragePackages := result.GetLowCoveragePackages(opts.Threshold)
	if len(lowCoveragePackages) > 0 {
		fmt.Printf("• Focus on %d packages below %.1f%% threshold\n", len(lowCoveragePackages), opts.Threshold)
	}

	if summary.UntestedFunctions == 0 && len(lowCoveragePackages) == 0 {
		fmt.Println("• Great job! All functions have test coverage")
	} else {
		fmt.Println("• Run 'gocov generate' to create test templates for uncovered functions")
	}

	return nil
}

// generateJSONReport creates a JSON report
func generateJSONReport(result *models.CoverageResult, opts *Options) error {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}

	if opts.Output != "" {
		return os.WriteFile(opts.Output, data, 0644)
	}

	fmt.Println(string(data))
	return nil
}

// generateHTMLReport creates an HTML report (placeholder for now)
func generateHTMLReport(result *models.CoverageResult, opts *Options) error {
	html := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <title>Go Coverage Report - %s</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 20px; }
        .header { background: #f0f0f0; padding: 20px; border-radius: 5px; }
        .summary { margin: 20px 0; }
        .coverage-good { color: #28a745; }
        .coverage-warning { color: #ffc107; }
        .coverage-danger { color: #dc3545; }
        table { border-collapse: collapse; width: 100%%; }
        th, td { border: 1px solid #ddd; padding: 8px; text-align: left; }
        th { background-color: #f2f2f2; }
    </style>
</head>
<body>
    <div class="header">
        <h1>Go Coverage Report</h1>
        <p>Project: %s</p>
        <p>Generated: %s</p>
        <p>Overall Coverage: <span class="coverage-good">%.1f%%</span></p>
    </div>
    
    <div class="summary">
        <h2>Summary</h2>
        <p>Total Functions: %d</p>
        <p>Tested Functions: %d</p>
        <p>Untested Functions: %d</p>
    </div>
    
    <p><em>Detailed HTML report generation coming soon...</em></p>
</body>
</html>`,
		result.ProjectPath,
		result.ProjectPath,
		result.Timestamp.Format("2006-01-02 15:04:05"),
		result.OverallCoverage,
		result.Summary.TotalFunctions,
		result.Summary.TestedFunctions,
		result.Summary.UntestedFunctions,
	)

	if opts.Output != "" {
		return os.WriteFile(opts.Output, []byte(html), 0644)
	}

	fmt.Println(html)
	return nil
}