package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"time"
)

// Link holds the schema definition for the Link entity.
type Link struct {
	ent.Schema
}

// Fields of the Link.
func (Link) Fields() []ent.Field {
	return []ent.Field{
		field.String("title").
			NotEmpty(),
		field.String("url").
			NotEmpty(),
		field.String("icon").
			Optional(),
		field.Int("order").
			Default(0),
		field.Int("clicks_count").
			Default(0),
		field.Time("created_at").
			Default(time.Now),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
		field.Enum("status").
			Values("active", "inactive", "archived").
			Default("active"),
	}
}

// Edges of the Link.
func (Link) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("profile", Profile.Type).
			Ref("links").
			Unique().
			Required(),
		edge.From("user", User.Type).
			Ref("links").
			Unique().
			Required(),
		edge.To("clicks", Click.Type),
	}
}

// Indexes of the Link.
func (Link) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("order"),
		index.Fields("status"),
	}
}
