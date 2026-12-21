package bootstrap

import (
	"context"
	"errors"
	"testing"
	"time"

	"gorm.io/gorm"

	"shadmin/internal/casbin"
	schedulers "shadmin/internal/scheduler"
	"shadmin/repository"
)

func TestAuthorizationGenerationHookTriggersAfterCommit(t *testing.T) {
	client := newTestDB(t)
	ctx := context.Background()
	if err := repository.EnsureAuthorizationState(ctx, client); err != nil {
		t.Fatalf("ensure authorization state: %v", err)
	}

	manager := casbin.NewCasManager()
	syncService := casbin.NewSyncService(repository.NewAuthorizationRepository(client), manager)
	scheduler := schedulers.NewCasbinSyncScheduler(syncService, time.Hour)
	app := &Application{DB: client, CasbinScheduler: scheduler}
	app.registerAuthorizationGenerationHook()
	scheduler.Start(ctx)
	t.Cleanup(scheduler.Stop)

	err := repository.WithAuthorizationTx(ctx, client, func(_ context.Context, _ *gorm.DB) error {
		if _, loaded := manager.CurrentGeneration(); loaded {
			t.Fatal("snapshot refreshed before commit")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if generation, loaded := manager.CurrentGeneration(); loaded && generation == 1 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	generation, loaded := manager.CurrentGeneration()
	t.Fatalf("generation trigger did not refresh snapshot; generation=%d loaded=%v", generation, loaded)
}

func TestAuthorizationGenerationHookDoesNotTriggerOnRollback(t *testing.T) {
	client := newTestDB(t)
	ctx := context.Background()
	if err := repository.EnsureAuthorizationState(ctx, client); err != nil {
		t.Fatalf("ensure authorization state: %v", err)
	}

	manager := casbin.NewCasManager()
	syncService := casbin.NewSyncService(repository.NewAuthorizationRepository(client), manager)
	scheduler := schedulers.NewCasbinSyncScheduler(syncService, time.Hour)
	app := &Application{DB: client, CasbinScheduler: scheduler}
	app.registerAuthorizationGenerationHook()
	scheduler.Start(ctx)
	t.Cleanup(scheduler.Stop)

	rollback := errors.New("rollback")
	err := repository.WithAuthorizationTx(ctx, client, func(_ context.Context, _ *gorm.DB) error { return rollback })
	if !errors.Is(err, rollback) {
		t.Fatal(err)
	}

	time.Sleep(100 * time.Millisecond)
	if _, loaded := manager.CurrentGeneration(); loaded {
		t.Fatal("generation trigger ran for a rolled-back transaction")
	}
}
