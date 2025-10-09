package schema

import "github.com/deicod/erm/internal/orm/dsl"

type Blog struct{ dsl.Schema }

func (Blog) Fields() []dsl.Field {
	return []dsl.Field{
		dsl.UUIDv7("id").Primary(),
		dsl.String("name").NotEmpty(),
		dsl.Text("description").Optional(),
		dsl.String("slug").Unique().NotEmpty(),
		dsl.UUIDv7("owner_id").NotEmpty(),
		dsl.TimestampTZ("created_at").DefaultNow(),
		dsl.TimestampTZ("updated_at").DefaultNow().UpdateNow(),
	}
}

func (Blog) Edges() []dsl.Edge {
	return []dsl.Edge{
		dsl.ToOne("owner", "User"),
		dsl.ToMany("posts", "Post"),
		dsl.ToMany("blog_roles", "BlogRole"),
	}
}

func (Blog) Indexes() []dsl.Index {
	return []dsl.Index{
		dsl.Idx("blog_slug_idx").On("slug"),
		dsl.Idx("blog_name_idx").On("name"),
		dsl.Idx("blog_owner_idx").On("owner_id"),
		dsl.Idx("blog_created_idx").On("created_at"),
		dsl.Idx("blog_owner_created_idx").On("owner_id", "created_at"),
	}
}
