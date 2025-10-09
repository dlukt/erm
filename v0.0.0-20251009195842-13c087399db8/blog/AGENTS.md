# ERM Blog Project - Agent Guidelines

## Build/Test Commands
- `erm gen` - Generate ORM, GraphQL, and migrations from schema
- `erm graphql init` - Initialize GraphQL schema and resolvers
- `erm new <entity>` - Scaffold new entity schema
- `go build ./...` - Build all packages
- `go test ./...` - Run all tests
- `go test -run <TestName> ./...` - Run single test
- `go fmt ./...` - Format Go code
- `go vet ./...` - Analyze code for issues

## Code Style Guidelines
- Use Go 1.25.2+ features and idioms
- Follow standard Go formatting (gofmt)
- Package naming: lowercase, single words when possible
- Exported names: PascalCase, unexported: camelCase
- Error handling: Always check and handle errors explicitly
- Use pgx v5 for database operations
- GraphQL schema follows Relay specification
- Entity schemas go in `schema/` directory
- Generated code in `internal/graphql/`