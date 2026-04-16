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

type XrayInstance struct {
	ent.Schema
}

func (XrayInstance) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "xray_instances"},
	}
}

func (XrayInstance) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixins.TimeMixin{},
	}
}

func (XrayInstance) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("node_id"),
		field.String("name").
			MaxLen(100).
			NotEmpty(),
		field.Bool("enabled").
			Default(true),
		field.Bool("is_default").
			Default(false),
		field.String("listen_host").
			MaxLen(255).
			Default("127.0.0.1"),
		field.Int("listen_port"),
		field.String("inbound_type").
			MaxLen(20).
			Default("socks5"),
		field.String("status").
			MaxLen(20).
			Default("stopped"),
		field.Int("pid").
			Optional().
			Nillable(),
		field.String("config_path").
			Optional().
			Nillable().
			SchemaType(map[string]string{dialect.Postgres: "text"}),
		field.String("log_path").
			Optional().
			Nillable().
			SchemaType(map[string]string{dialect.Postgres: "text"}),
		field.Time("last_started_at").
			Optional().
			Nillable().
			SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
		field.Time("last_stopped_at").
			Optional().
			Nillable().
			SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
		field.String("last_error").
			Optional().
			Nillable().
			SchemaType(map[string]string{dialect.Postgres: "text"}),
		field.Bool("auto_start").
			Default(false),
	}
}

func (XrayInstance) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("node", XrayNode.Type).
			Ref("instances").
			Field("node_id").
			Unique().
			Required(),
		edge.To("accounts", Account.Type),
	}
}

func (XrayInstance) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("node_id"),
		index.Fields("status"),
		index.Fields("is_default"),
		index.Fields("listen_host", "listen_port").Unique(),
	}
}
