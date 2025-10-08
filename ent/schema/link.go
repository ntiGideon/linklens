package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"errors"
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
			NotEmpty().
			MaxLen(100),
		field.String("url").
			NotEmpty().
			Validate(func(s string) error {
				// Basic URL validation
				if len(s) == 0 {
					return errors.New("URL cannot be empty")
				}
				return nil
			}),
		field.String("description").
			Optional().
			MaxLen(200),
		field.String("icon").
			Optional().
			MaxLen(50),
		field.Int("order").
			Default(0),
		field.Int("click_count").
			Default(0),
		field.Enum("status").
			Values("active", "inactive", "archived").
			Default("active"),
		field.Time("created_at").
			Default(time.Now),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// Edges of the Link.
func (Link) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("links").
			Unique().
			Required(),
		edge.From("profile", Profile.Type).
			Ref("links").
			Unique(),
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
