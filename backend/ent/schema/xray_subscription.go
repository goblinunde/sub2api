package schema

import (
	"github.com/Wei-Shaw/sub2api/ent/schema/mixins"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type XraySubscription struct {
	ent.Schema
}

func (XraySubscription) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "xray_subscriptions"},
	}
}

func (XraySubscription) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixins.TimeMixin{},
	}
}

func (XraySubscription) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").
			MaxLen(100).
			NotEmpty(),
		field.String("url").
			SchemaType(map[string]string{dialect.Postgres: "text"}).
			NotEmpty().
			Unique(),
		field.Bool("enabled").
			Default(true),
		field.String("user_agent").
			MaxLen(255).
			Default(""),
		field.Int("refresh_interval_minutes").
			Default(60),
		field.Time("last_sync_at").
			Optional().
			Nillable().
			SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
		field.String("last_sync_status").
			MaxLen(20).
			Default("never"),
		field.String("last_error").
			Optional().
			Nillable().
			SchemaType(map[string]string{dialect.Postgres: "text"}),
	}
}

func (XraySubscription) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("nodes", XrayNode.Type),
	}
}

func (XraySubscription) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("enabled"),
		index.Fields("last_sync_status"),
	}
}
