package bootstrap

import (
	"context"
	"testing"

	"shadmin/domain"
	"shadmin/ent/menu"
	"shadmin/internal/constants"
	"shadmin/repository"

	"github.com/gin-gonic/gin"
)

func TestActivityMenuUpgrade(t *testing.T) {
	db := newTestEntClient(t)
	ctx := context.Background()
	if err := repository.EnsureAuthorizationState(ctx, db); err != nil {
		t.Fatal(err)
	}
	parent, err := db.Menu.Create().SetName("系统管理").SetType("menu").SetPath("/").SetStatus(constants.StatusActive).SetVisible("show").Save(ctx)
	if err != nil {
		t.Fatal(err)
	}
	admin, err := db.Role.Create().SetName("admin").SetIsSystem(true).SetStatus(constants.StatusActive).AddMenus(parent).Save(ctx)
	if err != nil {
		t.Fatal(err)
	}
	viewer, err := db.Role.Create().SetName(domain.RoleNameViewer).SetIsSystem(true).SetStatus(constants.StatusActive).AddMenus(parent).Save(ctx)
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
	item, err := admin.QueryMenus().Where(menu.Path(activityMenu.path)).WithAPIResources().Only(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if item.ParentID == nil || *item.ParentID != parent.ID || len(item.Edges.APIResources) != 2 {
		t.Fatalf("bad activity menu: %+v", item)
	}
	for _, api := range item.Edges.APIResources {
		if api.IsPublic || api.Method != "GET" {
			t.Errorf("unprotected or mutable API: %+v", api)
		}
	}
	if viewer.QueryMenus().Where(menu.Path(activityMenu.path)).ExistX(ctx) {
		t.Fatal("viewer gained access")
	}
	if _, ok := viewerMenuKeys[activityMenu.key]; ok {
		t.Fatal("audit logs must be explicitly granted")
	}
}
