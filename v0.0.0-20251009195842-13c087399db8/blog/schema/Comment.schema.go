package schema

import "github.com/deicod/erm/internal/orm/dsl"

type Comment struct{ dsl.Schema }

func (Comment) Fields() []dsl.Field {
	return []dsl.Field{
		dsl.UUIDv7("id").Primary(),
		dsl.Text("content").NotEmpty(),
		dsl.UUIDv7("author_id").NotEmpty(),
		dsl.UUIDv7("post_id").NotEmpty(),
		dsl.UUIDv7("parent_comment_id").Optional(),
		dsl.TimestampTZ("created_at").DefaultNow(),
		dsl.TimestampTZ("updated_at").DefaultNow().UpdateNow(),
		dsl.TimestampTZ("deleted_at").Optional(),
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
		dsl.Idx("comment_created_idx").On("created_at"),
		dsl.Idx("comment_deleted_idx").On("deleted_at"),
		dsl.Idx("comment_post_created_idx").On("post_id", "created_at"),
		dsl.Idx("comment_post_parent_created_idx").On("post_id", "parent_comment_id", "created_at"),
		dsl.Idx("comment_active_idx").On("deleted_at").WhereClause("deleted_at IS NULL"),
	}
}
