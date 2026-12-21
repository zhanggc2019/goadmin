package bootstrap

import (
	"context"
	"testing"

	"github.com/gin-gonic/gin"

	"shadmin/domain"
	"shadmin/internal/constants"
	"shadmin/internal/model"
	"shadmin/repository"
)

func TestActivityMenuUpgrade(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	if err := repository.EnsureAuthorizationState(ctx, db); err != nil {
		t.Fatal(err)
	}
	parent := &model.Menu{Name: "系统管理", Type: "menu", Path: "/", Status: constants.StatusActive, Visible: "show"}
	err := db.WithContext(ctx).Create(parent).Error
	if err != nil {
		t.Fatal(err)
	}
	admin := &model.Role{Name: "admin", IsSystem: true, Status: constants.StatusActive, Menus: []*model.Menu{parent}}
	err = db.WithContext(ctx).Omit("Menus.*").Create(admin).Error
	if err != nil {
		t.Fatal(err)
	}
	viewer := &model.Role{Name: domain.RoleNameViewer, IsSystem: true, Status: constants.StatusActive, Menus: []*model.Menu{parent}}
	err = db.WithContext(ctx).Omit("Menus.*").Create(viewer).Error
	if err != nil {
		t.Fatal(err)
	}
	r := gin.New()
	r.GET("/api/v1/system/activity-logs", func(*gin.Context) {})
	r.GET("/api/v1/system/activity-logs/summary", func(*gin.Context) {})
	app := &Application{DB: db, ApiEngine: r}
	for range 2 {
		if err := InitApiResources(app); err != nil {
			t.Fatal(err)
		}
	}
	var item model.Menu
	err = db.Preload("APIResources").Where("id IN (SELECT menu_id FROM role_menus WHERE role_id = ?)", admin.ID).Take(&item, "path = ?", activityMenu.path).Error
	if err != nil {
		t.Fatal(err)
	}
	if item.ParentID == nil || *item.ParentID != parent.ID || len(item.APIResources) != 2 {
		t.Fatalf("bad activity menu: %+v", item)
	}
	for _, api := range item.APIResources {
		if api.IsPublic || api.Method != "GET" {
			t.Errorf("unprotected or mutable API: %+v", api)
		}
	}
	var count int64
	if err := db.Model(&model.RoleMenu{}).Where("role_id = ? AND menu_id = ?", viewer.ID, item.ID).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("viewer gained access")
	}
	if _, ok := viewerMenuKeys[activityMenu.key]; ok {
		t.Fatal("audit logs must be explicitly granted")
	}
}
