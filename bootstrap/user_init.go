package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"shadmin/domain"
	"shadmin/internal/conf"
	"shadmin/internal/constants"
	"shadmin/internal/model"
	"shadmin/repository"
)

type seedMenu struct {
	key        string
	parentKey  string
	name       string
	sequence   int
	typ        string
	path       string
	icon       string
	permission string
	resources  []string
}

var activityMenu = seedMenu{key: "activity-log", parentKey: "system", name: "操作与审计", sequence: 8, typ: "menu", path: "/system/activity-logs", icon: "ShieldCheck", resources: []string{"GET:/api/v1/system/activity-logs", "GET:/api/v1/system/activity-logs/summary"}}

var defaultMenus = []seedMenu{
	{key: "dashboard", name: "仪表盘", typ: "menu", path: "/", icon: "Home"},
	{key: "system", name: "系统管理", typ: "menu", path: "/", icon: "Settings"},
	{key: "menu", parentKey: "system", name: "菜单管理", sequence: 1, typ: "menu", path: "/system/menu", icon: "Menu", resources: []string{"GET:/api/v1/system/menu", "GET:/api/v1/system/menu/tree"}},
	{key: "role", parentKey: "system", name: "角色管理", sequence: 2, typ: "menu", path: "/system/role", icon: "UserCheck", resources: []string{"GET:/api/v1/system/role"}},
	{key: "user", parentKey: "system", name: "用户管理", sequence: 3, typ: "menu", path: "/system/user", icon: "Users", resources: []string{"GET:/api/v1/system/user", "GET:/api/v1/system/user/:id/roles"}},
	{key: "department", parentKey: "system", name: "部门管理", sequence: 4, typ: "menu", path: "/system/departments", icon: "Building2", resources: []string{"GET:/api/v1/system/department/tree"}},
	{key: "api-resource", parentKey: "system", name: "API资源", sequence: 5, typ: "menu", path: "/system/api-resources", icon: "Code2", resources: []string{"GET:/api/v1/system/api-resources"}},
	{key: "login-log", parentKey: "system", name: "登录日志", sequence: 6, typ: "menu", path: "/system/login-logs", icon: "Layers3", resources: []string{"GET:/api/v1/system/login-logs"}},
	{key: "dict", parentKey: "system", name: "字典管理", sequence: 7, typ: "menu", path: "/system/dict", icon: "BookMarked", resources: []string{"GET:/api/v1/system/dict/types", "GET:/api/v1/system/dict/items", "GET:/api/v1/system/dict/types/code/:code/items"}},
	activityMenu,
}

// When upgrading a standard installation, add only the new menu to the
// administrator. Leave custom hierarchies and existing role assignments alone.
func addActivityMenu(ctx context.Context, client *gorm.DB) error {
	var count int64
	db := client.WithContext(ctx)
	if err := db.Model(&model.Menu{}).Where("path = ?", activityMenu.path).Count(&count).Error; err != nil || count > 0 {
		return err
	}
	var parent model.Menu
	err := db.Take(&parent, "path = ? AND name = ? AND type = ?", "/", "系统管理", "menu").Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	var admin model.Role
	err = db.Take(&admin, "name = ? AND is_system = ?", "admin", true).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	created, err := createSeedMenu(ctx, client, activityMenu, parent.ID)
	if err != nil {
		return err
	}
	return db.Create(&model.RoleMenu{RoleID: admin.ID, MenuID: created.ID}).Error
}

// viewerMenuKeys 限定 OAuth 用户可访问的只读菜单。
var viewerMenuKeys = map[string]struct{}{
	"dashboard":    {},
	"system":       {},
	"menu":         {},
	"api-resource": {},
	"role":         {},
	"user":         {},
	"dict":         {},
}

var defaultButtons = []seedMenu{
	{key: "menu-add", parentKey: "menu", name: "创建菜单", typ: "button", icon: "PlusCircle", permission: "system:menu:add", resources: []string{"POST:/api/v1/system/menu", "GET:/api/v1/system/api-resources"}},
	{key: "menu-edit", parentKey: "menu", name: "编辑菜单", typ: "button", icon: "Edit", permission: "system:menu:edit", resources: []string{"PUT:/api/v1/system/menu/:id", "GET:/api/v1/system/menu/:id", "GET:/api/v1/system/api-resources"}},
	{key: "menu-delete", parentKey: "menu", name: "删除菜单", typ: "button", icon: "Trash2", permission: "system:menu:delete", resources: []string{"DELETE:/api/v1/system/menu/:id"}},
	{key: "role-add", parentKey: "role", name: "创建角色", typ: "button", icon: "Plus", permission: "system:role:add", resources: []string{"POST:/api/v1/system/role", "GET:/api/v1/system/menu/tree"}},
	{key: "role-delete", parentKey: "role", name: "删除角色", typ: "button", icon: "Trash2", permission: "system:role:delete", resources: []string{"DELETE:/api/v1/system/role/:id"}},
	{key: "role-edit", parentKey: "role", name: "编辑角色", typ: "button", icon: "Edit", permission: "system:role:edit", resources: []string{"PUT:/api/v1/system/role/:id", "GET:/api/v1/system/role/:id", "GET:/api/v1/system/role/:id/menus", "GET:/api/v1/system/menu/tree"}},
	{key: "user-add", parentKey: "user", name: "创建用户", typ: "button", icon: "PlusCircle", permission: "system:user:add", resources: []string{"POST:/api/v1/system/user"}},
	{key: "user-invite", parentKey: "user", name: "邀请用户", typ: "button", icon: "Phone", permission: "system:user:invite", resources: []string{"POST:/api/v1/system/user/invite"}},
	{key: "user-delete", parentKey: "user", name: "删除用户", typ: "button", icon: "Trash", permission: "system:user:delete", resources: []string{"DELETE:/api/v1/system/user/:id"}},
	{key: "user-edit", parentKey: "user", name: "编辑用户", typ: "button", icon: "Edit", permission: "system:user:edit", resources: []string{"PUT:/api/v1/system/user/:id", "GET:/api/v1/system/user/:id", "GET:/api/v1/system/user/:id/roles"}},
	{key: "department-add", parentKey: "department", name: "创建部门", typ: "button", icon: "PlusCircle", permission: "system:department:add", resources: []string{"POST:/api/v1/system/department", "GET:/api/v1/system/department/tree"}},
	{key: "department-edit", parentKey: "department", name: "编辑部门", typ: "button", icon: "Edit", permission: "system:department:edit", resources: []string{"PUT:/api/v1/system/department/:id", "GET:/api/v1/system/department/:id", "GET:/api/v1/system/department/tree"}},
	{key: "department-delete", parentKey: "department", name: "删除部门", typ: "button", icon: "Trash2", permission: "system:department:delete", resources: []string{"DELETE:/api/v1/system/department/:id"}},
	{key: "login-log-clean", parentKey: "login-log", name: "清空日志", typ: "button", icon: "Trash2", permission: "system:login_log:clean", resources: []string{"DELETE:/api/v1/system/login-logs"}},
	{key: "dict-add-type", parentKey: "dict", name: "创建字典类型", typ: "button", icon: "PlusCircle", permission: "system:dict:add_type", resources: []string{"POST:/api/v1/system/dict/types"}},
	{key: "dict-edit-type", parentKey: "dict", name: "编辑字典类型", typ: "button", icon: "Edit", permission: "system:dict:edit_type", resources: []string{"PUT:/api/v1/system/dict/types/:id", "GET:/api/v1/system/dict/types/:id"}},
	{key: "dict-delete-type", parentKey: "dict", name: "删除字典类型", typ: "button", icon: "Trash2", permission: "system:dict:delete_type", resources: []string{"DELETE:/api/v1/system/dict/types/:id"}},
	{key: "dict-add-item", parentKey: "dict", name: "创建字典项", typ: "button", icon: "Plus", permission: "system:dict:add_item", resources: []string{"POST:/api/v1/system/dict/items"}},
	{key: "dict-edit-item", parentKey: "dict", name: "编辑字典项", typ: "button", icon: "Edit", permission: "system:dict:edit_item", resources: []string{"PUT:/api/v1/system/dict/items/:id", "GET:/api/v1/system/dict/items/:id"}},
	{key: "dict-delete-item", parentKey: "dict", name: "删除字典项", typ: "button", icon: "Trash", permission: "system:dict:delete_item", resources: []string{"DELETE:/api/v1/system/dict/items/:id"}},
}

func seedDefaultMenus(ctx context.Context, client *gorm.DB) error {
	menuIDs := make(map[string]string, len(defaultMenus)+len(defaultButtons))
	if err := seedMenuList(ctx, client, defaultMenus, menuIDs); err != nil {
		return err
	}
	return seedMenuList(ctx, client, defaultButtons, menuIDs)
}

func seedMenuList(ctx context.Context, client *gorm.DB, items []seedMenu, menuIDs map[string]string) error {
	for _, item := range items {
		parentID := ""
		if item.parentKey != "" {
			var ok bool
			parentID, ok = menuIDs[item.parentKey]
			if !ok {
				return fmt.Errorf("seed menu %q references unknown parent %q", item.name, item.parentKey)
			}
		}
		created, err := createSeedMenu(ctx, client, item, parentID)
		if err != nil {
			return fmt.Errorf("create seed menu %q: %w", item.name, err)
		}
		menuIDs[item.key] = created.ID
	}
	return nil
}

func createSeedMenu(ctx context.Context, client *gorm.DB, item seedMenu, parentID string) (*model.Menu, error) {
	menu := &model.Menu{Name: item.name, Sequence: item.sequence, Type: item.typ, Path: item.path, Icon: item.icon, Visible: "show", Permissions: item.permission, Status: constants.StatusActive}
	if parentID != "" {
		menu.ParentID = &parentID
	}
	db := client.WithContext(ctx)
	if err := db.Create(menu).Error; err != nil {
		return nil, err
	}
	if len(item.resources) > 0 {
		links := make([]model.MenuAPIResource, 0, len(item.resources))
		for _, id := range item.resources {
			links = append(links, model.MenuAPIResource{MenuID: menu.ID, APIResourceID: id})
		}
		if err := db.Create(&links).Error; err != nil {
			return nil, err
		}
	}
	return menu, nil
}

// viewerReadOnlyMenus 排除可能混合读写 API 的按钮菜单。
func viewerReadOnlyMenus(ctx context.Context, client *gorm.DB) ([]*model.Menu, error) {
	var result []*model.Menu
	for _, item := range defaultMenus {
		if _, allowed := viewerMenuKeys[item.key]; !allowed {
			continue
		}
		var rows []*model.Menu
		err := client.WithContext(ctx).Preload("APIResources").Where("name = ? AND path = ? AND type = ?", item.name, item.path, item.typ).Limit(2).Find(&rows).Error
		if err != nil {
			return nil, err
		}
		if len(rows) == 0 {
			continue
		}
		if len(rows) > 1 {
			return nil, fmt.Errorf("ambiguous viewer menu %q", item.name)
		}
		menuItem := rows[0]

		if !menuHasOnlyReadAPIs(menuItem) {
			continue
		}
		result = append(result, menuItem)
	}
	return result, nil
}

func menuHasOnlyReadAPIs(menuItem *model.Menu) bool {
	for _, apiResource := range menuItem.APIResources {
		if apiResource.Method != "GET" {
			return false
		}
	}
	return true
}

func needsViewerRoleInitialization(ctx context.Context, client *gorm.DB) (bool, error) {
	var viewerRole model.Role
	err := client.WithContext(ctx).Preload("Menus").Take(&viewerRole, "name = ?", domain.RoleNameViewer).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return true, nil
	}
	if err != nil {
		return true, fmt.Errorf("get viewer role: %w", err)
	}
	if !viewerRole.IsSystem || viewerRole.Status != constants.StatusActive {
		return true, nil
	}

	menus, err := viewerReadOnlyMenus(ctx, client)
	if err != nil {
		return true, err
	}
	if len(viewerRole.Menus) != len(menus) {
		return true, nil
	}
	menuIDs := make(map[string]struct{}, len(menus))
	for _, menuItem := range menus {
		menuIDs[menuItem.ID] = struct{}{}
	}
	for _, menuItem := range viewerRole.Menus {
		if _, ok := menuIDs[menuItem.ID]; !ok {
			return true, nil
		}
	}
	return false, nil
}

func ensureViewerRole(ctx context.Context, client *gorm.DB) error {
	menus, err := viewerReadOnlyMenus(ctx, client)
	if err != nil {
		return err
	}

	db := client.WithContext(ctx)
	var viewer model.Role
	err = db.Take(&viewer, "name = ?", domain.RoleNameViewer).Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		viewer = model.Role{Name: domain.RoleNameViewer, IsSystem: true, Status: constants.StatusActive}
		if err = db.Create(&viewer).Error; err != nil {
			return err
		}
	case err != nil:
		return err
	case !viewer.IsSystem:
		return fmt.Errorf("role %q exists but is not a system role", domain.RoleNameViewer)
	default:
		if err = db.Model(&viewer).Update("status", constants.StatusActive).Error; err != nil {
			return err
		}
	}
	if err = db.Delete(&model.RoleMenu{}, "role_id = ?", viewer.ID).Error; err != nil {
		return err
	}
	return assignMenus(db, viewer.ID, menus)
}

func assignMenus(db *gorm.DB, roleID string, menus []*model.Menu) error {
	if len(menus) == 0 {
		return nil
	}
	links := make([]model.RoleMenu, len(menus))
	for i, m := range menus {
		links[i] = model.RoleMenu{RoleID: roleID, MenuID: m.ID}
	}
	return db.Clauses(clause.OnConflict{DoNothing: true}).CreateInBatches(&links, 200).Error
}

// InitDefaultAdmin 同事务修复默认管理员、viewer 角色和菜单，并推进授权代数。
func InitDefaultAdmin(app *Application) error {
	ctx := context.Background()
	const maxAttempts = 3

	var lastErr error
	for attempt := range maxAttempts {
		needsInitialization, err := needsDefaultAdminInitialization(ctx, app.DB)
		if err != nil {
			lastErr = err
		} else if !needsInitialization {
			return nil
		} else {
			lastErr = repository.WithAuthorizationTx(ctx, app.DB, func(txCtx context.Context, tx *gorm.DB) error {
				txApp := *app
				txApp.DB = tx
				return initDefaultAdmin(&txApp, txCtx)
			})
			if lastErr == nil {
				return nil
			}
		}

		if attempt+1 < maxAttempts {
			time.Sleep(time.Duration(attempt+1) * 100 * time.Millisecond)
		}
	}
	return fmt.Errorf("initialize default admin after %d attempts: %w", maxAttempts, lastErr)
}

func needsDefaultAdminInitialization(ctx context.Context, client *gorm.DB) (bool, error) {
	adminExists, err := hasAdmin(ctx, client)
	if err != nil {
		return true, fmt.Errorf("check admin user: %w", err)
	}
	if !adminExists {
		return true, nil
	}
	var adminRole model.Role
	err = client.WithContext(ctx).Take(&adminRole, "name = ?", "admin").Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 修复缺失角色并重新绑定已有管理员，避免重复创建用户。
			return true, nil
		}
		return true, fmt.Errorf("get admin role: %w", err)
	}
	var menuCount int64
	err = client.WithContext(ctx).Model(&model.RoleMenu{}).Where("role_id = ?", adminRole.ID).Count(&menuCount).Error
	if err != nil {
		return true, fmt.Errorf("count admin menu bindings: %w", err)
	}
	if menuCount == 0 {
		return true, nil
	}
	return needsViewerRoleInitialization(ctx, client)
}

func initDefaultAdmin(app *Application, ctx context.Context) error {
	adminExists, err := hasAdmin(ctx, app.DB)
	if err != nil {
		return fmt.Errorf("check admin user: %w", err)
	}

	if adminExists {
		adminRole, err := ensureAdminRole(app.DB, ctx)
		if err != nil {
			return err
		}
		slog.Info("admin user already exists")
		if err := initMenu(app.DB, adminRole.ID, ctx); err != nil {
			return err
		}
		return ensureViewerRole(ctx, app.DB)
	}

	if app.Env.AppEnv == conf.AppEnvProd {
		if app.Env.AdminPassword == conf.DefaultAdminPassword {
			return fmt.Errorf("生产环境首次创建管理员必须修改默认的 ADMIN_PASSWORD")
		}
		if err := domain.ValidateNewPassword(app.Env.AdminPassword); err != nil {
			return fmt.Errorf("生产环境首次创建管理员必须配置有效的ADMIN_PASSWORD: %w", err)
		}
	}
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(app.Env.AdminPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash admin password: %w", err)
	}

	adminRole, err := ensureAdminRole(app.DB, ctx)
	if err != nil {
		return err
	}
	hash := string(hashedPassword)
	account := model.User{Username: app.Env.AdminUsername, Email: &app.Env.AdminEmail, Password: &hash, Status: constants.StatusActive, IsAdmin: true}
	if err := app.DB.Create(&account).Error; err != nil {
		return fmt.Errorf("create admin user: %w", err)
	}
	if err := app.DB.Create(&model.UserRole{UserID: account.ID, RoleID: adminRole.ID}).Error; err != nil {
		return err
	}

	if err := initMenu(app.DB, adminRole.ID, ctx); err != nil {
		return fmt.Errorf("initialize admin menus: %w", err)
	}
	if err := ensureViewerRole(ctx, app.DB); err != nil {
		return err
	}
	slog.Info("admin user created", "username", app.Env.AdminUsername)
	return nil
}

func hasAdmin(ctx context.Context, db *gorm.DB) (bool, error) {
	var n int64
	err := db.WithContext(ctx).Model(&model.User{}).Where("is_admin = ?", true).Count(&n).Error
	return n > 0, err
}

func ensureAdminRole(client *gorm.DB, ctx context.Context) (*model.Role, error) {
	db := client.WithContext(ctx)
	var admin model.Role
	err := db.Take(&admin, "name = ?", "admin").Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		admin = model.Role{Name: "admin", IsSystem: true, Status: constants.StatusActive}
		if err = db.Create(&admin).Error; err != nil {
			return nil, err
		}
	case err != nil:
		return nil, err
	case !admin.IsSystem:
		return nil, fmt.Errorf("admin role is not a system role")
	}
	var ids []string
	if err = db.Model(&model.User{}).Where("is_admin = ?", true).Pluck("id", &ids).Error; err != nil {
		return nil, err
	}
	for _, id := range ids {
		if err = db.Clauses(clause.OnConflict{DoNothing: true}).Create(&model.UserRole{UserID: id, RoleID: admin.ID}).Error; err != nil {
			return nil, err
		}
	}
	return &admin, nil
}

func initMenu(client *gorm.DB, adminRoleID string, ctx context.Context) error {
	var count int64
	err := client.WithContext(ctx).Model(&model.Menu{}).Count(&count).Error
	if err != nil {
		return fmt.Errorf("check existing menus: %w", err)
	}
	if count == 0 {
		if err := seedDefaultMenus(ctx, client); err != nil {
			return err
		}
		slog.Info("menu data initialized")
	}
	return bindMenusToAdmin(client, adminRoleID, ctx)
}

func bindMenusToAdmin(client *gorm.DB, adminRoleID string, ctx context.Context) error {
	var menus []*model.Menu
	if err := client.WithContext(ctx).Select("id").Find(&menus).Error; err != nil {
		return err
	}
	return assignMenus(client.WithContext(ctx), adminRoleID, menus)
}
