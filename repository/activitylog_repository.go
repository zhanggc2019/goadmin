package repository

import (
	"context"
	"time"

	"shadmin/domain"
	"shadmin/ent"
	"shadmin/ent/activitylog"
)

type activityLogRepository struct{ client *ent.Client }

func NewActivityLogRepository(client *ent.Client) domain.ActivityLogRepository {
	return &activityLogRepository{client: client}
}

func (r *activityLogRepository) Append(ctx context.Context, event domain.ActivityLog) error {
	at := event.OccurredAt.UTC()
	return clientFromContext(ctx, r.client).ActivityLog.Create().
		SetOccurredAt(at).SetDay(at.Format(time.DateOnly)).
		SetActorID(event.ActorID).SetActorName(event.ActorName).
		SetMethod(event.Method).SetRoute(event.Route).SetTargetID(event.TargetID).
		SetSource(event.Source).SetIP(event.IP).SetStatus(event.Status).SetDurationMs(event.DurationMS).
		SetAudit(event.Audit).Exec(ctx)
}

func (r *activityLogRepository) Query(ctx context.Context, f domain.ActivityLogFilter) (*domain.ActivityLogPagedResult, error) {
	q := clientFromContext(ctx, r.client).ActivityLog.Query()
	if k := f.Keyword; k != "" {
		q.Where(activitylog.Or(activitylog.ActorNameContainsFold(k), activitylog.ActorIDEQ(k),
			activitylog.TargetIDEQ(k), activitylog.IDEQ(k), activitylog.IPContains(k), activitylog.RouteContainsFold(k)))
	}
	if f.Method != "" {
		q.Where(activitylog.MethodEQ(f.Method))
	}
	if f.Audit != nil {
		q.Where(activitylog.AuditEQ(*f.Audit))
	}
	switch f.Result {
	case "success":
		q.Where(activitylog.StatusLT(400))
	case "failed":
		q.Where(activitylog.StatusGTE(400))
	case "denied":
		q.Where(activitylog.StatusIn(401, 403))
	}
	if f.Start != nil {
		q.Where(activitylog.OccurredAtGTE(f.Start.UTC()))
	}
	if f.End != nil {
		q.Where(activitylog.OccurredAtLT(f.End.UTC()))
	}
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}
	offset, limit := f.Paginate()
	rows, err := q.Order(ent.Desc(activitylog.FieldOccurredAt, activitylog.FieldID)).Offset(offset).Limit(limit).All(ctx)
	if err != nil {
		return nil, err
	}
	list := make([]*domain.ActivityLog, 0, len(rows))
	for _, row := range rows {
		list = append(list, &domain.ActivityLog{
			ID: row.ID, OccurredAt: row.OccurredAt, ActorID: row.ActorID, ActorName: row.ActorName,
			Method: row.Method, Source: row.Source, Route: row.Route, TargetID: row.TargetID, IP: row.IP,
			Status: row.Status, DurationMS: row.DurationMs, Audit: row.Audit,
		})
	}
	return domain.NewPagedResult(list, total, f.Page, f.PageSize), nil
}

func (r *activityLogRepository) Summary(ctx context.Context, firstDay, lastDay string) ([]domain.ActivityDay, error) {
	var groups []struct {
		Day    string
		Audit  bool
		Status int
		Count  int
	}
	err := clientFromContext(ctx, r.client).ActivityLog.Query().
		Where(activitylog.DayGTE(firstDay), activitylog.DayLTE(lastDay)).
		Order(ent.Asc(activitylog.FieldDay)).
		GroupBy(activitylog.FieldDay, activitylog.FieldAudit, activitylog.FieldStatus).
		Aggregate(ent.Count()).Scan(ctx, &groups)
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
