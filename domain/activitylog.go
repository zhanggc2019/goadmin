package domain

import (
	"context"
	"time"
)

type ActivityLog struct {
	ID         string    `json:"id"`
	OccurredAt time.Time `json:"occurred_at"`
	ActorID    string    `json:"actor_id"`
	ActorName  string    `json:"actor_name"`
	Method     string    `json:"method"`
	Route      string    `json:"route"`
	Source     string    `json:"source"`
	TargetID   string    `json:"target_id"`
	IP         string    `json:"ip"`
	Status     int       `json:"status"`
	DurationMS int64     `json:"duration_ms"`
	Audit      bool      `json:"audit"`
}

type ActivityLogFilter struct {
	QueryParams
	Keyword string     `form:"keyword" binding:"max=100"`
	Method  string     `form:"method" binding:"omitempty,oneof=GET POST PUT DELETE PATCH"`
	Result  string     `form:"result" binding:"omitempty,oneof=success failed denied"`
	Audit   *bool      `form:"audit"`
	Start   *time.Time `form:"start_time"`
	End     *time.Time `form:"end_time"`
}

type ActivityDay struct {
	Day     string `json:"day"`
	Total   int    `json:"total"`
	Audited int    `json:"audited"`
	Failed  int    `json:"failed"`
	Denied  int    `json:"denied"`
}

type ActivityLogPagedResult = PagedResult[*ActivityLog]

type ActivityLogRepository interface {
	Append(context.Context, ActivityLog) error
	Query(context.Context, ActivityLogFilter) (*ActivityLogPagedResult, error)
	Summary(ctx context.Context, firstDay, lastDay string) ([]ActivityDay, error)
}

type ActivityLogUseCase interface {
	Record(context.Context, ActivityLog) error
	List(context.Context, ActivityLogFilter) (*ActivityLogPagedResult, error)
	Summary(context.Context) ([]ActivityDay, error)
}
