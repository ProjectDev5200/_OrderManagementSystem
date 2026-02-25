# Contributing Guidelines

## Coding Standards

### Documentation
- All packages must have package-level documentation
- All exported types, functions, and methods must have doc comments
- Doc comments start with the name of the element being described
- Use complete sentences ending with periods

### Error Handling
- Never ignore errors (no `_` for error returns)
- Wrap errors with context using `fmt.Errorf` with `%w`
- Define sentinel errors as package-level variables
- Check errors immediately after function calls

### Naming Conventions
- Use camelCase for unexported names
- Use PascalCase for exported names
- Interface names: `Repository`, `Service` (not `IRepository`)
- Error variables: `ErrNotFound`, `ErrInvalid` prefix

### Function Signatures
- Context as first parameter: `func Do(ctx context.Context, ...)`
- Return errors as last return value
- Use named return values sparingly

### Testing
- Use table-driven tests
- Test file naming: `*_test.go`
- Test function naming: `TestFunctionName`
- Use subtests with `t.Run()`

### Code Organization
- Follow standard Go project layout (`cmd/`, `internal/`)
- Group imports: stdlib, external, internal
- Keep functions small and focused
- One concept per file

### Before Committing
```bash
make lint    # Run linter
make test    # Run tests
make fmt     # Format code
```

## Pull Request Process
1. Ensure all tests pass
2. Update documentation
3. Add tests for new features
4. Keep commits atomic and well-described
