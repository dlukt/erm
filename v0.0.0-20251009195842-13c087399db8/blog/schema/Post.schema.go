package schema

import "github.com/deicod/erm/internal/orm/dsl"

type Post struct{ dsl.Schema }

func (Post) Fields() []dsl.Field {
	return []dsl.Field{
		dsl.UUIDv7("id").Primary(),
		dsl.String("title").NotEmpty(),
		dsl.String("slug").NotEmpty(),
		dsl.Text("content").NotEmpty(),
		dsl.Bool("published").DefaultNow(),
		dsl.UUIDv7("author_id").NotEmpty(),
		dsl.UUIDv7("blog_id").NotEmpty(),
		dsl.TimestampTZ("created_at").DefaultNow(),
		dsl.TimestampTZ("updated_at").DefaultNow().UpdateNow(),
		dsl.TimestampTZ("published_at").Optional(),
		dsl.TimestampTZ("deleted_at").Optional(),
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
		dsl.Idx("post_created_idx").On("created_at"),
		dsl.Idx("post_blog_published_published_at_idx").On("blog_id", "published", "published_at"),
		dsl.Idx("post_author_published_published_at_idx").On("author_id", "published", "published_at"),
		dsl.Idx("post_deleted_idx").On("deleted_at"),
	}
}
