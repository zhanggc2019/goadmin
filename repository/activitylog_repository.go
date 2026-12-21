package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"shadmin/domain"
	"shadmin/internal/model"
)

type activityLogRepository struct{ client *gorm.DB }

func NewActivityLogRepository(client *gorm.DB) domain.ActivityLogRepository {
	return &activityLogRepository{client: client}
}

func (r *activityLogRepository) Append(ctx context.Context, event domain.ActivityLog) error {
	at := event.OccurredAt.UTC()
	row := model.ActivityLog{
		OccurredAt: at,
		Day:        at.Format(time.DateOnly),
		ActorID:    event.ActorID,
		ActorName:  event.ActorName,
		Method:     event.Method,
		Route:      event.Route,
		TargetID:   event.TargetID,
		Source:     event.Source,
		IP:         event.IP,
		Status:     event.Status,
		DurationMS: event.DurationMS,
		Audit:      event.Audit,
	}
	return clientFromContext(ctx, r.client).Create(&row).Error
}

func (r *activityLogRepository) Query(ctx context.Context, f domain.ActivityLogFilter) (*domain.ActivityLogPagedResult, error) {
	q := clientFromContext(ctx, r.client).Model(&model.ActivityLog{})
	if k := f.Keyword; k != "" {
		like := contains(k)
		q = q.Where("(LOWER(actor_name) LIKE LOWER(?) ESCAPE '!' OR actor_id = ? OR target_id = ? OR id = ? OR ip LIKE ? ESCAPE '!' OR LOWER(route) LIKE LOWER(?) ESCAPE '!')", like, k, k, k, like, like)
	}
	if f.Method != "" {
		q = q.Where("method = ?", f.Method)
	}
	if f.Audit != nil {
		q = q.Where("audit = ?", *f.Audit)
	}
	switch f.Result {
	case "success":
		q = q.Where("status < ?", 400)
	case "failed":
		q = q.Where("status >= ?", 400)
	case "denied":
		q = q.Where("status IN ?", []int{401, 403})
	}
	if f.Start != nil {
		q = q.Where("occurred_at >= ?", f.Start.UTC())
	}
	if f.End != nil {
		q = q.Where("occurred_at < ?", f.End.UTC())
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, err
	}
	offset, limit := f.Paginate()
	var rows []model.ActivityLog
	if err := q.Order("occurred_at DESC, id DESC").Offset(offset).Limit(limit).Find(&rows).Error; err != nil {
		return nil, err
	}

	list := make([]*domain.ActivityLog, 0, len(rows))
	for _, row := range rows {
		list = append(list, &domain.ActivityLog{
			ID: row.ID, OccurredAt: row.OccurredAt, ActorID: row.ActorID, ActorName: row.ActorName,
			Method: row.Method, Source: row.Source, Route: row.Route, TargetID: row.TargetID, IP: row.IP,
			Status: row.Status, DurationMS: row.DurationMS, Audit: row.Audit,
		})
	}
	return domain.NewPagedResult(list, int(total), f.Page, f.PageSize), nil
}

func (r *activityLogRepository) Summary(ctx context.Context, firstDay, lastDay string) ([]domain.ActivityDay, error) {
	var groups []struct {
		Day    string
		Audit  bool
		Status int
		Count  int
	}
	err := clientFromContext(ctx, r.client).Model(&model.ActivityLog{}).Select("day, audit, status, count(*) AS count").Where("day BETWEEN ? AND ?", firstDay, lastDay).Group("day, audit, status").Order("day").Scan(&groups).Error
	if err != nil {
		return nil, err
	}
	days := make([]domain.ActivityDay, 0)
	for _, g := range groups {
		if len(days) == 0 || days[len(days)-1].Day != g.Day {
			days = append(days, domain.ActivityDay{Day: g.Day})
		}
		d := &days[len(days)-1]
		d.Total += g.Count
		if g.Audit {
			d.Audited += g.Count
		}
		if g.Status >= 400 {
			d.Failed += g.Count
		}
		if g.Status == 401 || g.Status == 403 {
			d.Denied += g.Count
		}
	}
	return days, nil
}
