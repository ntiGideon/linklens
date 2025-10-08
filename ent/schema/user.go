package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"entgo.io/ent/schema/mixin"
	"fmt"
	"net/mail"
	"regexp"
	"time"
)

// User holds the schema definition for the User entity.
type User struct {
	ent.Schema
}

// Fields of the User.
func (User) Fields() []ent.Field {
	return []ent.Field{
		field.String("email").
			Unique().
			NotEmpty().
			Validate(emailValidator),
		field.String("username").
			Unique().
			NotEmpty().
			Match(usernameRegex()).
			Optional(),
		field.String("password").
			Sensitive().
			Optional(),
		field.Bool("email_verified").
			Default(false),
		field.Bool("is_premium").
			Default(false),
		field.String("provider").Default("local"),
		field.String("provider_id").Optional(),
		field.Time("created_at").
			Default(time.Now),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
		field.Time("last_login").
			Optional(),
		field.Enum("state").Values("FRESH", "DELETED", "VERIFIED", "ACCEPTED", "PENDING", "EXPIRED").Default("FRESH").SchemaType(map[string]string{
			dialect.Postgres: "varchar",
		}),
	}
}

// Edges of the User.
func (User) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("profile", Profile.Type).
			Unique(),
		edge.To("links", Link.Type),
		edge.To("clicks", Click.Type),
		edge.To("subscription", Subscription.Type).
			Unique(),
	}
}

func (User) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("username"),
		index.Fields("email"),
		index.Fields("provider", "provider_id"),
	}
}

func (User) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.Time{},
	}
}

func usernameRegex() *regexp.Regexp {
	return regexp.MustCompile(`^[a-zA-Z0-9_]+$`)
}

func emailValidator(email string) error {
	if _, err := mail.ParseAddress(email); err != nil {
		return fmt.Errorf("invalid email format")
	}
	return nil
}
