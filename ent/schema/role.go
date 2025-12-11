package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// Role holds the schema definition for the Role entity.
type Role struct {
	ent.Schema
}

// Fields of the Role.
func (Role) Fields() []ent.Field {
	return []ent.Field{
		field.Uint64("id").
			Comment("ID | 主键id"),
		field.String("name").
			Comment("Role name | 角色名"),
		field.Uint8("tenant_id").
			Comment("tenant | 租户id"),
	}
}

// Edges of the Role.
func (Role) Edges() []ent.Edge {
	return []ent.Edge{
		// 虚拟边：直接访问菜单数组 (通过中间表)
		edge.From("menus", Menu.Type).
			Ref("roles").
			Through("role_menus", RoleMenu.Type),
	}
}
