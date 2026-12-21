package bootstrap

import (
	"context"
	"errors"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"shadmin/domain"
	"shadmin/internal/conf"
	"shadmin/internal/constants"
	"shadmin/internal/model"
	"shadmin/repository"
)

func TestInitDefaultAdminRepairsMissingAdminRole(t *testing.T) {
	client := newTestDB(t)
	ctx := context.Background()
	if err := repository.EnsureAuthorizationState(ctx, client); err != nil {
		t.Fatalf("ensure authorization state: %v", err)
	}
	admin := &model.User{Username: "admin", Status: "active", IsAdmin: true}
	err := client.WithContext(ctx).Create(admin).Error
	if err != nil {
		t.Fatalf("create admin user without role: %v", err)
	}
	if err := client.WithContext(ctx).Create(&model.Menu{
		Name:    "existing-menu",
		Type:    "menu",
		Visible: "show",
		Status:  constants.StatusActive,
	}).Error; err != nil {
		t.Fatalf("create existing menu: %v", err)
	}

	if err := InitDefaultAdmin(&Application{DB: client}); err != nil {
		t.Fatalf("InitDefaultAdmin: %v", err)
	}
	var adminRole model.Role
	err = client.WithContext(ctx).Take(&adminRole, "name = ?", "admin").Error
	if err != nil {
		t.Fatalf("query repaired admin role: %v", err)
	}
	var assigned model.User
	err = client.Take(&assigned, "id = ?", admin.ID).Error
	if err != nil {
		t.Fatalf("reload admin user: %v", err)
	}
	var roleIDs []string
	err = client.Model(&model.UserRole{}).Where("user_id = ?", assigned.ID).Pluck("role_id", &roleIDs).Error
	if err != nil {
		t.Fatalf("query repaired admin assignment: %v", err)
	}
	if len(roleIDs) != 1 || roleIDs[0] != adminRole.ID {
		t.Fatalf("admin role IDs = %v, want [%s]", roleIDs, adminRole.ID)
	}
	var viewerRole model.Role
	err = client.WithContext(ctx).Take(&viewerRole, "name = ?", domain.RoleNameViewer).Error
	if err != nil {
		t.Fatalf("query initialized viewer role: %v", err)
	}
	if !viewerRole.IsSystem || viewerRole.Status != constants.StatusActive {
		t.Fatalf("viewer role = system:%v status:%q, want system and active", viewerRole.IsSystem, viewerRole.Status)
	}
}

func TestInitDefaultAdminPasswordPolicy(t *testing.T) {
	for _, test := range []struct {
		name, env, password string
		valid               bool
	}{
		{"production default", conf.AppEnvProd, conf.DefaultAdminPassword, false},
		{"production short", conf.AppEnvProd, "1234567", false},
		{"production over bcrypt limit", conf.AppEnvProd, strings.Repeat("x", 73), false},
		{"production configured", conf.AppEnvProd, "admin-password-123", true},
		{"development default", conf.AppEnvDev, conf.DefaultAdminPassword, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			client := newTestDB(t)
			ctx := context.Background()
			if err := repository.EnsureAuthorizationState(ctx, client); err != nil {
				t.Fatal(err)
			}
			if err := client.WithContext(ctx).Create(&model.Menu{
				Name:    "existing-menu",
				Type:    "menu",
				Visible: "show",
				Status:  constants.StatusActive,
			}).Error; err != nil {
				t.Fatal(err)
			}
			app := &Application{DB: client, Env: &conf.Env{
				AppEnv: test.env, AdminUsername: "admin", AdminPassword: test.password, AdminEmail: "admin@example.com",
			}}
			err := InitDefaultAdmin(app)
			if !test.valid {
				if err == nil || (test.password != conf.DefaultAdminPassword && !errors.Is(err, domain.ErrPasswordLength)) {
					t.Fatalf("InitDefaultAdmin = %v; want password validation error", err)
				}
				var count int64
				if err := client.Model(&model.User{}).Count(&count).Error; err != nil || count != 0 {
					t.Fatalf("users after failed initialization = %d, err = %v", count, err)
				}
				if generation, err := repository.CurrentAuthorizationGeneration(ctx, client); err != nil || generation != 0 {
					t.Fatalf("generation after failed initialization = %d, err = %v", generation, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			var admin model.User
			err = client.Take(&admin, "is_admin = ?", true).Error
			if err != nil {
				t.Fatal(err)
			}
			if admin.Password == nil {
				t.Fatal("admin password was not stored")
			}
			if err := bcrypt.CompareHashAndPassword([]byte(*admin.Password), []byte(test.password)); err != nil {
				t.Fatal("admin password was not stored as the expected bcrypt hash")
			}
		})
	}
}

func TestInitDefaultAdminProductionExistingAccountIgnoresSeedPassword(t *testing.T) {
	client := newTestDB(t)
	ctx := context.Background()
	if err := repository.EnsureAuthorizationState(ctx, client); err != nil {
		t.Fatal(err)
	}
	if err := client.WithContext(ctx).Create(&model.Menu{
		Name:    "existing-menu",
		Type:    "menu",
		Visible: "show",
		Status:  constants.StatusActive,
	}).Error; err != nil {
		t.Fatal(err)
	}
	admin := &model.User{Username: "admin", IsAdmin: true, Password: new("existing-hash")}
	err := client.WithContext(ctx).Create(admin).Error
	if err != nil {
		t.Fatal(err)
	}
	app := &Application{DB: client, Env: &conf.Env{AppEnv: conf.AppEnvProd, AdminPassword: "123"}}
	if err := InitDefaultAdmin(app); err != nil {
		t.Fatal(err)
	}
	var stored model.User
	err = client.Take(&stored, "id = ?", admin.ID).Error
	if err != nil || stored.Password == nil || *stored.Password != "existing-hash" {
		t.Fatalf("existing admin password changed, err = %v", err)
	}
}

func TestInitDefaultAdminBindsExistingMenusWhenCreatingAdmin(t *testing.T) {
	client := newTestDB(t)
	if err := repository.EnsureAuthorizationState(context.Background(), client); err != nil {
		t.Fatalf("ensure authorization state: %v", err)
	}
	if err := client.WithContext(context.Background()).Create(&model.Menu{
		Name:    "existing-menu",
		Type:    "menu",
		Visible: "show",
		Status:  constants.StatusActive,
	}).Error; err != nil {
		t.Fatalf("create existing menu: %v", err)
	}

	app := &Application{DB: client, Env: &conf.Env{AdminUsername: "admin", AdminPassword: "unused", AdminEmail: "admin@example.com"}}
	if err := InitDefaultAdmin(app); err != nil {
		t.Fatalf("InitDefaultAdmin: %v", err)
	}
	var menuCount int64
	err := client.Model(&model.RoleMenu{}).Where("role_id IN (SELECT id FROM roles WHERE name = ?)", "admin").Count(&menuCount).Error
	if err != nil || menuCount != 1 {
		t.Fatalf("new admin menu count = %d, err = %v; want 1", menuCount, err)
	}
}

func TestEnsureViewerRoleHasOnlyReadOnlyPageMenus(t *testing.T) {
	client := newTestDB(t)
	ctx := context.Background()
	if err := repository.EnsureAuthorizationState(ctx, client); err != nil {
		t.Fatalf("ensure authorization state: %v", err)
	}

	dictID := "GET:/api/v1/system/dict/types"
	postID := "POST:/api/v1/system/dict/types"
	userID := "GET:/api/v1/system/user"
	roleID := "GET:/api/v1/system/role"
	apiResourceID := "GET:/api/v1/system/api-resources"
	for _, resource := range []struct{ id, method, path string }{
		{dictID, "GET", "/api/v1/system/dict/types"},
		{postID, "POST", "/api/v1/system/dict/types"},
		{userID, "GET", "/api/v1/system/user"},
		{roleID, "GET", "/api/v1/system/role"},
		{apiResourceID, "GET", "/api/v1/system/api-resources"},
	} {
		if err := client.WithContext(ctx).Create(&model.APIResource{
			ID:      resource.id,
			Method:  resource.method,
			Path:    resource.path,
			Handler: "test.handler",
		}).Error; err != nil {
			t.Fatalf("create API resource %s: %v", resource.id, err)
		}
	}

	dictMenu := &model.Menu{Name: "字典管理", Path: "/system/dict", Type: "menu", Visible: "show", Status: constants.StatusActive, APIResources: []*model.APIResource{{ID: dictID}}}
	err := client.WithContext(ctx).Omit("APIResources.*").Create(dictMenu).Error
	if err != nil {
		t.Fatalf("create dictionary page menu: %v", err)
	}
	userMenu := &model.Menu{Name: "用户管理", Path: "/system/user", Type: "menu", Visible: "show", Status: constants.StatusActive, APIResources: []*model.APIResource{{ID: userID}}}
	err = client.WithContext(ctx).Omit("APIResources.*").Create(userMenu).Error
	if err != nil {
		t.Fatalf("create user page menu: %v", err)
	}
	roleMenu := &model.Menu{Name: "角色管理", Path: "/system/role", Type: "menu", Visible: "show", Status: constants.StatusActive, APIResources: []*model.APIResource{{ID: roleID}}}
	err = client.WithContext(ctx).Omit("APIResources.*").Create(roleMenu).Error
	if err != nil {
		t.Fatalf("create role page menu: %v", err)
	}
	apiResourceMenu := &model.Menu{Name: "API资源", Path: "/system/api-resources", Type: "menu", Visible: "show", Status: constants.StatusActive, APIResources: []*model.APIResource{{ID: apiResourceID}}}
	err = client.WithContext(ctx).Omit("APIResources.*").Create(apiResourceMenu).Error
	if err != nil {
		t.Fatalf("create API resource page menu: %v", err)
	}
	buttonMenu := &model.Menu{Name: "创建字典", ParentID: &dictMenu.ID, Type: "button", Visible: "show", Status: constants.StatusActive, APIResources: []*model.APIResource{{ID: postID}}}
	err = client.WithContext(ctx).Omit("APIResources.*").Create(buttonMenu).Error
	if err != nil {
		t.Fatalf("create dictionary action menu: %v", err)
	}

	if err := ensureViewerRole(ctx, client); err != nil {
		t.Fatalf("ensure viewer role: %v", err)
	}
	var viewerRole model.Role
	err = client.WithContext(ctx).Preload("Menus").Take(&viewerRole, "name = ?", domain.RoleNameViewer).Error
	if err != nil {
		t.Fatalf("query viewer role: %v", err)
	}
	if !viewerRole.IsSystem || viewerRole.Status != constants.StatusActive {
		t.Fatalf("viewer role = system:%v status:%q, want system and active", viewerRole.IsSystem, viewerRole.Status)
	}
	wantMenuIDs := map[string]struct{}{
		dictMenu.ID:        {},
		apiResourceMenu.ID: {},
		roleMenu.ID:        {},
		userMenu.ID:        {},
	}
	if len(viewerRole.Menus) != len(wantMenuIDs) {
		t.Fatalf("viewer menu IDs = %v, want dictionary and API resource menus", menuIDs(viewerRole.Menus))
	}
	for _, menu := range viewerRole.Menus {
		if _, ok := wantMenuIDs[menu.ID]; !ok {
			t.Fatalf("unexpected viewer menu ID %q", menu.ID)
		}
		var apiResources []model.APIResource
		err := client.Model(menu).Association("APIResources").Find(&apiResources)
		if err != nil {
			t.Fatalf("query viewer menu API resources: %v", err)
		}
		if len(apiResources) == 0 {
			t.Fatalf("viewer menu %q has no read API resources", menu.Name)
		}
		for _, apiResource := range apiResources {
			if apiResource.Method != "GET" {
				t.Fatalf("viewer menu %q includes non-read method %q", menu.Name, apiResource.Method)
			}
		}
	}
	if needsRepair, err := needsViewerRoleInitialization(ctx, client); err != nil || needsRepair {
		t.Fatalf("viewer role needs repair = %v, err = %v; want false", needsRepair, err)
	}

	if err := client.Create(&model.RoleMenu{RoleID: viewerRole.ID, MenuID: buttonMenu.ID}).Error; err != nil {
		t.Fatalf("add unsafe viewer menu: %v", err)
	}
	if needsRepair, err := needsViewerRoleInitialization(ctx, client); err != nil || !needsRepair {
		t.Fatalf("viewer role needs repair = %v, err = %v; want true", needsRepair, err)
	}
	if err := ensureViewerRole(ctx, client); err != nil {
		t.Fatalf("repair viewer role: %v", err)
	}
	viewerRole = model.Role{}
	err = client.WithContext(ctx).Preload("Menus").Take(&viewerRole, "name = ?", domain.RoleNameViewer).Error
	if err != nil {
		t.Fatalf("reload viewer role: %v", err)
	}
	if len(viewerRole.Menus) != len(wantMenuIDs) {
		t.Fatalf("repaired viewer menu IDs = %v, want dictionary and API resource menus", menuIDs(viewerRole.Menus))
	}
	for _, menu := range viewerRole.Menus {
		if _, ok := wantMenuIDs[menu.ID]; !ok {
			t.Fatalf("unexpected repaired viewer menu ID %q", menu.ID)
		}
	}
}

func menuIDs(menus []*model.Menu) []string {
	ids := make([]string, len(menus))
	for i, menu := range menus {
		ids[i] = menu.ID
	}
	return ids
}

func TestInitDefaultAdminBumpsGenerationWhenBindingMenus(t *testing.T) {
	client := newTestDB(t)
	ctx := context.Background()
	if err := repository.EnsureAuthorizationState(ctx, client); err != nil {
		t.Fatalf("ensure authorization state: %v", err)
	}

	adminRole := &model.Role{Name: "admin", IsSystem: true, Status: constants.StatusActive}
	err := client.WithContext(ctx).Create(adminRole).Error
	if err != nil {
		t.Fatalf("create admin role: %v", err)
	}
	if err := client.WithContext(ctx).Omit("Roles.*").Create(&model.User{Username: "admin", Status: "active", IsAdmin: true, Roles: []*model.Role{adminRole}}).Error; err != nil {
		t.Fatalf("create admin user: %v", err)
	}
	if err := client.WithContext(ctx).Create(&model.Menu{
		Name:    "dashboard",
		Type:    "menu",
		Visible: "show",
		Status:  constants.StatusActive,
	}).Error; err != nil {
		t.Fatalf("create menu: %v", err)
	}

	app := &Application{DB: client, Env: &conf.Env{AdminPassword: "unused"}}
	if err := InitDefaultAdmin(app); err != nil {
		t.Fatalf("InitDefaultAdmin: %v", err)
	}
	if generation, err := repository.CurrentAuthorizationGeneration(ctx, client); err != nil || generation != 1 {
		t.Fatalf("authorization generation = %d, err = %v; want 1", generation, err)
	}
	var menuCount int64
	err = client.Model(&model.RoleMenu{}).Where("role_id = ?", adminRole.ID).Count(&menuCount).Error
	if err != nil || menuCount != 1 {
		t.Fatalf("admin menu count = %d, err = %v; want 1", menuCount, err)
	}
}
