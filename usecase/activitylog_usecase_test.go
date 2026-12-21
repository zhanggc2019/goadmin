package usecase

import (
	"context"
	"testing"
	"time"

	"shadmin/domain"
)

type activityStub struct{ domain.ActivityLogRepository }

func (activityStub) Append(ctx context.Context, _ domain.ActivityLog) error {
	if _, ok := ctx.Deadline(); !ok {
		return context.DeadlineExceeded
	}
	return ctx.Err()
}
func (activityStub) Summary(_ context.Context, first, last string) ([]domain.ActivityDay, error) {
	return []domain.ActivityDay{{Day: first, Total: 2}, {Day: last, Total: 5}}, nil
}
func TestActivityLogCancellationAndGaps(t *testing.T) {
	uc := NewActivityLogUsecase(activityStub{}, 5*time.Second)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := uc.Record(ctx, domain.ActivityLog{}); err != nil {
		t.Fatal(err)
	}
	days, err := uc.Summary(t.Context())
	if err != nil || len(days) != 30 || days[0].Total != 2 || days[29].Total != 5 || days[1].Total != 0 {
		t.Fatalf("summary = %+v, %v", days, err)
	}
	for i := 1; i < len(days); i++ {
		prev, err := time.Parse(time.DateOnly, days[i-1].Day)
		if err != nil || days[i].Day != prev.AddDate(0, 0, 1).Format(time.DateOnly) {
			t.Errorf("missing date: %+v", days[i])
		}
	}
}
