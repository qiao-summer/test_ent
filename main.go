package main

import (
	"context"
	"entdemo/ent"
	"entdemo/ent/role"
	"entdemo/ent/rolemenu"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	// 1. 初始化 SQLite 客户端 (内存模式，方便测试)
	client, err := ent.Open("sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	if err != nil {
		log.Fatalf("failed opening connection to sqlite: %v", err)
	}
	defer client.Close()

	ctx := context.Background()

	// 2. 自动迁移 (创建表结构)
	if err := client.Schema.Create(ctx); err != nil {
		log.Fatalf("failed creating schema resources: %v", err)
	}

	// 3. 准备数据：创建 Role 和 Menu
	// 注意：我们先不关联，因为中间表有额外字段，需要单独创建
	adminRole, err := client.Role.Create().
		SetName("Admin").
		SetTenantID(1). // Role 自己的 tenant_id
		Save(ctx)
	if err != nil {
		log.Fatalf("failed creating role: %v", err)
	}
	fmt.Printf("✅ Created Role: %s (ID: %d)\n", adminRole.Name, adminRole.ID)

	dashboardMenu, err := client.Menu.Create().
		SetName("Dashboard").
		Save(ctx)
	if err != nil {
		log.Fatalf("failed creating menu: %v", err)
	}
	fmt.Printf("✅ Created Menu: %s (ID: %d)\n", dashboardMenu.Name, dashboardMenu.ID)

	// 4. 关键步骤：创建中间表记录 (RoleMenu)
	// 这里我们显式指定 role_id, menu_id 和额外的 tenant_id
	tenantID := uint8(100) // 假设这是中间表的租户ID
	rm, err := client.RoleMenu.Create().
		SetRoleID(adminRole.ID).
		SetMenuID(dashboardMenu.ID).
		SetTenantID(tenantID).
		Save(ctx)
	if err != nil {
		log.Fatalf("failed creating role-menu link: %v", err)
	}
	fmt.Printf("✅ Linked Role & Menu with TenantID: %d\n", rm.TenantID)

	// 5. 查询验证 1: 从 Role 查 Menus (通过 Edge Schema 自动关联)
	// 虽然我们是手动插入的中间表，但 ent 的查询依然流畅
	queryMenus, err := adminRole.QueryMenus().All(ctx)
	if err != nil {
		log.Fatalf("failed querying menus: %v", err)
	}
	fmt.Printf("\n🔍 Querying Menus for Role 'Admin':\n")
	for _, m := range queryMenus {
		fmt.Printf("  - Found Menu: %s (ID: %d)\n", m.Name, m.ID)
	}

	// 6. 查询验证 2: 查询中间表详情 (获取 tenant_id)
	// 如果业务需要知道这个关系属于哪个 tenant，需要直接查中间表边
	roleMenus, err := adminRole.QueryRoleMenus().
		Where(rolemenu.TenantIDEQ(tenantID)). // 甚至可以加过滤条件
		All(ctx)
	if err != nil {
		log.Fatalf("failed querying role_menus: %v", err)
	}

	fmt.Printf("\n🔍 Querying Edge Details (RoleMenu):\n")
	for _, rm := range roleMenus {
		// 这里虽然拿到了 RoleMenu，但如果想知道对应的 Menu 名字，还需要 Eager Load
		// 让我们重新查一次带 Preload 的
		fullRM, _ := client.RoleMenu.Query().
			Where(rolemenu.ID(rm.ID)).
			WithMenu(). // 预加载 Menu 信息
			Only(ctx)
		
		fmt.Printf("  - Relationship ID: %d, TenantID: %d, Linked Menu: %s\n", 
			fullRM.ID, fullRM.TenantID, fullRM.Edges.Menu.Name)
	}

	// 7. 反向查询: 查拥有 "Dashboard" 菜单的角色
	roles, err := dashboardMenu.QueryRoles().
		Where(role.NameEQ("Admin")).
		All(ctx)
	if err != nil {
		log.Fatalf("failed reverse querying roles: %v", err)
	}
	fmt.Printf("\n🔍 Reverse Query (Who has 'Dashboard'?):\n")
	for _, r := range roles {
		fmt.Printf("  - Role: %s\n", r.Name)
	}

	// 8. 进阶：批量添加多个菜单 (Bulk Create)
	// 需求：给 Admin 角色再添加 3 个菜单 ("Settings", "Users", "Logs")，且 tenant_id=100
	fmt.Printf("\n🚀 Bulk Inserting 3 new menus...\n")
	
	// 8.1 先创建这 3 个菜单
	newMenuNames := []string{"Settings", "Users", "Logs"}
	var newMenus []*ent.Menu
	for _, name := range newMenuNames {
		m, _ := client.Menu.Create().SetName(name).Save(ctx)
		newMenus = append(newMenus, m)
	}

	// 8.2 批量构建中间表记录
	bulk := make([]*ent.RoleMenuCreate, len(newMenus))
	for i, m := range newMenus {
		bulk[i] = client.RoleMenu.Create().
			SetRoleID(adminRole.ID).   // 同一个角色
			SetMenuID(m.ID).           // 不同的菜单
			SetTenantID(tenantID)      // 必须带上 tenant_id
	}

	// 8.3 执行批量插入
	// Save 返回插入的记录列表
	insertedLinks, err := client.RoleMenu.CreateBulk(bulk...).Save(ctx)
	if err != nil {
		log.Fatalf("failed bulk creating role menus: %v", err)
	}
	fmt.Printf("✅ Successfully bulk added %d menus to Role 'Admin'\n", len(insertedLinks))

	// 8.4 再次验证
	finalCount, _ := adminRole.QueryMenus().Count(ctx)
	fmt.Printf("📊 Final Menu Count for Admin: %d (Expected: 1 old + 3 new = 4)\n", finalCount)

	// 9. 进阶：智能更新 (Sync) - 将菜单从 {Settings, Users, Logs} 变更为 {Users, Logs, Dashboard}
	// 预期行为：删除 Settings (Diff Delete), 保留 Users/Logs (Keep), 添加 Dashboard (Diff Insert)
	// 注意：Dashboard ID 之前是 dashboardMenu.ID
	targetMenuIDs := []uint64{newMenus[1].ID, newMenus[2].ID, dashboardMenu.ID} // Users, Logs, Dashboard
	
	fmt.Printf("\n🔄 Syncing Menus (Diff Update)...\n")
	if err := SyncRoleMenus(ctx, client, adminRole.ID, tenantID, targetMenuIDs); err != nil {
		log.Fatalf("failed syncing menus: %v", err)
	}
	
	finalSyncCount, _ := adminRole.QueryMenus().Count(ctx)
	fmt.Printf("✅ Sync Complete. Final Count: %d. (Should be 3)\n", finalSyncCount)
}

// SyncRoleMenus 智能同步角色的菜单（差量更新）
// 它会计算当前租户下，该角色已有的菜单和目标菜单的差异，只执行必要的增删操作
func SyncRoleMenus(ctx context.Context, client *ent.Client, roleID uint64, tenantID uint8, targetMenuIDs []uint64) error {
	// 开启事务，确保原子性
	tx, err := client.Tx(ctx)
	if err != nil {
		return err
	}
	
	// 1. 获取当前该角色在特定租户下的所有菜单ID
	existingIDs, err := tx.RoleMenu.Query().
		Where(
			rolemenu.RoleID(roleID),
			rolemenu.TenantID(tenantID), // 关键：只查当前租户的！
		).
		QueryMenu().
		IDs(ctx)
	if err != nil {
		return rollback(tx, err)
	}

	// 2. 计算差异
	existingMap := make(map[uint64]bool)
	for _, id := range existingIDs {
		existingMap[id] = true
	}

	targetMap := make(map[uint64]bool)
	for _, id := range targetMenuIDs {
		targetMap[id] = true
	}

	// 找出需要删除的 (在 existing 中，但不在 target 中)
	var toDelete []uint64
	for id := range existingMap {
		if !targetMap[id] {
			toDelete = append(toDelete, id)
		}
	}

	// 找出需要新增的 (在 target 中，但不在 existing 中)
	var toAdd []uint64
	for id := range targetMap {
		if !existingMap[id] {
			toAdd = append(toAdd, id)
		}
	}

	fmt.Printf("   -> Plan: Delete %d links, Add %d links, Keep %d links\n", 
		len(toDelete), len(toAdd), len(existingIDs)-len(toDelete))

	// 3. 执行删除
	if len(toDelete) > 0 {
		_, err := tx.RoleMenu.Delete().
			Where(
				rolemenu.RoleID(roleID),
				rolemenu.TenantID(tenantID),
				rolemenu.MenuIDIn(toDelete...),
			).
			Exec(ctx)
		if err != nil {
			return rollback(tx, err)
		}
	}

	// 4. 执行新增
	if len(toAdd) > 0 {
		bulk := make([]*ent.RoleMenuCreate, len(toAdd))
		for i, id := range toAdd {
			bulk[i] = tx.RoleMenu.Create().
				SetRoleID(roleID).
				SetMenuID(id).
				SetTenantID(tenantID)
		}
		if _, err := tx.RoleMenu.CreateBulk(bulk...).Save(ctx); err != nil {
			return rollback(tx, err)
		}
	}

	return tx.Commit()
}

func rollback(tx *ent.Tx, err error) error {
	if rerr := tx.Rollback(); rerr != nil {
		err = fmt.Errorf("%w: %v", err, rerr)
	}
	return err
}
