package main

import (
	"fmt"
	"log"
	"os"

	"github.com/spf13/cobra"
	"github.com/example/go-coverage-analyzer/internal/analyzer"
	"github.com/example/go-coverage-analyzer/internal/config"
	"github.com/example/go-coverage-analyzer/internal/reporter"
)

var (
	version = "0.1.0"
	cfg     *config.Config
)

func main() {
	var err error
	cfg, err = config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

var rootCmd = &cobra.Command{
	Use:   "gocov [path]",
	Short: "Go Unit Test Coverage Analyzer",
	Long: `A CLI tool that analyzes Go projects to identify untested code paths 
and generates test templates to improve coverage.`,
	Version: version,
	Args:    cobra.MaximumNArgs(1),
	RunE:    runAnalysis,
}

var analyzeCmd = &cobra.Command{
	Use:   "analyze [path]",
	Short: "Analyze test coverage for a Go project",
	Long: `Analyze the specified Go project (or current directory) to identify
uncovered code and generate a coverage report.`,
	Args: cobra.MaximumNArgs(1),
	RunE: runAnalysis,
}

var generateCmd = &cobra.Command{
	Use:   "generate [path]",
	Short: "Generate test templates for uncovered code",
	Long: `Generate test file templates for functions and methods that lack
test coverage in the specified Go project.`,
	Args: cobra.MaximumNArgs(1),
	RunE: runGenerate,
}

func init() {
	// Global flags
	rootCmd.PersistentFlags().StringP("output", "o", "console", "Output format (console, json, html)")
	rootCmd.PersistentFlags().StringP("config", "c", "", "Configuration file path")
	rootCmd.PersistentFlags().BoolP("verbose", "v", false, "Verbose output")
	rootCmd.PersistentFlags().StringSliceP("exclude", "e", []string{"vendor", "testdata"}, "Directories to exclude")
	rootCmd.PersistentFlags().Float64P("threshold", "t", 80.0, "Coverage threshold percentage")
	
	// Analyze command flags
	analyzeCmd.Flags().BoolP("include-tests", "i", false, "Include test files in analysis")
	analyzeCmd.Flags().StringP("package", "p", "", "Specific package to analyze")
	
	// Generate command flags
	generateCmd.Flags().BoolP("overwrite", "w", false, "Overwrite existing test files")
	generateCmd.Flags().StringP("template", "", "standard", "Test template style (standard, table, benchmark)")
	
	// Add subcommands
	rootCmd.AddCommand(analyzeCmd)
	rootCmd.AddCommand(generateCmd)
}

func runAnalysis(cmd *cobra.Command, args []string) error {
	projectPath := "."
	if len(args) > 0 {
		projectPath = args[0]
	}
	
	// Get flags
	outputFormat, _ := cmd.Flags().GetString("output")
	verbose, _ := cmd.Flags().GetBool("verbose")
	excludeDirs, _ := cmd.Flags().GetStringSlice("exclude")
	threshold, _ := cmd.Flags().GetFloat64("threshold")
	includeTests, _ := cmd.Flags().GetBool("include-tests")
	packageFilter, _ := cmd.Flags().GetString("package")
	
	// Configure analysis options
	opts := &analyzer.Options{
		ProjectPath:   projectPath,
		ExcludeDirs:   excludeDirs,
		IncludeTests:  includeTests,
		PackageFilter: packageFilter,
		Verbose:       verbose,
	}
	
	// Run analysis
	if verbose {
		fmt.Printf("Analyzing Go project at: %s\n", projectPath)
	}
	
	result, err := analyzer.Analyze(opts)
	if err != nil {
		return fmt.Errorf("analysis failed: %w", err)
	}
	
	// Generate report
	reportOpts := &reporter.Options{
		Format:    outputFormat,
		Threshold: threshold,
		Verbose:   verbose,
	}
	
	if err := reporter.Generate(result, reportOpts); err != nil {
		return fmt.Errorf("report generation failed: %w", err)
	}
	
	// Exit with error code if coverage is below threshold
	if result.OverallCoverage < threshold {
		fmt.Printf("\nCoverage %.1f%% is below threshold %.1f%%\n", result.OverallCoverage, threshold)
		os.Exit(1)
	}
	
	return nil
}

func runGenerate(cmd *cobra.Command, args []string) error {
	projectPath := "."
	if len(args) > 0 {
		projectPath = args[0]
	}
	
	// Get flags
	overwrite, _ := cmd.Flags().GetBool("overwrite")
	templateStyle, _ := cmd.Flags().GetString("template")
	verbose, _ := cmd.Flags().GetBool("verbose")
	
	if verbose {
		fmt.Printf("Generating test templates for project: %s\n", projectPath)
		fmt.Printf("Template style: %s, Overwrite: %v\n", templateStyle, overwrite)
	} else {
		fmt.Printf("Generating test templates for: %s\n", projectPath)
	}
	
	// TODO: Implement test template generation
	fmt.Println("Test template generation not yet implemented")
	
	return nil
}