package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// Menu holds the schema definition for the Menu entity.
type Menu struct {
	ent.Schema
}

// Fields of the Menu.
func (Menu) Fields() []ent.Field {
	return []ent.Field{
		field.Uint64("id").
			Comment("ID | 主键id"),
		field.String("name").
			Comment("Menu name | 菜单名"),
	}
}

// Edges of the Menu.
func (Menu) Edges() []ent.Edge {
	return []ent.Edge{
		// 虚拟边：Menu 被 Role 拥有 (反向关系)
		edge.From("roles", Role.Type).
			Ref("menus").
			Through("role_menus", RoleMenu.Type),
	}
}
