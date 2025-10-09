package schema

import "github.com/deicod/erm/internal/orm/dsl"

type User struct{ dsl.Schema }

func (User) Fields() []dsl.Field {
	return []dsl.Field{
		dsl.UUIDv7("id").Primary(),
		dsl.String("sub").Unique().NotEmpty(),
		dsl.String("email").Unique().NotEmpty(),
		dsl.String("username").Unique().NotEmpty(),
		dsl.String("display_name").Optional(),
		dsl.String("avatar").Optional(),
		dsl.Text("bio").Optional(),
		dsl.TimestampTZ("created_at").DefaultNow(),
		dsl.TimestampTZ("updated_at").DefaultNow().UpdateNow(),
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
