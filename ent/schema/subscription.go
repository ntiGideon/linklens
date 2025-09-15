package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"time"
)

// Subscription holds the schema definition for the Subscription entity.
type Subscription struct {
	ent.Schema
}

// Fields of the Subscription.
func (Subscription) Fields() []ent.Field {
	return []ent.Field{
		field.String("stripe_subscription_id").
			Optional(),
		field.Enum("plan").
			Values("free", "basic", "pro", "enterprise").
			Default("free"),
		field.Time("current_period_start").
			Default(time.Now),
		field.Time("current_period_end").
			Default(time.Now().AddDate(0, 1, 0)), // Default to 1 month from now
		field.Bool("cancel_at_period_end").
			Default(false),
		field.Time("canceled_at").
			Optional(),
		field.Time("ended_at").
			Optional(),
		field.String("status").
			Default("active"),
	}
}

// Edges of the Subscription.
func (Subscription) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("subscription").
			Unique().
			Required(),
	}
}
