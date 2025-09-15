package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"time"
)

// Click holds the schema definition for the Click entity.
type Click struct {
	ent.Schema
}

// Fields of the Click.
func (Click) Fields() []ent.Field {
	return []ent.Field{
		field.Time("timestamp").
			Default(time.Now),
		field.String("ip_address").
			Optional(),
		field.String("user_agent").
			Optional(),
		field.String("referer").
			Optional(),
		field.String("country").
			Optional(),
		field.String("region").
			Optional(),
		field.String("city").
			Optional(),
	}
}

// Edges of the Click.
func (Click) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("link", Link.Type).
			Ref("clicks").
			Unique().
			Required(),
		edge.From("user", User.Type).
			Ref("clicks").
			Unique().
			Required(),
	}
}

// Indexes of the Click.
func (Click) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("timestamp"),
		index.Fields("country"),
	}
}
