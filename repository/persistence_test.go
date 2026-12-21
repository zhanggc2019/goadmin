package repository

import (
	"errors"
	"testing"
	"time"

	"shadmin/domain"
)

func TestDeviceGrantCanOnlyBeConsumedOnce(t *testing.T) {
	ctx := t.Context()
	repo := NewDeviceAuthRepository(newAuthorizationStateTestClient(t))
	now := time.Now().UTC().Truncate(time.Second)
	s := &domain.DeviceAuthSession{DeviceCode: "device", UserCode: "approve", ClientID: "cli", Status: "pending", Interval: 5, ExpiresAt: now.Add(time.Minute)}
	if err := repo.Create(ctx, s); err != nil {
		t.Fatal(err)
	}
	if err := repo.UpdatePollState(ctx, s.DeviceCode, now, 10); err != nil {
		t.Fatal(err)
	}
	if err := repo.MarkAuthorized(ctx, s.UserCode, "u", now); err != nil {
		t.Fatal(err)
	}
	if err := repo.MarkAuthorized(ctx, s.UserCode, "other", now); !errors.Is(err, domain.ErrDeviceInvalidCode) {
		t.Fatalf("replayed authorization: %v", err)
	}
	grant, err := repo.ConsumeAuthorized(ctx, s.DeviceCode, now)
	if err != nil || grant.Status != "consumed" || grant.UserID != "u" || grant.ConsumedAt == nil || grant.Interval != 10 || grant.LastPolledAt == nil {
		t.Fatalf("invalid grant: %+v %v", grant, err)
	}
	if _, err = repo.ConsumeAuthorized(ctx, s.DeviceCode, now); !errors.Is(err, domain.ErrDeviceConsumed) {
		t.Fatalf("replayed grant: %v", err)
	}
}

func TestLocalLoginAndIdentitySeparation(t *testing.T) {
	ctx := t.Context()
	db := newAuthorizationStateTestClient(t)
	users := NewUserRepository(db)
	local := &domain.User{Username: "user_1", Email: "shared@example.test", Password: "hash", Status: "active"}
	external := &domain.User{Username: "userX1", Email: local.Email, Source: "github", Status: "active"}
	for _, u := range []*domain.User{local, external} {
		if err := users.Create(ctx, u); err != nil {
			t.Fatal(err)
		}
	}
	got, err := users.GetByIdentifier(ctx, local.Email)
	if err != nil || got.ID != local.ID || got.Password != "hash" {
		t.Fatalf("wrong local account: %v", err)
	}
	if _, err = users.GetByIdentifier(ctx, external.Username); !errors.Is(err, domain.ErrUserNotFound) {
		t.Fatalf("provider used for password login: %v", err)
	}
	list, err := users.Query(ctx, domain.UserQueryFilter{Keyword: "_", QueryParams: domain.QueryParams{SortBy: "username; INVALID"}})
	if err != nil || list.Total != 1 || len(list.List) != 1 || list.List[0].ID != local.ID || list.List[0].Password != "" {
		t.Fatalf("filter or projection failed: %v", err)
	}
	identities := NewUserIdentityRepository(db)
	account := &domain.UserIdentity{UserID: external.ID, Provider: "github", ProviderSubject: "1234"}
	if err = identities.Upsert(ctx, account); err != nil {
		t.Fatal(err)
	}
	id := account.ID
	if err = identities.Upsert(ctx, account); err != nil {
		t.Fatal(err)
	}
	found, err := identities.FindByProviderAndSubject(ctx, "github", "1234")
	if err != nil || found == nil || found.UserID != external.ID || found.ID != id {
		t.Fatalf("wrong identity mapping: %v", err)
	}
}

func TestLoginLogsFilteringAndCleanup(t *testing.T) {
	ctx := t.Context()
	repo := NewLoginLogRepository(newAuthorizationStateTestClient(t))
	now := time.Now().UTC().Truncate(time.Second)
	for _, status := range []string{"success", "failed"} {
		row := &domain.LoginLog{Email: "user@example.test", Status: status, Source: "shadmin", OS: "Linux", LoginIP: "127.0.0.1", LoginTime: now}
		if err := repo.Create(ctx, row); err != nil {
			t.Fatal(err)
		}
	}
	page, err := repo.Query(ctx, domain.LoginLogQueryFilter{Status: "failed", Source: "shadmin", OS: "Lin", StartTime: &now, EndTime: &now})
	if err != nil || page.Total != 1 || len(page.List) != 1 || page.List[0].Status != "failed" {
		t.Fatalf("query: %+v %v", page, err)
	}
	if err = repo.ClearAll(ctx); err != nil {
		t.Fatal(err)
	}
	page, err = repo.Query(ctx, domain.LoginLogQueryFilter{})
	if err != nil || page.Total != 0 {
		t.Fatalf("cleanup: %+v %v", page, err)
	}
}
