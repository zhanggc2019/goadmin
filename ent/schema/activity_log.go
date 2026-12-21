package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/rs/xid"
)

// ActivityLog keeps its actor snapshot even when the account is deleted.
type ActivityLog struct{ ent.Schema }

func (ActivityLog) Fields() []ent.Field {
	return []ent.Field{
		field.String("id").DefaultFunc(func() string { return xid.New().String() }).Immutable(),
		field.Time("occurred_at").Default(time.Now).Immutable(),
		field.String("day").MaxLen(10).Immutable().Comment("UTC date for cross-database aggregation"),
		field.String("actor_id").MaxLen(64).Immutable(),
		field.String("actor_name").MaxLen(255).Immutable(),
		field.String("source").MaxLen(12).Default("api").Immutable(),
		field.String("method").MaxLen(16).Immutable(),
		field.String("route").MaxLen(255).Immutable(),
		field.String("target_id").MaxLen(64).Immutable(),
		field.String("ip").MaxLen(45).Immutable(),
		field.Int("status").Immutable(),
		field.Int64("duration_ms").NonNegative().Immutable(),
		field.Bool("audit").Immutable(),
	}
}

func (ActivityLog) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("occurred_at", "id"),
		index.Fields("audit", "occurred_at"),
		index.Fields("actor_id", "occurred_at"),
		index.Fields("day", "audit", "status"),
	}
}
