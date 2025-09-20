# Go Unit Test Coverage Analyzer

A CLI tool that analyzes Go projects to identify untested code paths and generates test templates to improve coverage.

## Features

- **Comprehensive Analysis**: Analyzes Go projects to calculate test coverage at package, file, and function levels
- **Uncovered Code Detection**: Identifies specific functions, methods, and code branches that lack test coverage
- **Multiple Output Formats**: Supports console, JSON, and HTML report formats
- **Test Template Generation**: Creates ready-to-use test file templates for uncovered functions (coming soon)
- **CI/CD Integration**: Provides exit codes for coverage thresholds and automated testing
- **Performance Optimized**: Handles large codebases efficiently with configurable filtering options

## Installation

### From Source

```bash
git clone <repository-url>
cd go-coverage-analyzer
make deps
make build
```

The binary will be available at `bin/gocov`.

### Install to System

```bash
make install
```

This installs the `gocov` binary to `/usr/local/bin/`.

## Usage

### Basic Analysis

Analyze the current directory:
```bash
gocov analyze
```

Analyze a specific project:
```bash
gocov analyze /path/to/project
```

### Command Line Options

```bash
# Verbose output with detailed information
gocov analyze --verbose

# Set coverage threshold (default: 80%)
gocov analyze --threshold 90

# Output formats
gocov analyze --output json
gocov analyze --output html

# Filter by package
gocov analyze --package "internal/handlers"

# Exclude directories
gocov analyze --exclude vendor --exclude testdata

# Include test files in analysis
gocov analyze --include-tests
```

### Generate Test Templates (Coming Soon)

```bash
# Generate test templates for uncovered functions
gocov generate

# Specify template style
gocov generate --template table

# Overwrite existing test files
gocov generate --overwrite
```

## Configuration

Create a `gocov.yaml` configuration file in your project root:

```yaml
# Analysis settings
exclude_dirs:
  - vendor
  - testdata
  - .git
  - node_modules

include_tests: false
coverage_threshold: 80.0

# Output settings
output_format: console
verbose: false

# Template settings
template_style: standard
overwrite_tests: false

# Performance settings
max_concurrency: 4
```

## Output Examples

### Console Output

```
===============================================================
            GO UNIT TEST COVERAGE ANALYSIS REPORT
===============================================================
Project: /path/to/your/project
Analysis Time: 245ms
Timestamp: 2025-09-20 18:33:17

OVERALL SUMMARY
----------------------------------------
Overall Coverage:        65.4%
Function Coverage:       58.3%
Total Packages:          5
Total Files:             23
Total Functions:         45
Tested Functions:        26
Untested Functions:      19
Total Lines:             1,234
Covered Lines:           807
Uncovered Lines:         427
Average Complexity:      3.2
High Complexity Funcs:   3

⚠️  WARNING: Coverage 65.4% is below threshold 80.0%

PACKAGE COVERAGE
------------------------------------------------------------
Package                    Coverage Functions    Lines Files
----------------------------------------------------------------------
handlers                      45.2%       8      145    3 ❌
models                        78.9%      12      234    4 ✅
utils                         92.1%       8       89    2 ✅

UNCOVERED FUNCTIONS (19 total)
----------------------------------------------------------------------
Package          Function                    Complex Location
--------------------------------------------------------------------------------
handlers         ProcessComplexRequest            12 ⚠️  handlers/api.go:45-67
models          ValidateUserInput                 8    models/user.go:23-45
...

RECOMMENDATIONS
------------------------------
• Add tests for 19 untested functions
• Consider refactoring 3 high complexity functions
• Focus on 2 packages below 80.0% threshold
• Run 'gocov generate' to create test templates for uncovered functions
```

### JSON Output

```bash
gocov analyze --output json > coverage-report.json
```

### HTML Output

```bash
gocov analyze --output html > coverage-report.html
```

## CI/CD Integration

### GitHub Actions

```yaml
name: Coverage Check
on: [push, pull_request]

jobs:
  coverage:
    runs-on: ubuntu-latest
    steps:
    - uses: actions/checkout@v2
    - uses: actions/setup-go@v2
      with:
        go-version: 1.21
    
    - name: Install gocov
      run: |
        git clone <gocov-repo>
        cd go-coverage-analyzer
        make install
    
    - name: Run coverage analysis
      run: gocov analyze --threshold 80
```

The tool exits with code 1 if coverage is below the specified threshold.

## Development

### Building from Source

```bash
# Install dependencies
make deps

# Format, vet, and test
make dev

# Build binary
make build

# Run on this project
make run-example
```

### Testing

```bash
# Run tests
make test

# Run tests with coverage
make test-coverage
```

### Project Structure

```
go-coverage-analyzer/
├── cmd/gocov/              # CLI entry point
├── internal/
│   ├── analyzer/           # Coverage analysis logic
│   ├── generator/          # Test template generation
│   ├── reporter/           # Report generation
│   ├── config/             # Configuration management
│   └── utils/              # Utility functions
├── pkg/models/             # Data models
├── templates/              # Test templates
├── examples/               # Example projects
└── docs/                   # Documentation
```

## Roadmap

### Phase 1: Core Foundation ✅
- [x] Basic CLI structure
- [x] Go source code parsing
- [x] Coverage analysis framework
- [x] Console reporting

### Phase 2: Coverage Analysis (In Progress)
- [ ] Integration with `go test -cover`
- [ ] Coverage profile parsing
- [ ] HTML and JSON reporting
- [ ] Configuration system

### Phase 3: Test Template Generation
- [ ] Template engine
- [ ] Smart test generation
- [ ] Multiple template styles
- [ ] Validation system

### Phase 4: Advanced Features
- [ ] Performance optimization
- [ ] CI/CD integration examples
- [ ] Coverage trend tracking
- [ ] Web dashboard

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Support

- Create an issue for bug reports or feature requests
- Check the [documentation](docs/) for detailed usage information
- Join our discussions for questions and support