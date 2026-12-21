package usecase

import (
	"context"
	"strings"
	"time"

	"shadmin/domain"
)

type activityLogUsecase struct {
	repo    domain.ActivityLogRepository
	timeout time.Duration
}

func NewActivityLogUsecase(repo domain.ActivityLogRepository, timeout time.Duration) domain.ActivityLogUseCase {
	return &activityLogUsecase{repo: repo, timeout: timeout}
}

func (uc *activityLogUsecase) Record(ctx context.Context, event domain.ActivityLog) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), min(uc.timeout, 2*time.Second))
	defer cancel()
	return uc.repo.Append(ctx, event)
}

func (uc *activityLogUsecase) List(ctx context.Context, f domain.ActivityLogFilter) (*domain.ActivityLogPagedResult, error) {
	ctx, cancel := context.WithTimeout(ctx, uc.timeout)
	defer cancel()
	f.Keyword = strings.TrimSpace(f.Keyword)
	return uc.repo.Query(ctx, f)
}

func (uc *activityLogUsecase) Summary(ctx context.Context) ([]domain.ActivityDay, error) {
	ctx, cancel := context.WithTimeout(ctx, uc.timeout)
	defer cancel()
	now := time.Now().UTC()
	const window = 30
	start := now.AddDate(0, 0, 1-window)
	rows, err := uc.repo.Summary(ctx, start.Format(time.DateOnly), now.Format(time.DateOnly))
	if err != nil {
		return nil, err
	}
	byDay := make(map[string]domain.ActivityDay, len(rows))
	for _, row := range rows {
		byDay[row.Day] = row
	}
	days := make([]domain.ActivityDay, window)
	for i := range days {
		key := start.AddDate(0, 0, i).Format(time.DateOnly)
		days[i] = byDay[key]
		days[i].Day = key
	}
	return days, nil
}
