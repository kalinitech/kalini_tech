# Contributing to Portfolio API Service

## Code of Conduct

Be respectful and professional in all interactions.

## Getting Started

1. Fork the repository
2. Clone your fork
3. Create a feature branch: `git checkout -b feature/your-feature`
4. Make your changes
5. Write or update tests
6. Run tests: `go test ./...`
7. Format code: `go fmt ./...`
8. Commit: `git commit -am 'Add your feature'`
9. Push: `git push origin feature/your-feature`
10. Create a Pull Request

## Code Standards

### Go Best Practices

- Follow the [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- Use idiomatic Go patterns
- Keep functions small and focused
- Add comments for exported functions
- Handle errors explicitly

### File Organization

- Keep related code together
- Follow the project structure
- One primary type per file (in most cases)

### Testing

- Write tests for new features
- Maintain >80% code coverage
- Test both success and error cases
- Use table-driven tests for multiple scenarios

### Comments

```go
// Exported functions should have a comment
func MyFunction() {
    // Unexported helper functions can have minimal comments
}
```

## Pull Request Process

1. Update README.md with new features
2. Ensure tests pass: `go test -v ./...`
3. Ensure code is formatted: `go fmt ./...`
4. Update documentation if needed
5. Link any related issues

## Reporting Issues

Include:
- Go version
- OS and environment
- Steps to reproduce
- Expected vs actual behavior
- Error messages/logs

## Feature Requests

Describe:
- Use case
- Expected behavior
- Why it's needed
- Potential implementation approach

## License

By contributing, you agree your code is licensed under the MIT License.
