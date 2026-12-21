package controller

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"shadmin/domain"
)

type activityReader struct {
	domain.ActivityLogUseCase
	got domain.ActivityLogFilter
}

func (r *activityReader) List(_ context.Context, f domain.ActivityLogFilter) (*domain.ActivityLogPagedResult, error) {
	r.got = f
	return domain.NewPagedResult([]*domain.ActivityLog{}, 0, f.Page, f.PageSize), nil
}
func TestActivityLogFilters(t *testing.T) {
	r := new(activityReader)
	ac := ActivityLogController{Usecase: r}
	router := gin.New()
	router.GET("/events", ac.List)
	for q, status := range map[string]int{
		"page_size=101": 400, "page=-1": 400, "result=invalid": 400, "method=invalid": 400, "start_time=invalid": 400,
		"start_time=2026-05-02T00:00:00Z&end_time=2026-05-01T00:00:00Z":                                                 400,
		"keyword=test&page=2&page_size=20&audit=false&result=denied&method=POST&start_time=2026-01-01T00:00:00%2B08:00": 200,
	} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("GET", "/events?"+q, nil))
		if w.Code != status {
			t.Errorf("%s = %d %s", q, w.Code, w.Body.String())
		}
	}
	f := r.got
	if f.Page != 2 || f.PageSize != 20 || f.Keyword != "test" || f.Result != "denied" || f.Audit == nil || *f.Audit || f.Method != "POST" || f.Start == nil || f.Start.UTC().Format(time.RFC3339) != "2025-12-31T16:00:00Z" {
		t.Fatalf("bad filters: %+v", f)
	}
}
