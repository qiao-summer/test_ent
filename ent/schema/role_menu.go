package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// RoleMenu holds the schema definition for the RoleMenu entity.
type RoleMenu struct {
	ent.Schema
}

// Fields of the RoleMenu.
func (RoleMenu) Fields() []ent.Field {
	return []ent.Field{
		field.Uint64("id").
			Comment("ID | 主键id"),
		field.Uint8("tenant_id").
			Comment("tenant | 租户id"),
		field.Uint64("role_id").
			Comment("Role ID | 角色ID"),
		field.Uint64("menu_id").
			Comment("Menu ID | 菜单ID"),
	}
}

// Edges of the RoleMenu.
func (RoleMenu) Edges() []ent.Edge {
	return []ent.Edge{
		// 边关系：RoleMenu 属于 Role
		edge.To("role", Role.Type).
			Unique().
			Required().
			Field("role_id"),

		// 边关系：RoleMenu 属于 Menu
		edge.To("menu", Menu.Type).
			Unique().
			Required().
			Field("menu_id"),
	}
}

// Indexes of the RoleMenu.
func (RoleMenu) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("role_id", "menu_id").
			Unique(),
	}
}
