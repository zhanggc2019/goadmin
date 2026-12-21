package bootstrap

import (
	"context"
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"shadmin/internal/model"
	"shadmin/repository"
)

func TestInitApiResourcesBumpsGenerationOnlyWhenInventoryChanges(t *testing.T) {
	gin.SetMode(gin.TestMode)
	client := newTestDB(t)
	if err := repository.EnsureAuthorizationState(context.Background(), client); err != nil {
		t.Fatalf("ensure authorization state: %v", err)
	}

	engine := gin.New()
	engine.GET("/api/v1/first", func(c *gin.Context) { c.Status(http.StatusOK) })
	app := &Application{DB: client, ApiEngine: engine}
	ctx := context.Background()

	if err := InitApiResources(app); err != nil {
		t.Fatalf("initial route scan: %v", err)
	}
	firstGeneration, err := repository.CurrentAuthorizationGeneration(ctx, client)
	if err != nil {
		t.Fatalf("read initial generation: %v", err)
	}
	if firstGeneration != 1 {
		t.Fatalf("initial generation = %d, want 1", firstGeneration)
	}

	if err := InitApiResources(app); err != nil {
		t.Fatalf("repeat identical route scan: %v", err)
	}
	unchangedGeneration, err := repository.CurrentAuthorizationGeneration(ctx, client)
	if err != nil {
		t.Fatalf("read unchanged generation: %v", err)
	}
	if unchangedGeneration != firstGeneration {
		t.Fatalf("generation after no-op scan = %d, want %d", unchangedGeneration, firstGeneration)
	}

	engine = gin.New()
	engine.GET("/api/v1/second", func(c *gin.Context) { c.Status(http.StatusOK) })
	app.ApiEngine = engine
	if err := InitApiResources(app); err != nil {
		t.Fatalf("changed route scan: %v", err)
	}
	changedGeneration, err := repository.CurrentAuthorizationGeneration(ctx, client)
	if err != nil {
		t.Fatalf("read changed generation: %v", err)
	}
	if changedGeneration != firstGeneration+1 {
		t.Fatalf("generation after route change = %d, want %d", changedGeneration, firstGeneration+1)
	}

	if exists, err := hasRoute(client, "/api/v1/first"); err != nil || exists {
		t.Fatalf("old API resource exists = %v, err = %v; want deleted", exists, err)
	}
	if exists, err := hasRoute(client, "/api/v1/second"); err != nil || !exists {
		t.Fatalf("new API resource exists = %v, err = %v; want present", exists, err)
	}
}

func TestInitApiResourcesRestoresOnlyAssociationsForRetainedRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	client := newTestDB(t)
	ctx := context.Background()
	if err := repository.EnsureAuthorizationState(ctx, client); err != nil {
		t.Fatalf("ensure authorization state: %v", err)
	}

	engine := gin.New()
	engine.GET("/api/v1/retained", func(c *gin.Context) { c.Status(http.StatusOK) })
	engine.GET("/api/v1/removed", func(c *gin.Context) { c.Status(http.StatusOK) })
	app := &Application{DB: client, ApiEngine: engine}
	if err := InitApiResources(app); err != nil {
		t.Fatalf("initial route scan: %v", err)
	}

	const menuID = "reports"
	if err := client.WithContext(ctx).Omit("APIResources.*").Create(&model.Menu{ID: menuID, Name: "Reports", Type: "menu", Visible: "show", Status: "active", APIResources: []*model.APIResource{{ID: "GET:/api/v1/retained"}, {ID: "GET:/api/v1/removed"}}}).Error; err != nil {
		t.Fatalf("create menu and API resource bindings: %v", err)
	}

	engine = gin.New()
	engine.GET("/api/v1/retained", func(c *gin.Context) { c.Status(http.StatusOK) })
	engine.GET("/api/v1/added", func(c *gin.Context) { c.Status(http.StatusOK) })
	app.ApiEngine = engine
	if err := InitApiResources(app); err != nil {
		t.Fatalf("rebuild changed route inventory: %v", err)
	}

	var storedMenu model.Menu
	err := client.Preload("APIResources").Take(&storedMenu, "id = ?", menuID).Error
	if err != nil {
		t.Fatalf("read restored menu: %v", err)
	}
	if len(storedMenu.APIResources) != 1 || storedMenu.APIResources[0].ID != "GET:/api/v1/retained" {
		t.Fatalf("restored API resources = %v, want only retained route", storedMenu.APIResources)
	}
}

func hasRoute(db *gorm.DB, path string) (bool, error) {
	var count int64
	err := db.Model(&model.APIResource{}).Where("method = ? AND path = ?", http.MethodGet, path).Count(&count).Error
	return count > 0, err
}
