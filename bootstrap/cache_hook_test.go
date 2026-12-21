package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	cacher "github.com/ahaodev/go-cache"
	"gorm.io/gorm"

	"shadmin/domain"
	"shadmin/internal/auth"
	"shadmin/internal/database"
	"shadmin/internal/model"
	"shadmin/repository"
)

func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	name := strings.NewReplacer("/", "_", " ", "_").Replace(t.Name())
	client, err := database.OpenSQLite(fmt.Sprintf("file:%s?mode=memory&cache=shared", name))
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(func() { _ = database.Close(client) })

	if err := database.Migrate(client.WithContext(context.Background())); err != nil {
		t.Fatalf("create schema: %v", err)
	}
	if err := repository.EnsureAuthorizationState(t.Context(), client); err != nil {
		t.Fatal(err)
	}
	return client
}

type countingLoader struct {
	calls  atomic.Int32
	status string
}

func (l *countingLoader) GetStatusByID(context.Context, string) (string, error) {
	l.calls.Add(1)
	return l.status, nil
}

func (l *countingLoader) callCount() int32 { return l.calls.Load() }

type cacheFixture struct {
	cache  *auth.Cache
	loader *countingLoader
	client *gorm.DB
	ctx    context.Context
}

func newCacheFixture(t *testing.T) *cacheFixture {
	t.Helper()

	client := newTestDB(t)
	loader := &countingLoader{status: "active"}
	cache := auth.NewUserStatusCacher(loader, cacher.NewMemoryCache(cacher.MemoryConfig{}), time.Minute)

	app := &Application{DB: client, UserStatusCache: cache}
	app.registerUserStatusCacheHook()

	return &cacheFixture{cache: cache, loader: loader, client: client, ctx: context.Background()}
}

func (f *cacheFixture) createUser(t *testing.T, id string) {
	t.Helper()
	if err := f.client.Create(&model.User{ID: id, Username: id}).Error; err != nil {
		t.Fatalf("create user %s: %v", id, err)
	}
}

func (f *cacheFixture) prime(t *testing.T, id string) {
	t.Helper()
	before := f.loader.callCount()
	if _, err := f.cache.Get(f.ctx, id); err != nil {
		t.Fatalf("prime cache for %s: %v", id, err)
	}
	if got := f.loader.callCount(); got != before+1 {
		t.Fatalf("loader calls = %d, want %d after priming %s", got, before+1, id)
	}
}

func TestUserStatusCacheHook_InvalidatesAfterCommit(t *testing.T) {
	f := newCacheFixture(t)
	f.createUser(t, "u1")
	f.prime(t, "u1")

	// 提交前不得失效，避免并发请求用旧值回填。
	err := repository.NewUnitOfWork(f.client).Do(f.ctx, func(ctx context.Context) error {
		if err := repository.NewUserRepository(f.client).UpdateWithAuthorization(ctx, &domain.User{ID: "u1", Username: "u1", Status: "inactive"}); err != nil {
			return err
		}
		if _, err := f.cache.Get(f.ctx, "u1"); err != nil {
			return err
		}
		if got := f.loader.callCount(); got != 1 {
			t.Fatalf("invalidated before commit: %d", got)
		}
		f.loader.status = "inactive"
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	status, err := f.cache.Get(f.ctx, "u1")
	if err != nil {
		t.Fatalf("get after commit: %v", err)
	}
	if status != "inactive" {
		t.Fatalf("status after commit = %q, want %q (cache was not invalidated)", status, "inactive")
	}
	if got := f.loader.callCount(); got != 2 {
		t.Fatalf("loader calls after commit = %d, want 2", got)
	}
}

func TestUserStatusCacheHook_DoesNotInvalidateOnRollback(t *testing.T) {
	f := newCacheFixture(t)
	f.createUser(t, "u1")
	f.prime(t, "u1")

	rollback := errors.New("rollback")
	err := repository.NewUnitOfWork(f.client).Do(f.ctx, func(ctx context.Context) error {
		if err := repository.NewUserRepository(f.client).UpdateWithAuthorization(ctx, &domain.User{ID: "u1", Username: "u1", Status: "inactive"}); err != nil {
			return err
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatal(err)
	}

	if _, err := f.cache.Get(f.ctx, "u1"); err != nil {
		t.Fatalf("get after rollback: %v", err)
	}
	if got := f.loader.callCount(); got != 1 {
		t.Fatalf("cache invalidated on rollback: loader calls = %d, want 1", got)
	}
}

func TestUserStatusCacheHook_InvalidatesBulkTargets(t *testing.T) {
	f := newCacheFixture(t)
	f.createUser(t, "u1")
	f.createUser(t, "u2")
	f.prime(t, "u1")
	f.prime(t, "u2")
	if got := f.loader.callCount(); got != 2 {
		t.Fatalf("loader calls after priming = %d, want 2", got)
	}

	if err := f.client.Model(&model.User{}).Where("status = ?", "active").Update("status", "inactive").Error; err != nil {
		t.Fatalf("bulk update: %v", err)
	}

	for _, id := range []string{"u1", "u2"} {
		if _, err := f.cache.Get(f.ctx, id); err != nil {
			t.Fatalf("get %s after bulk update: %v", id, err)
		}
	}
	if got := f.loader.callCount(); got != 4 {
		t.Fatalf("bulk update did not invalidate all matched users: loader calls = %d, want 4", got)
	}
}
