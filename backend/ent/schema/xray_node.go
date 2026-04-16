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

type XrayNode struct {
	ent.Schema
}

func (XrayNode) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "xray_nodes"},
	}
}

func (XrayNode) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixins.TimeMixin{},
	}
}

func (XrayNode) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("subscription_id"),
		field.String("name").
			MaxLen(255).
			NotEmpty(),
		field.String("protocol").
			MaxLen(20).
			NotEmpty(),
		field.String("server").
			MaxLen(255).
			NotEmpty(),
		field.Int("server_port"),
		field.String("raw_link").
			SchemaType(map[string]string{dialect.Postgres: "text"}).
			NotEmpty(),
		field.String("node_hash").
			MaxLen(64).
			NotEmpty(),
		field.Bool("enabled").
			Default(true),
		field.Bool("tls_enabled").
			Default(false),
		field.String("network").
			MaxLen(30).
			Default("tcp"),
		field.String("security_mode").
			MaxLen(30).
			Default("none"),
		field.JSON("metadata_json", map[string]any{}).
			Default(func() map[string]any { return map[string]any{} }).
			SchemaType(map[string]string{dialect.Postgres: "jsonb"}),
	}
}

func (XrayNode) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("subscription", XraySubscription.Type).
			Ref("nodes").
			Field("subscription_id").
			Unique().
			Required(),
		edge.To("instances", XrayInstance.Type),
	}
}

func (XrayNode) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("subscription_id"),
		index.Fields("protocol"),
		index.Fields("enabled"),
		index.Fields("subscription_id", "node_hash").Unique(),
	}
}
