# Contributing to CogniNexus

Thank you for your interest in contributing to CogniNexus! This document provides guidelines and instructions for contributing.

## Code of Conduct

Please be respectful and constructive in all interactions with the community.

## How to Contribute

### Reporting Bugs

Before creating a bug report, please check existing issues to avoid duplicates.

When filing a bug report, include:
- A clear, descriptive title
- Steps to reproduce the issue
- Expected behavior
- Actual behavior
- Environment details (OS, Go version, Kubernetes version)
- Relevant logs or screenshots

### Suggesting Enhancements

Enhancement suggestions are welcome! Please:
- Use a clear, descriptive title
- Provide a detailed description of the proposed feature
- Explain why this enhancement would be useful
- Include examples if applicable

### Pull Requests

1. **Fork the repository** and create your branch from `main`
2. **Make your changes** following our coding standards
3. **Add tests** for new functionality
4. **Update documentation** as needed
5. **Ensure tests pass**: `make test`
6. **Lint your code**: `make lint`
7. **Submit a pull request**

## Development Setup

See [Quick Start Guide](docs/deployment/quickstart.md) for detailed setup instructions.

```bash
# Clone your fork
git clone https://github.com/YOUR_USERNAME/CogniNexus.git
cd CogniNexus

# Add upstream remote
git remote add upstream https://github.com/liqcui/CogniNexus.git

# Install dependencies
make install-deps

# Setup development environment
make dev-setup
```

## Coding Standards

### Go Code

- Follow [Effective Go](https://golang.org/doc/effective_go.html)
- Use `gofmt` for formatting: `make fmt`
- Run linter: `make lint`
- Write tests for new code
- Keep functions small and focused
- Use meaningful variable and function names
- Add comments for exported functions

### Code Structure

```go
// Package documentation
package mypackage

import (
    // Standard library
    "context"
    "fmt"

    // Third-party
    "github.com/gin-gonic/gin"

    // Internal
    "github.com/liqcui/CogniNexus/pkg/config"
)

// Exported types and functions have comments
type MyStruct struct {
    Field string
}

// NewMyStruct creates a new MyStruct instance
func NewMyStruct() *MyStruct {
    return &MyStruct{}
}
```

### Commit Messages

Follow [Conventional Commits](https://www.conventionalcommits.org/):

```
<type>(<scope>): <description>

[optional body]

[optional footer]
```

Types:
- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation changes
- `style`: Code style changes (formatting, etc.)
- `refactor`: Code refactoring
- `test`: Adding or updating tests
- `chore`: Maintenance tasks

Examples:
```
feat(auth): add JWT token refresh endpoint

fix(scheduler): resolve GPU allocation race condition

docs(api): update authentication documentation
```

### Testing

- Write unit tests for all new code
- Aim for >70% code coverage
- Use table-driven tests where appropriate
- Mock external dependencies

Example test:
```go
func TestMyFunction(t *testing.T) {
    tests := []struct {
        name     string
        input    string
        expected string
        wantErr  bool
    }{
        {
            name:     "valid input",
            input:    "test",
            expected: "TEST",
            wantErr:  false,
        },
        // More test cases...
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result, err := MyFunction(tt.input)
            if (err != nil) != tt.wantErr {
                t.Errorf("MyFunction() error = %v, wantErr %v", err, tt.wantErr)
                return
            }
            if result != tt.expected {
                t.Errorf("MyFunction() = %v, want %v", result, tt.expected)
            }
        })
    }
}
```

## Project Structure

```
CogniNexus/
├── cmd/              # Service entry points
├── internal/         # Private application code
├── pkg/              # Public libraries
├── api/              # API definitions
├── web/              # Frontend code
├── deployments/      # Deployment files
├── scripts/          # Utility scripts
├── configs/          # Configuration
├── migrations/       # Database migrations
├── docs/             # Documentation
└── test/             # Tests
```

## Pull Request Process

1. **Update your fork**:
   ```bash
   git fetch upstream
   git rebase upstream/main
   ```

2. **Create a feature branch**:
   ```bash
   git checkout -b feature/my-feature
   ```

3. **Make your changes** and commit:
   ```bash
   git add .
   git commit -m "feat(scope): description"
   ```

4. **Run tests**:
   ```bash
   make test
   make lint
   ```

5. **Push to your fork**:
   ```bash
   git push origin feature/my-feature
   ```

6. **Create pull request** on GitHub

7. **Address review comments** if any

8. **Squash commits** if requested before merge

## Review Process

- All submissions require review
- Reviewers will check:
  - Code quality and style
  - Test coverage
  - Documentation updates
  - Breaking changes
- Address feedback promptly
- Be patient - reviews may take a few days

## Documentation

- Update relevant documentation for new features
- Keep API documentation in sync with code
- Add examples for new functionality
- Update README if needed

## License

By contributing, you agree that your contributions will be licensed under the Apache License 2.0.

## Questions?

- Open a [GitHub Discussion](https://github.com/liqcui/CogniNexus/discussions)
- Check existing [documentation](docs/)
- Ask in pull request comments

## Recognition

Contributors will be recognized in:
- Release notes
- Contributors list
- Special acknowledgments for significant contributions

Thank you for contributing to CogniNexus! 🚀
