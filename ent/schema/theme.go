package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

// Theme holds the schema definition for the Theme entity.
type Theme struct {
	ent.Schema
}

// Fields of the Theme.
func (Theme) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").
			Unique().
			NotEmpty(),
		field.String("description").
			Optional(),
		field.String("background_color").
			Default("#ffffff"),
		field.String("text_color").
			Default("#000000"),
		field.String("button_color").
			Default("#007bff"),
		field.String("button_text_color").
			Default("#ffffff"),
		field.Bool("premium").
			Default(false),
		field.Bool("is_default").
			Default(false),
	}
}

// Edges of the Theme.
func (Theme) Edges() []ent.Edge {
	return nil
}
