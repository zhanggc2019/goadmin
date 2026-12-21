package casbin

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"gorm.io/gorm"

	"shadmin/internal/database"
	"shadmin/internal/model"
	"shadmin/repository"
)

func newSnapshotTestService(t *testing.T) (*gorm.DB, *CasManager, *SyncService) {
	t.Helper()

	name := strings.NewReplacer("/", "_", " ", "_").Replace(t.Name())
	client, err := database.OpenSQLite(fmt.Sprintf("file:%s?mode=memory&cache=shared", name))
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(func() { _ = database.Close(client) })

	ctx := context.Background()
	if err := database.Migrate(client.WithContext(ctx)); err != nil {
		t.Fatalf("create test schema: %v", err)
	}
	if err := client.WithContext(ctx).Create(&model.AuthzState{ID: "global"}).Error; err != nil {
		t.Fatalf("create authz state: %v", err)
	}

	manager := &CasManager{stale: true}
	return client, manager, NewSyncService(repository.NewAuthorizationRepository(client), manager)
}

func addSnapshotTestData(t *testing.T, client *gorm.DB) string {
	t.Helper()
	ctx := context.Background()

	protected := &model.APIResource{ID: "GET:/api/v1/report", Method: "GET", Path: "/api/v1/report", Handler: "reportHandler"}
	err := client.WithContext(ctx).Create(protected).Error
	if err != nil {
		t.Fatalf("create protected API resource: %v", err)
	}
	public := &model.APIResource{ID: "GET:/api/v1/health", Method: "GET", Path: "/api/v1/health", Handler: "healthHandler", IsPublic: true}
	err = client.WithContext(ctx).Create(public).Error
	if err != nil {
		t.Fatalf("create public API resource: %v", err)
	}

	menu := &model.Menu{Name: "Reports", Status: "active", APIResources: []*model.APIResource{protected, public}}
	err = client.WithContext(ctx).Omit("APIResources.*").Create(menu).Error
	if err != nil {
		t.Fatalf("create menu: %v", err)
	}
	role := &model.Role{Name: "operator", Status: "active", Menus: []*model.Menu{menu}}
	err = client.WithContext(ctx).Omit("Menus.*").Create(role).Error
	if err != nil {
		t.Fatalf("create role: %v", err)
	}
	userEntity := &model.User{Username: "alice", Status: "active", Roles: []*model.Role{role}}
	err = client.WithContext(ctx).Omit("Roles.*").Create(userEntity).Error
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	return userEntity.ID
}

func TestSyncFromDatabaseBuildsSnapshotFromStoredRelations(t *testing.T) {
	client, manager, service := newSnapshotTestService(t)
	userID := addSnapshotTestData(t, client)

	if err := service.SyncFromDatabase(context.Background()); err != nil {
		t.Fatalf("SyncFromDatabase: %v", err)
	}
	if allowed, err := manager.CheckPermission(userID, "/api/v1/report", "GET"); err != nil || !allowed {
		t.Fatalf("protected permission = %v, err = %v; want allow", allowed, err)
	}
	if allowed, err := manager.CheckPermission(userID, "/api/v1/report", "POST"); err != nil || allowed {
		t.Fatalf("wrong method permission = %v, err = %v; want deny", allowed, err)
	}
	if allowed, err := manager.CheckPermission(userID, "/api/v1/health", "GET"); err != nil || allowed {
		t.Fatalf("public resource policy = %v, err = %v; want no Casbin grant", allowed, err)
	}

	generation, ok := manager.CurrentGeneration()
	if !ok || generation != 0 {
		t.Fatalf("snapshot generation = %d, loaded = %v; want generation 0", generation, ok)
	}
}

func TestSyncIfChangedPublishesEmptySnapshotAfterUserDeactivation(t *testing.T) {
	client, manager, service := newSnapshotTestService(t)
	userID := addSnapshotTestData(t, client)
	ctx := context.Background()

	if err := service.SyncFromDatabase(ctx); err != nil {
		t.Fatalf("initial SyncFromDatabase: %v", err)
	}
	if allowed, err := manager.CheckPermission(userID, "/api/v1/report", "GET"); err != nil || !allowed {
		t.Fatalf("initial permission = %v, err = %v; want allow", allowed, err)
	}

	tx := client.WithContext(ctx).Begin()
	err := tx.Error
	if err != nil {
		t.Fatalf("begin transaction: %v", err)
	}
	if err := tx.Model(&model.User{ID: userID}).Update("status", "inactive").Error; err != nil {
		_ = tx.Rollback()
		t.Fatalf("deactivate user: %v", err)
	}
	if err := tx.Model(&model.Role{}).Where("1 = 1").Update("status", "inactive").Error; err != nil {
		_ = tx.Rollback()
		t.Fatalf("deactivate role: %v", err)
	}
	if err := repository.BumpAuthorizationGeneration(ctx, tx); err != nil {
		_ = tx.Rollback()
		t.Fatalf("bump generation: %v", err)
	}
	if err := tx.Commit().Error; err != nil {
		t.Fatalf("commit transaction: %v", err)
	}

	if err := service.SyncIfChanged(ctx); err != nil {
		t.Fatalf("SyncIfChanged: %v", err)
	}
	if allowed, err := manager.CheckPermission(userID, "/api/v1/report", "GET"); err != nil || allowed {
		t.Fatalf("permission after deactivation = %v, err = %v; want deny", allowed, err)
	}
	if generation, ok := manager.CurrentGeneration(); !ok || generation != 1 {
		t.Fatalf("snapshot generation = %d, loaded = %v; want generation 1", generation, ok)
	}
}

func TestSyncFromDatabasePublishesEmptySnapshot(t *testing.T) {
	client, manager, service := newSnapshotTestService(t)
	userID := addSnapshotTestData(t, client)
	ctx := context.Background()

	if err := service.SyncFromDatabase(ctx); err != nil {
		t.Fatalf("initial SyncFromDatabase: %v", err)
	}
	if allowed, err := manager.CheckPermission(userID, "/api/v1/report", "GET"); err != nil || !allowed {
		t.Fatalf("initial permission = %v, err = %v; want allow", allowed, err)
	}

	tx := client.WithContext(ctx).Begin()
	err := tx.Error
	if err != nil {
		t.Fatalf("begin delete transaction: %v", err)
	}
	if err := tx.Delete(&model.User{}, "id = ?", userID).Error; err != nil {
		_ = tx.Rollback()
		t.Fatalf("delete user: %v", err)
	}
	if err := tx.Model(&model.Role{}).Where("1 = 1").Update("status", "inactive").Error; err != nil {
		_ = tx.Rollback()
		t.Fatalf("deactivate role: %v", err)
	}
	if err := repository.BumpAuthorizationGeneration(ctx, tx); err != nil {
		_ = tx.Rollback()
		t.Fatalf("bump generation: %v", err)
	}
	if err := tx.Commit().Error; err != nil {
		t.Fatalf("commit generation: %v", err)
	}

	if err := service.SyncIfChanged(ctx); err != nil {
		t.Fatalf("SyncIfChanged: %v", err)
	}
	if allowed, err := manager.CheckPermission(userID, "/api/v1/report", "GET"); err != nil || allowed {
		t.Fatalf("permission after deleting the last user = %v, err = %v; want deny", allowed, err)
	}
	if generation, ok := manager.CurrentGeneration(); !ok || generation != 1 {
		t.Fatalf("snapshot generation = %d, loaded = %v; want generation 1", generation, ok)
	}
}

func TestInstancesIndependentlyApplySharedGeneration(t *testing.T) {
	client, firstManager, firstService := newSnapshotTestService(t)
	_ = addSnapshotTestData(t, client)
	ctx := context.Background()
	if err := firstService.SyncFromDatabase(ctx); err != nil {
		t.Fatalf("initial first sync: %v", err)
	}

	secondManager := &CasManager{stale: true}
	secondService := NewSyncService(repository.NewAuthorizationRepository(client), secondManager)
	if err := secondService.SyncFromDatabase(ctx); err != nil {
		t.Fatalf("initial second sync: %v", err)
	}

	tx := client.WithContext(ctx).Begin()
	err := tx.Error
	if err != nil {
		t.Fatalf("begin transaction: %v", err)
	}
	var role model.Role
	err = tx.WithContext(ctx).Take(&role, "name = ?", "operator").Error
	if err != nil {
		_ = tx.Rollback()
		t.Fatalf("load role: %v", err)
	}
	bob := &model.User{Username: "bob", Status: "active", Roles: []*model.Role{&role}}
	err = tx.WithContext(ctx).Omit("Roles.*").Create(bob).Error
	if err != nil {
		_ = tx.Rollback()
		t.Fatalf("create second user: %v", err)
	}
	if err := repository.BumpAuthorizationGeneration(ctx, tx); err != nil {
		_ = tx.Rollback()
		t.Fatalf("bump generation: %v", err)
	}
	if err := tx.Commit().Error; err != nil {
		t.Fatalf("commit transaction: %v", err)
	}

	if err := firstService.SyncIfChanged(ctx); err != nil {
		t.Fatalf("sync first instance: %v", err)
	}
	if err := secondService.SyncIfChanged(ctx); err != nil {
		t.Fatalf("sync second instance: %v", err)
	}
	for name, manager := range map[string]*CasManager{"first": firstManager, "second": secondManager} {
		if allowed, err := manager.CheckPermission(bob.ID, "/api/v1/report", "GET"); err != nil || !allowed {
			t.Fatalf("%s instance permission = %v, err = %v; want allow", name, allowed, err)
		}
		if generation, ok := manager.CurrentGeneration(); !ok || generation != 1 {
			t.Fatalf("%s generation = %d, loaded = %v; want 1", name, generation, ok)
		}
	}
}

func TestSyncIfChangedSkipsCurrentGeneration(t *testing.T) {
	client, manager, service := newSnapshotTestService(t)
	_ = addSnapshotTestData(t, client)
	ctx := context.Background()

	if err := service.SyncFromDatabase(ctx); err != nil {
		t.Fatalf("SyncFromDatabase: %v", err)
	}
	before, loaded := manager.CurrentGeneration()
	if !loaded {
		t.Fatal("snapshot not marked as loaded")
	}
	if err := service.SyncIfChanged(ctx); err != nil {
		t.Fatalf("SyncIfChanged: %v", err)
	}
	after, loaded := manager.CurrentGeneration()
	if !loaded || after != before {
		t.Fatalf("generation after no-op sync = %d, loaded = %v; want %d", after, loaded, before)
	}
}

func TestSyncIfChangedFailsClosedWhenGenerationCannotBeRead(t *testing.T) {
	client, manager, service := newSnapshotTestService(t)
	userID := addSnapshotTestData(t, client)
	ctx := context.Background()
	if err := service.SyncFromDatabase(ctx); err != nil {
		t.Fatalf("initial SyncFromDatabase: %v", err)
	}
	if err := database.Close(client); err != nil {
		t.Fatalf("close database client: %v", err)
	}

	if err := service.SyncIfChanged(ctx); err == nil {
		t.Fatal("SyncIfChanged succeeded after the database client was closed")
	}
	if allowed, err := manager.CheckPermission(userID, "/api/v1/report", "GET"); allowed || !errors.Is(err, ErrSnapshotStale) {
		t.Fatalf("CheckPermission after generation read failure = (%v, %v), want (false, ErrSnapshotStale)", allowed, err)
	}
}

func TestPermissionCheckObservesRemoteRevocation(t *testing.T) {
	client, firstManager, firstService := newSnapshotTestService(t)
	userID := addSnapshotTestData(t, client)
	ctx := context.Background()
	secondManager := &CasManager{stale: true}
	secondService := NewSyncService(repository.NewAuthorizationRepository(client), secondManager)
	for _, service := range []*SyncService{firstService, secondService} {
		if err := service.SyncFromDatabase(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if err := repository.WithAuthorizationTx(ctx, client, func(txCtx context.Context, tx *gorm.DB) error {
		return tx.Model(&model.Role{}).Where("1 = 1").Update("status", "inactive").Error
	}); err != nil {
		t.Fatal(err)
	}
	// Neither instance received a trigger or background poll.
	for _, service := range []*SyncService{firstService, secondService} {
		allowed, err := service.CheckPermission(ctx, userID, "/api/v1/report", "GET")
		if allowed || err != nil {
			t.Fatalf("revoked permission = %v, err = %v", allowed, err)
		}
	}
	for _, manager := range []*CasManager{firstManager, secondManager} {
		if generation, ok := manager.CurrentGeneration(); !ok || generation != 1 {
			t.Fatalf("generation = %d, loaded = %v", generation, ok)
		}
	}
}

func TestPermissionCheckFailsClosedOnDatabaseFailure(t *testing.T) {
	client, _, service := newSnapshotTestService(t)
	userID := addSnapshotTestData(t, client)
	if err := service.SyncFromDatabase(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := database.Close(client); err != nil {
		t.Fatal(err)
	}
	allowed, err := service.CheckPermission(context.Background(), userID, "/api/v1/report", "GET")
	if allowed || !errors.Is(err, ErrSnapshotStale) {
		t.Fatalf("permission = %v, err = %v; want stale denial", allowed, err)
	}
}
