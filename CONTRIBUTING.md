# Contributing to ConfigMate

Thank you for your interest in contributing to ConfigMate! 🎉

## Table of Contents

- [Code of Conduct](#code-of-conduct)
- [How Can I Contribute?](#how-can-i-contribute)
- [Development Setup](#development-setup)
- [Pull Request Process](#pull-request-process)
- [Style Guidelines](#style-guidelines)
- [Testing Guidelines](#testing-guidelines)

## Code of Conduct

This project adheres to a Code of Conduct. By participating, you are expected to uphold this code. Please report unacceptable behavior to the project maintainers.

## How Can I Contribute?

### Reporting Bugs

Before creating bug reports, please check existing issues. When creating a bug report, include:

- **Clear title and description**
- **Steps to reproduce** the issue
- **Expected behavior** vs **actual behavior**
- **Go version** and **OS**
- **Code sample** (if applicable)

**Example:**

```markdown
## Bug: Required field validation fails for nested structs

**Steps to Reproduce:**

1. Define nested struct with required field
2. Load config without that field
3. No error is returned

**Expected:** Error for missing required field
**Actual:** Config loads successfully

**Go Version:** 1.24
**OS:** Linux
```

### Suggesting Enhancements

Enhancement suggestions are tracked as GitHub issues. Include:

- **Clear title** describing the enhancement
- **Detailed description** of the proposed functionality
- **Use cases** explaining why this would be useful
- **Code examples** (if applicable)

### Your First Code Contribution

Unsure where to begin? Look for issues labeled:

- `good first issue` - Simple issues for newcomers
- `help wanted` - Issues that need assistance
- `documentation` - Documentation improvements

## Development Setup

### Prerequisites

- Go 1.23 or higher
- Git
- Make (optional, for using Makefile)

### Setup Steps

1. **Fork the repository**

2. **Clone your fork**

   ```bash
   git clone https://github.com/YOUR_USERNAME/configmate.git
   cd configmate
   ```

3. **Install dependencies**

   ```bash
   go mod download
   ```

4. **Install development tools**

   ```bash
   # Using Makefile
   make install-tools

   # Or manually
   go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
   ```

5. **Run tests to verify setup**
   ```bash
   go test ./...
   ```

## Pull Request Process

### Before Submitting

1. **Create a feature branch**

   ```bash
   git checkout -b feature/your-feature-name
   ```

2. **Make your changes**

   - Write clean, idiomatic Go code
   - Follow the style guidelines below
   - Add tests for new functionality
   - Update documentation

3. **Run checks locally**

   ```bash
   # Format code
   gofmt -s -w .

   # Run linter
   golangci-lint run ./...

   # Run tests
   go test -v -race ./...

   # Or use Makefile
   make all
   ```

4. **Commit your changes**

   ```bash
   git add .
   git commit -m "feat: add awesome feature"
   ```

   Use conventional commit messages:

   - `feat:` New feature
   - `fix:` Bug fix
   - `docs:` Documentation changes
   - `test:` Adding tests
   - `refactor:` Code refactoring
   - `perf:` Performance improvements
   - `chore:` Maintenance tasks

### Submitting the Pull Request

1. **Push to your fork**

   ```bash
   git push origin feature/your-feature-name
   ```

2. **Create Pull Request**

   - Go to the original repository
   - Click "New Pull Request"
   - Select your fork and branch
   - Fill in the PR template

3. **PR Title Format**

   ```
   [Type] Brief description

   Examples:
   [Feature] Add support for TOML configuration
   [Fix] Resolve nested struct validation bug
   [Docs] Update installation instructions
   ```

4. **PR Description Should Include**
   - What changes were made
   - Why these changes are needed
   - Any related issues (use `Closes #123`)
   - Screenshots (if UI-related)
   - Testing performed

### Review Process

- Maintainers will review your PR
- Address any requested changes
- Once approved, your PR will be merged

## Style Guidelines

### Go Code Style

Follow standard Go conventions:

1. **Use `gofmt`**

   ```bash
   gofmt -s -w .
   ```

2. **Follow Effective Go**

   - [Effective Go](https://golang.org/doc/effective_go.html)
   - Use meaningful variable names
   - Keep functions small and focused

3. **Documentation**

   - Add godoc comments for exported functions
   - Include examples where helpful

   ```go
   // Load loads configuration from multiple sources.
   // Sources are processed in order, with later sources overriding earlier ones.
   //
   // Example:
   //   var cfg Config
   //   err := Load(&cfg, ".env", "config.yaml")
   func Load(cfg interface{}, sources ...string) error {
       // implementation
   }
   ```

4. **Error Handling**

   - Always check errors
   - Return meaningful error messages
   - Use error wrapping with `fmt.Errorf`

   ```go
   if err != nil {
       return fmt.Errorf("failed to load config: %w", err)
   }
   ```

5. **Naming Conventions**
   - Use camelCase for private functions/variables
   - Use PascalCase for exported functions/variables
   - Use ALL_CAPS for constants

### Code Organization

```go
// Good structure
package configmate

import (
    // Standard library
    "fmt"
    "os"

    // Third-party
    "gopkg.in/yaml.v3"

    // Internal
    "github.com/psmohan/configmate/internal/loader"
)

// Constants
const MaxFileSize = 10 * 1024 * 1024

// Types
type Config struct { }

// Constructor
func NewConfig() *Config { }

// Methods
func (c *Config) Load() error { }

// Helper functions
func validatePath(path string) error { }
```

## Testing Guidelines

### Writing Tests

1. **Test File Naming**

   - Test files: `*_test.go`
   - Benchmark files: `*_bench_test.go`

2. **Test Function Naming**

   ```go
   func TestFunctionName(t *testing.T) { }
   func TestFunctionName_EdgeCase(t *testing.T) { }
   func BenchmarkFunctionName(b *testing.B) { }
   ```

3. **Use Table-Driven Tests**

   ```go
   func TestLoad(t *testing.T) {
       tests := []struct {
           name    string
           input   string
           want    Config
           wantErr bool
       }{
           {
               name:    "valid config",
               input:   "config.yaml",
               want:    Config{Port: 8080},
               wantErr: false,
           },
           // More test cases...
       }

       for _, tt := range tests {
           t.Run(tt.name, func(t *testing.T) {
               // Test implementation
           })
       }
   }
   ```

4. **Test Coverage**

   - Aim for >80% coverage
   - Cover edge cases
   - Test error paths

5. **Use Test Helpers**
   ```go
   func setupTestConfig(t *testing.T) string {
       t.Helper()
       tmpDir := t.TempDir()
       // Setup code
       return tmpDir
   }
   ```

### Running Tests

```bash
# Run all tests
go test ./...

# Run with race detector
go test -race ./...

# Run with coverage
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Run specific test
go test -run TestLoad ./pkg/configmate

# Run benchmarks
go test -bench=. ./...
```

## Documentation Guidelines

### Code Documentation

- Document all exported functions, types, and constants
- Use complete sentences
- Include examples where helpful

### Markdown Documentation

- Use clear, concise language
- Include code examples
- Add table of contents for long documents
- Use proper formatting (headings, lists, code blocks)

## Project Structure

```
configmate/
├── cmd/
│   └── example/          # Example applications
├── pkg/
│   └── configmate/       # Public API
├── internal/             # Private packages
│   ├── envloader/
│   ├── fileloader/
│   ├── merge/
│   └── validator/
├── testdata/             # Test fixtures
├── .github/
│   └── workflows/        # CI/CD workflows
└── docs/                 # Additional documentation
```

## Commit Message Guidelines

Follow [Conventional Commits](https://www.conventionalcommits.org/):

```
<type>(<scope>): <subject>

<body>

<footer>
```

**Types:**

- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation
- `style`: Formatting (no code change)
- `refactor`: Code restructuring
- `test`: Adding tests
- `chore`: Maintenance

**Example:**

```
feat(loader): add support for TOML files

- Implement TOML parser
- Add tests for TOML loading
- Update documentation

Closes #42
```

## Questions?

- Open an issue for general questions
- Tag maintainers in PR for specific questions
- Check existing issues and PRs first

## Recognition

Contributors will be acknowledged in:

- CHANGELOG.md
- README.md contributors section
- GitHub contributors page

Thank you for contributing to ConfigMate! 🚀
