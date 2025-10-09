package schema

import "github.com/deicod/erm/internal/orm/dsl"

type Tag struct{ dsl.Schema }

func (Tag) Fields() []dsl.Field {
	return []dsl.Field{
		dsl.UUIDv7("id").Primary(),
		dsl.String("name").Unique().NotEmpty(),
		dsl.String("color").Optional(),
		dsl.TimestampTZ("created_at").DefaultNow(),
		dsl.TimestampTZ("updated_at").UpdateNow(),
	}
}

func (Tag) Edges() []dsl.Edge {
	return []dsl.Edge{
		dsl.ManyToMany("posts", "Post").Inverse("tags"),
	}
}

func (Tag) Indexes() []dsl.Index {
	return []dsl.Index{
		dsl.Idx("tag_name_idx").On("name"),
		dsl.Idx("tag_color_idx").On("color"),
		dsl.Idx("tag_created_idx").On("created_at"),
	}
}
