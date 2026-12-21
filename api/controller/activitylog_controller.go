package controller

import (
	"net/http"
	"shadmin/domain"

	"github.com/gin-gonic/gin"
)

type ActivityLogController struct{ Usecase domain.ActivityLogUseCase }

// List godoc
// @Summary List operation and audit events
// @Tags Activity Logs
// @Security BearerAuth
// @Produce json
// @Param page query int false "Page"
// @Param page_size query int false "Page size (1–100)"
// @Param keyword query string false "Actor, ID, IP or route"
// @Param method query string false "HTTP method"
// @Param audit query bool false "Filter by audit flag"
// @Param result query string false "Result" Enums(success,failed,denied)
// @Param start_time query string false "Inclusive start (RFC3339)"
// @Param end_time query string false "Exclusive end (RFC3339)"
// @Success 200 {object} domain.Response{data=domain.ActivityLogPagedResult}
// @Router /system/activity-logs [get]
func (ac *ActivityLogController) List(c *gin.Context) {
	var f domain.ActivityLogFilter
	if !MustBindQuery(c, &f) {
		return
	}
	if f.Page < 0 || f.Page > 10000000 || f.PageSize < 0 || f.PageSize > 100 || (f.Start != nil && f.End != nil && !f.Start.Before(*f.End)) {
		c.JSON(http.StatusBadRequest, domain.RespError("分页参数或时间范围无效"))
		return
	}
	result, err := ac.Usecase.List(c.Request.Context(), f)
	if err != nil {
		RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, domain.RespSuccess(result))
}

// Summary godoc
// @Summary Daily operation counts for the last 30 UTC days
// @Tags Activity Logs
// @Security BearerAuth
// @Produce json
// @Success 200 {object} domain.Response{data=[]domain.ActivityDay}
// @Router /system/activity-logs/summary [get]
func (ac *ActivityLogController) Summary(c *gin.Context) {
	result, err := ac.Usecase.Summary(c.Request.Context())
	if err != nil {
		RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, domain.RespSuccess(result))
}
