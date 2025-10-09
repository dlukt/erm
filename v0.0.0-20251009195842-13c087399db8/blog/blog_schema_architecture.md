# Blog Platform Schema Architecture Design

## Overview

This document presents a comprehensive schema design for a blogging platform using the erm framework. The design addresses all requirements including user management with OIDC integration, blog management, content creation, commenting system, and role-based access control.

## Entity Relationship Diagram

```mermaid
erDiagram
    User ||--o{ Blog : owns
    User ||--o{ Post : authors
    User ||--o{ Comment : writes
    User }o--o{ Blog : contributes
    Blog ||--o{ Post : contains
    Post ||--o{ Comment : has
    Comment ||--o{ Comment : replies_to
    Post }o--o{ Tag : tagged_with
    Blog ||--o{ BlogRole : has
    User ||--o{ BlogRole : assigned
    
    User {
        uuid id PK
        string sub UK
        string email UK
        string username UK
        string displayName
        string avatar
        text bio
        timestamptz createdAt
        timestamptz updatedAt
    }
    
    Blog {
        uuid id PK
        string name
        text description
        string slug UK
        uuid ownerId FK
        timestamptz createdAt
        timestamptz updatedAt
    }
    
    Post {
        uuid id PK
        string title
        string slug UK
        text content
        boolean published
        uuid authorId FK
        uuid blogId FK
        timestamptz createdAt
        timestamptz updatedAt
        timestamptz publishedAt
        timestamptz deletedAt
    }
    
    Comment {
        uuid id PK
        text content
        uuid authorId FK
        uuid postId FK
        uuid parentCommentId FK
        timestamptz createdAt
        timestamptz updatedAt
        timestamptz deletedAt
    }
    
    Tag {
        uuid id PK
        string name UK
        string color
        timestamptz createdAt
        timestamptz updatedAt
    }
    
    BlogRole {
        uuid id PK
        uuid userId FK
        uuid blogId FK
        enum role
        timestamptz createdAt
        timestamptz updatedAt
    }
```

## Entity Designs

### 1. User Entity

#### Purpose
Manages user accounts with OIDC integration and profile information.

#### Fields
- `id` (UUIDv7, Primary Key): Unique identifier for the user
- `sub` (String, Unique): Subject identifier from OIDC provider
- `email` (String, Unique): User's email address
- `username` (String, Unique): Unique username for display and URLs
- `displayName` (String, Optional): Display name for the user
- `avatar` (String, Optional): URL to user's avatar image
- `bio` (Text, Optional): User biography/description
- `createdAt` (TimestampTZ): Account creation timestamp
- `updatedAt` (TimestampTZ): Last update timestamp

#### Relationships
- One-to-Many: Owns Blogs (as owner)
- One-to-Many: Authors Posts
- One-to-Many: Writes Comments
- Many-to-Many: Contributes to Blogs (via BlogRole)

#### Access Control
- Users can only update their own profile
- All users can read public profile information
- OIDC integration ensures authentication

#### Indexes
- Unique index on `sub` for OIDC lookups
- Unique index on `email` for email-based lookups
- Unique index on `username` for username-based lookups
- Index on `createdAt` for user registration analytics

#### Schema Implementation
```go
type User struct{ dsl.Schema }

func (User) Fields() []dsl.Field {
    return []dsl.Field{
        dsl.UUIDv7("id").Primary(),
        dsl.String("sub").Unique().NotEmpty().Comment("OIDC subject identifier"),
        dsl.String("email").Unique().NotEmpty(),
        dsl.String("username").Unique().NotEmpty(),
        dsl.String("display_name").Optional(),
        dsl.String("avatar").Optional(),
        dsl.Text("bio").Optional(),
        dsl.TimestampTZ("created_at").DefaultNow(),
        dsl.TimestampTZ("updated_at").UpdateNow(),
    }
}

func (User) Edges() []dsl.Edge {
    return []dsl.Edge{
        dsl.ToMany("owned_blogs", "Blog").Inverse("owner"),
        dsl.ToMany("posts", "Post").Inverse("author"),
        dsl.ToMany("comments", "Comment").Inverse("author"),
        dsl.ToMany("blog_roles", "BlogRole").Inverse("user"),
    }
}

func (User) Indexes() []dsl.Index {
    return []dsl.Index{
        dsl.Idx("user_sub_idx").On("sub"),
        dsl.Idx("user_email_idx").On("email"),
        dsl.Idx("user_username_idx").On("username"),
        dsl.Idx("user_created_idx").On("created_at"),
    }
}
```

### 2. Blog Entity

#### Purpose
Represents individual blogs that contain posts and have contributors.

#### Fields
- `id` (UUIDv7, Primary Key): Unique identifier for the blog
- `name` (String): Blog name/title
- `description` (Text): Blog description
- `slug` (String, Unique): URL-friendly identifier for the blog
- `ownerId` (UUID, Foreign Key): Reference to the owner user
- `createdAt` (TimestampTZ): Blog creation timestamp
- `updatedAt` (TimestampTZ): Last update timestamp

#### Relationships
- Many-to-One: Owned by User (owner)
- One-to-Many: Contains Posts
- Many-to-Many: Has Contributors (Users via BlogRole)

#### Access Control
- Only owners can create/update/delete blogs
- Only owners can add/remove contributors
- Contributors can create posts based on their role

#### Indexes
- Unique index on `slug` for URL-based lookups
- Index on `ownerId` for owner-based queries
- Index on `createdAt` for blog creation analytics
- Index on `name` for search functionality

#### Schema Implementation
```go
type Blog struct{ dsl.Schema }

func (Blog) Fields() []dsl.Field {
    return []dsl.Field{
        dsl.UUIDv7("id").Primary(),
        dsl.String("name").NotEmpty(),
        dsl.Text("description").Optional(),
        dsl.String("slug").Unique().NotEmpty(),
        dsl.UUIDv7("owner_id").NotEmpty().Comment("Reference to User table"),
        dsl.TimestampTZ("created_at").DefaultNow(),
        dsl.TimestampTZ("updated_at").UpdateNow(),
    }
}

func (Blog) Edges() []dsl.Edge {
    return []dsl.Edge{
        dsl.ToOne("owner", "User").Inverse("owned_blogs"),
        dsl.ToMany("posts", "Post").Inverse("blog"),
        dsl.ToMany("blog_roles", "BlogRole").Inverse("blog"),
    }
}

func (Blog) Indexes() []dsl.Index {
    return []dsl.Index{
        dsl.Idx("blog_slug_idx").On("slug"),
        dsl.Idx("blog_owner_idx").On("owner_id"),
        dsl.Idx("blog_created_idx").On("created_at"),
        dsl.Idx("blog_name_idx").On("name"),
    }
}
```

### 3. Post Entity

#### Purpose
Represents blog posts with content management and publishing capabilities.

#### Fields
- `id` (UUIDv7, Primary Key): Unique identifier for the post
- `title` (String): Post title
- `slug` (String, Unique within Blog): URL-friendly identifier
- `content` (Text): Post content (markdown, HTML, etc.)
- `published` (Boolean): Publication status
- `authorId` (UUID, Foreign Key): Reference to the author user
- `blogId` (UUID, Foreign Key): Reference to the containing blog
- `createdAt` (TimestampTZ): Post creation timestamp
- `updatedAt` (TimestampTZ): Last update timestamp
- `publishedAt` (TimestampTZ, Optional): Publication timestamp
- `deletedAt` (TimestampTZ, Optional): Soft delete timestamp

#### Relationships
- Many-to-One: Authored by User
- Many-to-One: Belongs to Blog
- One-to-Many: Has Comments
- Many-to-Many: Tagged with Tags

#### Access Control
- Authors can create/update their own posts
- Blog owners can manage all posts in their blog
- All users can read published posts
- Contributors can create posts based on their role

#### Indexes
- Unique composite index on (blogId, slug) for URL-based lookups within blogs
- Index on `authorId` for author-based queries
- Index on `blogId` for blog-based queries
- Index on `published` and `publishedAt` for published content queries
- Conditional index on `publishedAt` where `published = true` for performance
- Index on `deletedAt` for soft delete filtering
- Index on `createdAt` for chronological ordering

#### Schema Implementation
```go
type Post struct{ dsl.Schema }

func (Post) Fields() []dsl.Field {
    return []dsl.Field{
        dsl.UUIDv7("id").Primary(),
        dsl.String("title").NotEmpty(),
        dsl.String("slug").NotEmpty().Comment("Unique within blog"),
        dsl.Text("content").NotEmpty(),
        dsl.Bool("published").Default(false),
        dsl.UUIDv7("author_id").NotEmpty().Comment("Reference to User table"),
        dsl.UUIDv7("blog_id").NotEmpty().Comment("Reference to Blog table"),
        dsl.TimestampTZ("created_at").DefaultNow(),
        dsl.TimestampTZ("updated_at").UpdateNow(),
        dsl.TimestampTZ("published_at").Optional(),
        dsl.TimestampTZ("deleted_at").Optional().Comment("Soft delete timestamp"),
    }
}

func (Post) Edges() []dsl.Edge {
    return []dsl.Edge{
        dsl.ToOne("author", "User").Inverse("posts"),
        dsl.ToOne("blog", "Blog").Inverse("posts"),
        dsl.ToMany("comments", "Comment").Inverse("post"),
        dsl.ManyToMany("tags", "Tag"),
    }
}

func (Post) Indexes() []dsl.Index {
    return []dsl.Index{
        dsl.Idx("post_blog_slug_idx").On("blog_id", "slug").Unique(),
        dsl.Idx("post_author_idx").On("author_id"),
        dsl.Idx("post_blog_idx").On("blog_id"),
        dsl.Idx("post_published_idx").On("published"),
        dsl.Idx("post_published_at_idx").On("published_at").WhereClause("published = true"),
        dsl.Idx("post_deleted_idx").On("deleted_at"),
        dsl.Idx("post_created_idx").On("created_at"),
    }
}
```

### 4. Comment Entity

#### Purpose
Manages comments on posts with support for nested replies.

#### Fields
- `id` (UUIDv7, Primary Key): Unique identifier for the comment
- `content` (Text): Comment content
- `authorId` (UUID, Foreign Key): Reference to the author user
- `postId` (UUID, Foreign Key): Reference to the post
- `parentCommentId` (UUID, Foreign Key, Optional): Reference to parent comment for nesting
- `createdAt` (TimestampTZ): Comment creation timestamp
- `updatedAt` (TimestampTZ): Last update timestamp
- `deletedAt` (TimestampTZ, Optional): Soft delete timestamp

#### Relationships
- Many-to-One: Written by User
- Many-to-One: Belongs to Post
- Many-to-One: Replies to Comment (self-reference)
- One-to-Many: Has Replies (self-reference)

#### Access Control
- Users can create comments on posts they can read
- Authors can edit/delete their own comments
- Post authors can delete any comment on their posts
- Blog owners can delete any comment on posts in their blog

#### Indexes
- Index on `postId` for post-based comment queries
- Index on `authorId` for author-based queries
- Index on `parentCommentId` for reply queries
- Index on `deletedAt` for soft delete filtering
- Index on `createdAt` for chronological ordering
- Composite index on (postId, createdAt) for post comment threads

#### Schema Implementation
```go
type Comment struct{ dsl.Schema }

func (Comment) Fields() []dsl.Field {
    return []dsl.Field{
        dsl.UUIDv7("id").Primary(),
        dsl.Text("content").NotEmpty(),
        dsl.UUIDv7("author_id").NotEmpty().Comment("Reference to User table"),
        dsl.UUIDv7("post_id").NotEmpty().Comment("Reference to Post table"),
        dsl.UUIDv7("parent_comment_id").Optional().Comment("Self-reference for nested comments"),
        dsl.TimestampTZ("created_at").DefaultNow(),
        dsl.TimestampTZ("updated_at").UpdateNow(),
        dsl.TimestampTZ("deleted_at").Optional().Comment("Soft delete timestamp"),
    }
}

func (Comment) Edges() []dsl.Edge {
    return []dsl.Edge{
        dsl.ToOne("author", "User").Inverse("comments"),
        dsl.ToOne("post", "Post").Inverse("comments"),
        dsl.ToOne("parent_comment", "Comment").Optional().Inverse("replies"),
        dsl.ToMany("replies", "Comment").Optional().Inverse("parent_comment"),
    }
}

func (Comment) Indexes() []dsl.Index {
    return []dsl.Index{
        dsl.Idx("comment_post_idx").On("post_id"),
        dsl.Idx("comment_author_idx").On("author_id"),
        dsl.Idx("comment_parent_idx").On("parent_comment_id"),
        dsl.Idx("comment_deleted_idx").On("deleted_at"),
        dsl.Idx("comment_created_idx").On("created_at"),
        dsl.Idx("comment_post_created_idx").On("post_id", "created_at"),
    }
}
```

### 5. Tag Entity

#### Purpose
Manages tags for categorizing and organizing posts.

#### Fields
- `id` (UUIDv7, Primary Key): Unique identifier for the tag
- `name` (String, Unique): Tag name
- `color` (String, Optional): Hex color code for display
- `createdAt` (TimestampTZ): Tag creation timestamp
- `updatedAt` (TimestampTZ): Last update timestamp

#### Relationships
- Many-to-Many: Associated with Posts

#### Access Control
- Read-only for all users
- Blog owners can create/edit tags for their blogs

#### Indexes
- Unique index on `name` for tag name lookups
- Index on `color` for color-based queries
- Index on `createdAt` for tag creation analytics

#### Schema Implementation
```go
type Tag struct{ dsl.Schema }

func (Tag) Fields() []dsl.Field {
    return []dsl.Field{
        dsl.UUIDv7("id").Primary(),
        dsl.String("name").Unique().NotEmpty(),
        dsl.String("color").Optional().Comment("Hex color code"),
        dsl.TimestampTZ("created_at").DefaultNow(),
        dsl.TimestampTZ("updated_at").UpdateNow(),
    }
}

func (Tag) Edges() []dsl.Edge {
    return []dsl.Edge{
        dsl.ManyToMany("posts", "Post"),
    }
}

func (Tag) Indexes() []dsl.Index {
    return []dsl.Index{
        dsl.Idx("tag_name_idx").On("name"),
        dsl.Idx("tag_color_idx").On("color"),
        dsl.Idx("tag_created_idx").On("created_at"),
    }
}
```

### 6. BlogRole Entity

#### Purpose
Manages role-based access control within blogs.

#### Fields
- `id` (UUIDv7, Primary Key): Unique identifier for the role assignment
- `userId` (UUID, Foreign Key): Reference to the user
- `blogId` (UUID, Foreign Key): Reference to the blog
- `role` (Enum): Role type (owner, editor, contributor, reader)
- `createdAt` (TimestampTZ): Role assignment timestamp
- `updatedAt` (TimestampTZ): Last update timestamp

#### Relationships
- Many-to-One: Assigned to User
- Many-to-One: Belongs to Blog

#### Role Definitions
- `owner`: Full control over the blog
- `editor`: Can create, edit, and publish posts
- `contributor`: Can create and edit own posts (draft only)
- `reader`: Can read published posts only

#### Access Control
- Only owners can manage roles
- Users can view their own roles

#### Indexes
- Composite unique index on (blogId, userId) for role lookups
- Index on `userId` for user-based role queries
- Index on `blogId` for blog-based role queries
- Index on `role` for role-based queries

#### Schema Implementation
```go
type BlogRole struct{ dsl.Schema }

func (BlogRole) Fields() []dsl.Field {
    return []dsl.Field{
        dsl.UUIDv7("id").Primary(),
        dsl.UUIDv7("user_id").NotEmpty().Comment("Reference to User table"),
        dsl.UUIDv7("blog_id").NotEmpty().Comment("Reference to Blog table"),
        dsl.Enum("role").Values("owner", "editor", "contributor", "reader").Default("reader"),
        dsl.TimestampTZ("created_at").DefaultNow(),
        dsl.TimestampTZ("updated_at").UpdateNow(),
    }
}

func (BlogRole) Edges() []dsl.Edge {
    return []dsl.Edge{
        dsl.ToOne("user", "User").Inverse("blog_roles"),
        dsl.ToOne("blog", "Blog").Inverse("blog_roles"),
    }
}

func (BlogRole) Indexes() []dsl.Index {
    return []dsl.Index{
        dsl.Idx("blog_role_blog_user_idx").On("blog_id", "user_id").Unique(),
        dsl.Idx("blog_role_user_idx").On("user_id"),
        dsl.Idx("blog_role_blog_idx").On("blog_id"),
        dsl.Idx("blog_role_type_idx").On("role"),
    }
}
```

## Access Control Design

### Permission Matrix

| Entity | Owner | Editor | Contributor | Reader | Public |
|--------|-------|--------|-------------|--------|--------|
| Blog | CRUD | R | R | R | R |
| Post (Own) | CRUD | CRUD | CR | R | R (if published) |
| Post (Others) | CRUD | CRUD | - | R | R (if published) |
| Comment (Own) | CRUD | CRUD | CRUD | CRUD | - |
| Comment (Others) | D | D | - | - | - |
| Tag | CRUD | CRUD | - | - | R |

### Access Control Implementation Strategy

1. **Authentication**: OIDC integration provides user authentication
2. **Authorization**: Role-based access control implemented at the application layer
3. **Resource Ownership**: Explicit ownership fields for entities
4. **Permission Checks**: Database queries filtered based on user permissions

## Soft Delete Implementation

### Approach
- Add `deleted_at` timestamp field to entities requiring soft delete
- Use `IS NULL` check to filter out deleted records
- Implement cleanup jobs for permanent deletion of old deleted records
- Add indexes on `deleted_at` fields for performance

### Entities with Soft Delete
- Post: To preserve content history and SEO
- Comment: To preserve discussion context

## Indexing Strategy

### Primary Indexes
1. **Unique Constraints**
   - User: sub, email, username
   - Blog: slug
   - Post: (blog_id, slug)
   - Tag: name

2. **Foreign Key Indexes**
   - All foreign key fields for join performance

3. **Query-Specific Indexes**
   - Post: published, published_at, deleted_at
   - Comment: post_id, author_id, parent_comment_id, deleted_at
   - BlogRole: blog_id, user_id, role

4. **Conditional Indexes**
   - Post: published_at where published = true
   - Additional performance indexes as needed

## Validation Rules and Constraints

### Field Validation
1. **Email Format**: Valid email format for user.email
2. **Username Format**: Alphanumeric with underscores/hyphens
3. **Slug Format**: URL-friendly characters only
4. **Required Fields**: Non-null constraints on required fields
5. **String Lengths**: Appropriate length limits for text fields

### Data Integrity
1. **Referential Integrity**: Foreign key constraints
2. **Unique Constraints**: Prevent duplicate data
3. **Check Constraints**: Boolean fields have valid values
4. **Cascade Rules**: Appropriate cascade delete rules

## Future Extensibility

### Planned Features
1. **Post Reactions**: Like/dislike functionality
   - New entity: PostReaction (user, post, type)
   - Indexes: (post_id, type), user_id

2. **Post Follows**: Follow posts for updates
   - New entity: PostFollow (user, post)
   - Indexes: user_id, post_id

3. **Blog Follows**: Follow blogs for updates
   - New entity: BlogFollow (user, blog)
   - Indexes: user_id, blog_id

4. **Draft Posts**: Extend post status with more states
   - Modify: post.status enum (draft, review, published, archived)

5. **Post Versions**: Version control for posts
   - New entity: PostVersion (post, content, version)
   - Indexes: post_id, version

6. **Media Management**: File attachments for posts
   - New entity: Media (post, url, type)
   - Indexes: post_id, type

### Schema Design Considerations
- All entities use UUIDv7 for distributed generation and sorting
- Timestamps for audit trails
- Soft delete for data preservation
- Flexible role system for complex permissions
- Comprehensive indexing for performance

## Performance Optimization

### Read Performance
1. **Pagination Support**: Cursor-based pagination via createdAt/id
2. **Index Coverage**: Covering indexes for common queries
3. **Conditional Indexes**: Smaller indexes for filtered data
4. **Denormalization**: Consider for read-heavy scenarios

### Write Performance
1. **Batch Operations**: Support for bulk inserts/updates
2. **Minimal Locking**: Appropriate isolation levels
3. **Asynchronous Operations**: Non-blocking updates where possible

### Caching Strategy
1. **Application Layer**: Cache frequently accessed entities
2. **Query Result Caching**: Cache expensive query results
3. **CDN Integration**: Cache static content and media

## Migration Strategy

### Sequence of Changes
1. Create new entities (Blog, BlogRole)
2. Add new fields to existing entities
3. Create new indexes
4. Migrate existing data
5. Update application logic
6. Remove deprecated fields/indexes

### Data Migration
1. User: Add sub field and migrate authentication
2. Post: Add blog relationship and migrate existing posts
3. Implement soft delete for posts and comments
4. Create default blog for existing posts

## Conclusion

This comprehensive schema design provides a solid foundation for a blogging platform with the following key benefits:

1. **Scalability**: UUIDv7 primary keys and horizontal scaling support
2. **Security**: OIDC integration and role-based access control
3. **Performance**: Comprehensive indexing and query optimization
4. **Flexibility**: Extensible design for future features
5. **Data Integrity**: Proper constraints and validation rules
6. **User Experience**: Support for nested comments, tagging, and draft posts

The design addresses all specified requirements while maintaining flexibility for future enhancements. The modular approach allows for incremental implementation and testing of each component.