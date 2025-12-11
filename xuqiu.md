# 角色和菜单对应关系ent

## 表介绍
- role: 角色表
  - id: 主键
  - name: 角色名
  - tenant_id: 租户id
- menu: 菜单表
  - id: 主键
  - name: 菜单名
- role_menu: 角色菜单中间表
  - id: 主键
  - tenant_id: 租户id
  - role_id: 角色id
  - menu_id: 菜单id

## 对应关系
role表id 多对多 role_menu表role_id
menu表id 多对多 role_menu表menu_id

一个角色可以在不同租户下拥有相同菜单
不同角色可以在相同租户下拥有同样菜单

## 职责
- 熟读ent官方文档不限于当前页面 https://entgo.io/zh/docs/schema-edges#edge-schema
- 帮我讲解并调整ent schema,尤其是edge关系
