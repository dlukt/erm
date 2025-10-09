package schema

import "github.com/deicod/erm/internal/orm/dsl"

type BlogRole struct{ dsl.Schema }

func (BlogRole) Fields() []dsl.Field {
	return []dsl.Field{
		dsl.UUIDv7("id").Primary(),
		dsl.UUIDv7("user_id").NotEmpty(),
		dsl.UUIDv7("blog_id").NotEmpty(),
		dsl.String("role").NotEmpty(),
		dsl.TimestampTZ("created_at").DefaultNow(),
		dsl.TimestampTZ("updated_at").DefaultNow().UpdateNow(),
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
