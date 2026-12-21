package repository

import (
	"context"

	"gorm.io/gorm"

	"shadmin/domain"
	"shadmin/internal/constants"
	"shadmin/internal/model"
)

type loginLogRepository struct {
	client *gorm.DB
}

func NewLoginLogRepository(client *gorm.DB) domain.LoginLogRepository {
	return &loginLogRepository{
		client: client,
	}
}

func (lr *loginLogRepository) Create(ctx context.Context, log *domain.LoginLog) error {
	status := log.Status
	if status != constants.StatusSuccess {
		status = constants.StatusFailed
	}
	row := model.LoginLog{
		Email:         emptyToNil(log.Email),
		LoginIP:       log.LoginIP,
		UserAgent:     log.UserAgent,
		Browser:       log.Browser,
		OS:            log.OS,
		Device:        log.Device,
		Status:        status,
		Source:        log.Source,
		FailureReason: log.FailureReason,
		LoginTime:     log.LoginTime,
	}
	if err := clientFromContext(ctx, lr.client).Create(&row).Error; err != nil {
		return err
	}
	log.ID, log.Status, log.LoginTime = row.ID, row.Status, row.LoginTime
	return nil
}

func (lr *loginLogRepository) Query(ctx context.Context, filter domain.LoginLogQueryFilter) (*domain.LoginLogPagedResult, error) {
	q := clientFromContext(ctx, lr.client).Model(&model.LoginLog{})
	if filter.Email != "" {
		q = q.Where("email LIKE ? ESCAPE '!'", contains(filter.Email))
	}
	if filter.LoginIP != "" {
		q = q.Where("login_ip LIKE ? ESCAPE '!'", contains(filter.LoginIP))
	}
	if filter.Status != "" {
		q = q.Where("status = ?", filter.Status)
	}
	if filter.Source != "" {
		q = q.Where("source = ?", filter.Source)
	}
	if filter.Browser != "" {
		q = q.Where("browser LIKE ? ESCAPE '!'", contains(filter.Browser))
	}
	if filter.OS != "" {
		q = q.Where("os LIKE ? ESCAPE '!'", contains(filter.OS))
	}
	if filter.StartTime != nil {
		q = q.Where("login_time >= ?", *filter.StartTime)
	}
	if filter.EndTime != nil {
		q = q.Where("login_time <= ?", *filter.EndTime)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, err
	}
	if filter.SortBy != "" {
		q = q.Order(ApplySorting(filter.SortBy, filter.Order, map[string]string{"email": "email", "login_ip": "login_ip", "status": "status"}, "login_time"))
	} else {
		q = q.Order("login_time DESC")
	}
	offset, limit := filter.Paginate()
	var logs []model.LoginLog
	if err := q.Order("id DESC").Offset(offset).Limit(limit).Find(&logs).Error; err != nil {
		return nil, err
	}

	result := make([]*domain.LoginLog, 0, len(logs))
	for _, log := range logs {
		domainLog := &domain.LoginLog{
			ID:            log.ID,
			Email:         derefString(log.Email),
			LoginIP:       log.LoginIP,
			UserAgent:     log.UserAgent,
			Browser:       log.Browser,
			OS:            log.OS,
			Device:        log.Device,
			Status:        log.Status,
			Source:        log.Source,
			FailureReason: log.FailureReason,
			LoginTime:     log.LoginTime,
		}
		result = append(result, domainLog)
	}

	return domain.NewPagedResult(result, int(total), filter.Page, filter.PageSize), nil
}

func (lr *loginLogRepository) ClearAll(ctx context.Context) error {
	return clientFromContext(ctx, lr.client).Where("1 = 1").Delete(&model.LoginLog{}).Error
}
