package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// Profile holds the schema definition for the Profile entity.
type Profile struct {
	ent.Schema
}

// Fields of the Profile.
func (Profile) Fields() []ent.Field {
	return []ent.Field{
		field.String("display_name").
			Optional(),
		field.String("bio").
			Optional(),
		field.String("profile_picture").
			Optional(),
		field.String("theme").
			Default("default"),
		field.Bool("uses_custom_domain").
			Default(false),
		field.String("custom_domain").
			Optional().
			Unique(),
		field.String("website").
			Optional().
			Unique(),
		field.String("location").
			Optional().
			Unique(),
		field.Int("clicks_count").
			Default(0),
		field.Int("views").Default(0),
	}
}

// Edges of the Profile.
func (Profile) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("profile").
			Unique(),
		edge.To("links", Link.Type),
	}
}
