# Order Management System

Production-ready Go service implementing order completion with transactional outbox pattern.

## Architecture

- **Domain-Driven Design** with clean separation of concerns
- **Outbox Pattern** for reliable event publishing
- **Wrapped errors** for proper error handling
- **Context-first** method signatures following Go conventions

## Project Structure

```
cmd/ordermanagement/     # Application entry point
internal/
  contracts/             # Repository interfaces
  domain/                # Business logic and entities
  errors/                # Error definitions
  repo/                  # Repository implementations
  usecases/              # Use case interactors
```

## Quick Start

```bash
# Build
make build

# Run tests
make test

# Run linter
make lint

# Run application
make run

# Build Docker image
make docker-build
```

## Testing

Comprehensive test coverage with table-driven tests:
- Domain entity tests
- Repository tests  
- Use case integration tests

Run: `go test -v ./...`

## Production Signals

✅ Proper Go project structure (cmd/, internal/)  
✅ Error wrapping with fmt.Errorf  
✅ Context as first parameter  
✅ Table-driven tests  
✅ CI/CD pipeline (.github/workflows)  
✅ Dockerfile for containerization  
✅ Makefile for automation  
✅ golangci-lint configuration  

## Database Schema

See `SCHEMA.sql` for orders and outbox tables.
