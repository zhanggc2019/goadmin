package repository

import (
	"context"
	"testing"
	"time"

	"shadmin/domain"
)

func TestActivityLogQueryAndSummary(t *testing.T) {
	ctx := context.Background()
	repo := NewActivityLogRepository(newAuthorizationStateTestClient(t))
	at := time.Date(2026, 1, 1, 23, 58, 0, 0, time.UTC)
	for i, status := range []int{200, 403, 500, 201} {
		err := repo.Append(ctx, domain.ActivityLog{
			OccurredAt: at.Add(time.Duration(i) * time.Minute), ActorName: "Alice", ActorID: "id", IP: "127.0.0.1",
			Method: "POST", Route: "/system/test", Status: status, Audit: status >= 400,
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	days, err := repo.Summary(ctx, "2026-01-01", "2026-01-02")
	if err != nil || len(days) != 2 || days[0] != (domain.ActivityDay{Day: "2026-01-01", Total: 2, Audited: 1, Failed: 1, Denied: 1}) || days[1].Failed != 1 || days[1].Denied != 0 {
		t.Fatalf("bad summary %+v %v", days, err)
	}
	audit := true
	f := domain.ActivityLogFilter{Keyword: "ali", Method: "POST", Audit: &audit, Result: "failed", QueryParams: domain.QueryParams{Page: 2, PageSize: 1}}
	got, err := repo.Query(ctx, f)
	if err != nil || got.Total != 2 || len(got.List) != 1 || got.List[0].Status != 403 {
		t.Fatalf("bad page %+v %v", got, err)
	}
	end := at.Add(2 * time.Minute)
	got, err = repo.Query(ctx, domain.ActivityLogFilter{Start: &at, End: &end, Result: "denied", Keyword: "127.0"})
	if err != nil || got.Total != 1 || got.List[0].Status != 403 {
		t.Fatalf("bad denied filter %+v %v", got, err)
	}
	got, err = repo.Query(ctx, domain.ActivityLogFilter{Start: &end, Result: "success"})
	if err != nil || got.Total != 1 || got.List[0].Status != 201 {
		t.Fatalf("bad time range %+v %v", got, err)
	}
}
