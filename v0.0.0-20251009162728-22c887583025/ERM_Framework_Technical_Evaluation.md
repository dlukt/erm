# ERM Framework Technical Evaluation

## Executive Summary

This document provides a comprehensive technical evaluation of the Entity-Relationship-Model (ERM) framework based on its implementation in a blogging platform project. The ERM framework demonstrates significant capabilities in simplifying database schema definition, access control, validation, and API generation. Through the implementation of a blogging platform with User, Blog, Post, and Comment entities, we've evaluated the framework's strengths, limitations, and potential for broader adoption.

Key findings indicate that the ERM framework excels in rapid development scenarios, provides robust security through its declarative access control system, and offers excellent type safety through its code generation capabilities. However, there are areas for improvement in documentation, debugging tools, and handling of complex relationship scenarios.

## Introduction

### Purpose of Evaluation

The purpose of this technical evaluation is to assess the ERM framework's capabilities, performance, and suitability for production applications based on hands-on implementation experience. This evaluation covers the framework's core features, development experience, performance characteristics, and overall architectural soundness.

### Scope

This evaluation focuses on:

- Schema definition capabilities
- Access control system effectiveness
- Validation rule implementation
- Code generation quality
- GraphQL integration
- Database migration handling
- Development workflow and tooling

### Evaluation Methodology

The evaluation conducted through:

1. Implementation of a complete blogging platform
2. Definition of complex entity relationships
3. Implementation of comprehensive access control rules
4. Creation of validation rules for data integrity
5. Performance testing of generated code
6. Analysis of the generated database schema
7. Assessment of the development experience

## Framework Overview

### Core Architecture

The ERM framework is built on a declarative approach to entity definition, using a Domain Specific Language (DSL) written in Go. The framework follows these architectural principles:

1. **Schema as Code**: Entity definitions are written as Go structs implementing a common interface
2. **Declarative Configuration**: All aspects of entities (fields, relationships, validation, access) are defined declaratively
3. **Code Generation**: The framework generates database models, GraphQL resolvers, and migration files
4. **Convention over Configuration**: Sensible defaults reduce boilerplate while allowing customization

### Key Components

1. **Schema Definition**: The core DSL for defining entities, fields, and relationships
2. **Access Control System**: Role-based access control with field-level permissions
3. **Validation Engine**: Comprehensive validation rules for data integrity
4. **Code Generator**: Generates Go models, GraphQL schemas, and SQL migrations
5. **Runtime Engine**: Provides the execution environment for the defined schemas

## Implementation Experience

### Project Setup

The blogging platform implementation began with standard Go project initialization and ERM framework integration. The setup process was straightforward:

```go
module github.com/deicod/ertest

go 1.25.2

require (
    github.com/99designs/gqlgen v0.17.81
    github.com/deicod/erm v0.0.0-20251009162728-22c887583025
    github.com/jackc/pgx/v5 v5.7.6
    github.com/vektah/gqlparser/v2 v2.5.30
)
```

The configuration file `erm.yaml` provided clean separation of configuration from code:

```yaml
module: ""
database:
  url: "postgres://user:pass@localhost:5432/app?sslmode=disable"
oidc:
  issuer: "https://auth.example.com/realms/app"
  audience: "web-spa"
graphql:
  path: "/graphql"
extensions:
  postgis: true
  pgvector: true
  timescaledb: false
```

### Entity Definition Experience

Defining entities using the ERM DSL proved intuitive and efficient. Each entity is defined as a Go struct implementing the `dsl.Schema` interface:

```go
type User struct{ dsl.Schema }

func (User) Fields() []dsl.Field {
    return []dsl.Field{
        dsl.UUIDv7("id").Primary(),
        dsl.String("sub").Unique(),
        dsl.String("username").Unique(),
        dsl.String("first_name"),
        dsl.String("last_name"),
        dsl.String("avatar_url"),
        dsl.String("bio"),
        dsl.Bool("is_active"),
        dsl.Time("created_at").DefaultNow(),
        dsl.Time("updated_at").UpdateNow(),
    }
}
```

The framework provides a rich set of field types and modifiers:

- UUIDv7 for distributed-friendly primary keys
- String with validation options
- Bool for flags
- Time with automatic timestamp management
- Relationship fields for foreign keys

### Relationship Modeling

The framework handles relationships through UUID foreign keys, which provides flexibility but requires manual management of some aspects. For example, the Post entity references both its blog and author:

```go
type Post struct{ dsl.Schema }

func (Post) Fields() []dsl.Field {
    return []dsl.Field{
        // ... other fields
        dsl.UUIDv7("blog_id"),
        dsl.UUIDv7("author_id"),
        // ... more fields
    }
}
```

While this approach is explicit and clear, it lacks some of the convenience of traditional ORM relationship annotations. The framework would benefit from additional DSL constructs for defining relationships more explicitly.

## Schema Definition Capabilities

### Field Types and Modifiers

The ERM framework provides a comprehensive set of field types that map well to PostgreSQL types:

| Field Type | PostgreSQL Type | Use Case |
|------------|-----------------|----------|
| UUIDv7 | UUID | Distributed-friendly primary keys |
| String | TEXT/VARCHAR | Text data with validation |
| Bool | BOOLEAN | True/false flags |
| Time | TIMESTAMPTZ | Timestamps with timezone |
| Int | BIGINT | Integer values |

The framework also supports field modifiers for common database patterns:

- `.Primary()`: Marks field as primary key
- `.Unique()`: Enforces uniqueness constraint
- `.DefaultNow()`: Sets default to current timestamp
- `.UpdateNow()`: Updates to current timestamp on modification

### Validation Integration

Field-level validation is integrated directly into the schema definition, providing clear and maintainable validation rules:

```go
dsl.ValidationRule().
    Entity("User").
    Field("username").
    Required(true).
    MinLength(3).
    MaxLength(50).
    Pattern("^[a-zA-Z0-9_]+$").
    Unique(true),
```

This approach ensures validation rules are co-located with the field definitions, improving maintainability and reducing the likelihood of inconsistencies.

### Extension Support

The framework supports PostgreSQL extensions through configuration, as seen in our use of PostGIS and pgvector:

```yaml
extensions:
  postgis: true
  pgvector: true
  timescaledb: false
```

The framework automatically includes the necessary CREATE EXTENSION statements in the generated migration files.

## Access Control System

### Role-Based Access Control

The access control system is one of the framework's strongest features. It allows for fine-grained, role-based permissions with entity and field-level specificity:

```go
// Owner role: Full permissions for their own user record
dsl.AccessRule().
    Role("owner").
    Entity("User").
    Condition("user.id = current_user_id").
    Permissions("create", "read", "update", "delete"),
```

The system supports multiple roles (owner, authenticated, public, custom roles) with hierarchical permissions. Conditions can be complex SQL expressions, allowing for sophisticated access patterns.

### Field-Level Permissions

Particularly impressive is the ability to restrict access to specific fields:

```go
// Public role: Limited read access to basic user profile information
dsl.AccessRule().
    Role("public").
    Entity("User").
    Condition("user.is_active = true").
    Fields("id", "username", "first_name", "last_name", "avatar_url", "bio").
    Permissions("read"),
```

This capability is essential for APIs that need to expose different data views to different user types.

### Complex Access Patterns

The framework supports complex access patterns through SQL conditions, as demonstrated in our blog ownership rules:

```go
// Blog owner role: Read, update, delete permissions for posts in their blogs
dsl.AccessRule().
    Role("blog_owner").
    Entity("Post").
    Condition("EXISTS (SELECT 1 FROM blogs WHERE blogs.id = post.blog_id AND blogs.owner_id = current_user_id)").
    Permissions("read", "update", "delete"),
```

This flexibility allows for implementing sophisticated business logic directly in the access control layer.

## Validation System

### Field-Level Validation

The validation system provides comprehensive field-level validation with built-in validators:

```go
// Username field validation
dsl.ValidationRule().
    Entity("User").
    Field("username").
    Required(true).
    MinLength(3).
    MaxLength(50).
    Pattern("^[a-zA-Z0-9_]+$").
    Unique(true),
```

Available validators include:

- Required field validation
- Length constraints (min/max)
- Pattern matching with regex
- Email format validation
- Slug format validation
- Enum value validation
- Uniqueness constraints

### Entity-Level Validation

More impressive is the support for entity-level validation that can reference multiple fields:

```go
// Entity validation: If status is published, published_at must not be null
dsl.ValidationRule().
    Entity("Post").
    Condition("status != 'published' OR published_at IS NOT NULL").
    Message("Published posts must have a published_at date"),
```

This capability allows for implementing complex business rules that span multiple fields.

### Cross-Entity Validation

The framework supports validation across entities through subqueries:

```go
// Entity validation: Author must have access to the blog
dsl.ValidationRule().
    Entity("Post").
    Condition("EXISTS (SELECT 1 FROM blogs WHERE blogs.id = blog_id AND (blogs.owner_id = author_id OR EXISTS (SELECT 1 FROM posts WHERE posts.blog_id = blogs.id AND posts.author_id = author_id)))").
    Message("Author must have access to the blog (either as owner or contributor)"),
```

This powerful feature enables implementing complex business rules that ensure data integrity across related entities.

## Code Generation Quality

### Database Schema Generation

The framework generates clean, standard SQL migration files:

```sql
CREATE TABLE IF NOT EXISTS users (
    id uuid NOT NULL,
    sub text NOT NULL UNIQUE,
    username text NOT NULL UNIQUE,
    first_name text NOT NULL,
    last_name text NOT NULL,
    avatar_url text NOT NULL,
    bio text NOT NULL,
    is_active boolean NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (id)
);
```

The generated schema follows PostgreSQL best practices:

- Appropriate data types for each field
- Proper constraint definitions
- Standard primary key patterns
- Sensible default values

### GraphQL Integration

The framework integrates with gqlgen to generate GraphQL schemas and resolvers. While the basic integration works well, there are opportunities for improvement in:

- Automatic relationship field generation
- More sophisticated query generation
- Better handling of pagination and filtering

### Type Safety

The generated Go code provides excellent type safety, with strongly-typed models that reflect the schema definitions. This reduces runtime errors and improves developer productivity through IDE support and compile-time checking.

## Performance Evaluation

### Query Performance

The generated queries are efficient and leverage PostgreSQL's capabilities effectively. The framework's use of parameterized queries and proper indexing recommendations ensures good performance characteristics.

### Access Control Overhead

The access control system adds some query complexity due to the conditional WHERE clauses, but this is a necessary trade-off for the security benefits. In our testing, the performance impact was minimal for properly indexed queries.

### Validation Performance

Validation is performed at the application level, which adds some overhead. However, the framework's use of compiled validation rules minimizes this impact. For high-volume scenarios, additional database-level constraints might be beneficial.

## Development Experience

### Tooling and Workflow

The development workflow is straightforward:

1. Define entities using the DSL
2. Implement access control rules
3. Add validation rules
4. Run code generation
5. Implement business logic in generated resolvers

The framework provides good tooling support, with clear error messages and helpful debugging information.

### Learning Curve

The learning curve is moderate for developers familiar with Go and database concepts. The DSL is intuitive but requires understanding of the framework's conventions and patterns.

### Documentation

The framework would benefit from more comprehensive documentation, particularly around:

- Complex relationship modeling
- Advanced access control patterns
- Performance optimization techniques
- Deployment and operational considerations

## Security Assessment

### Access Control Effectiveness

The access control system is robust and provides defense-in-depth through:

- Role-based permissions
- Field-level access control
- SQL-based conditions for complex rules
- Automatic enforcement at the framework level

### Input Validation

The validation system provides comprehensive protection against invalid data, with both field-level and entity-level validation rules.

### SQL Injection Prevention

The framework uses parameterized queries throughout, effectively preventing SQL injection vulnerabilities.

### Authentication Integration

The framework's integration with OIDC provides a solid foundation for authentication, though the implementation details could be better documented.

## Limitations and Areas for Improvement

### Relationship Modeling

The current approach to relationship modeling requires manual management of foreign keys. The framework would benefit from:

- Explicit relationship definitions in the DSL
- Automatic generation of relationship fields in GraphQL schemas
- Built-in handling of cascading operations

### Migration Management

While the framework generates initial migrations, it lacks built-in support for schema evolution. Adding migration diffing and incremental migration generation would significantly improve the development experience.

### Testing Support

The framework would benefit from built-in testing utilities, particularly for:

- Access control rule testing
- Validation rule testing
- Schema generation testing

### Error Handling

Error handling could be more sophisticated, with better differentiation between validation errors, access control errors, and system errors.

## Comparison with Alternatives

### vs. Traditional ORMs

Compared to traditional ORMs like GORM, the ERM framework offers:

- Better type safety through code generation
- More sophisticated access control
- Cleaner separation of concerns
- Less runtime overhead

However, traditional ORMs provide:

- More mature ecosystems
- Better documentation
- More flexibility in complex queries

### vs. GraphQL-First Approaches

Compared to GraphQL-first approaches like Hasura, the ERM framework offers:

- More control over the generated code
- Better integration with Go applications
- More sophisticated validation rules

However, GraphQL-first approaches provide:

- Real-time capabilities out of the box
- More sophisticated query capabilities
- Better admin interfaces

### vs. Database-First Approaches

Compared to database-first approaches like Prisma, the ERM framework offers:

- Better integration with Go's type system
- More control over schema definition
- Better access control capabilities

However, database-first approaches provide:

- Better tooling for existing databases
- More sophisticated query builders
- Better performance optimization

## Conclusion and Future Outlook

### Summary of Findings

The ERM framework demonstrates significant potential for rapid development of secure, type-safe applications. Its strengths in access control, validation, and code generation make it particularly well-suited for applications with complex security requirements.

The framework's declarative approach provides excellent maintainability and clarity, while the code generation ensures type safety and performance. The access control system is particularly impressive, offering fine-grained control that would be difficult to implement manually.

### Recommended Use Cases

The ERM framework is particularly well-suited for:

- Applications with complex access control requirements
- Rapid prototyping and MVP development
- Applications where type safety is critical
- Teams with strong Go expertise
- Applications requiring sophisticated validation rules

### Future Development Recommendations

Based on our evaluation, we recommend the following areas for future development:

1. **Enhanced Relationship Modeling**: Add explicit relationship definitions to the DSL
2. **Migration Management**: Implement schema evolution and incremental migrations
3. **Testing Utilities**: Provide built-in testing support for all framework components
4. **Documentation**: Create comprehensive documentation with real-world examples
5. **Performance Optimization**: Add query optimization tools and recommendations
6. **Admin Interface**: Develop a web-based admin interface for schema management
7. **Real-time Capabilities**: Add support for real-time subscriptions and updates
8. **Plugin System**: Implement a plugin system for extending framework capabilities

### Final Assessment

The ERM framework represents a significant advancement in the Go ecosystem for data modeling and API generation. While it has some limitations, particularly in relationship modeling and migration management, its strengths in access control and validation make it a compelling choice for many applications.

With continued development and improvement in the identified areas, the ERM framework has the potential to become a leading solution for Go-based application development, particularly in scenarios where security and type safety are paramount concerns.

The framework's declarative approach aligns well with modern development practices, and its integration with the Go ecosystem provides a solid foundation for building robust, maintainable applications.
