package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"shadmin/domain"
	"shadmin/internal/model"
)

type deviceAuthRepository struct {
	client *gorm.DB
}

func NewDeviceAuthRepository(client *gorm.DB) domain.DeviceAuthRepository {
	return &deviceAuthRepository{client: client}
}

func deviceAuthSessionToDomain(s *model.DeviceAuthSession) *domain.DeviceAuthSession {
	if s == nil {
		return nil
	}

	session := &domain.DeviceAuthSession{
		ID:              s.ID,
		DeviceCode:      s.DeviceCode,
		UserCode:        s.UserCode,
		ClientID:        s.ClientID,
		ClientName:      s.ClientName,
		Status:          string(s.Status),
		UserID:          s.UserID,
		Interval:        s.Interval,
		InvalidAttempts: s.InvalidAttempts,
		ExpiresAt:       s.ExpiresAt,
		CreatedAt:       s.CreatedAt,
		UpdatedAt:       s.UpdatedAt,
	}
	session.LastPolledAt, session.AuthorizedAt, session.ConsumedAt = s.LastPolledAt, s.AuthorizedAt, s.ConsumedAt
	return session
}

func (r *deviceAuthRepository) Create(ctx context.Context, s *domain.DeviceAuthSession) error {
	row := model.DeviceAuthSession{
		DeviceCode:      s.DeviceCode,
		UserCode:        s.UserCode,
		ClientID:        s.ClientID,
		ClientName:      s.ClientName,
		Status:          s.Status,
		UserID:          s.UserID,
		Interval:        s.Interval,
		InvalidAttempts: s.InvalidAttempts,
		ExpiresAt:       s.ExpiresAt,
		AuthorizedAt:    s.AuthorizedAt,
		ConsumedAt:      s.ConsumedAt,
		LastPolledAt:    s.LastPolledAt,
	}
	if err := clientFromContext(ctx, r.client).Create(&row).Error; err != nil {
		if isUniqueConstraintError(err) {
			return domain.ErrDeviceCodeConflict
		}
		return err
	}
	*s = *deviceAuthSessionToDomain(&row)
	return nil
}

func (r *deviceAuthRepository) sessions(ctx context.Context) *gorm.DB {
	return clientFromContext(ctx, r.client).Model(&model.DeviceAuthSession{})
}

func readSession(q *gorm.DB) (*domain.DeviceAuthSession, error) {
	var row model.DeviceAuthSession
	err := q.Take(&row).Error
	if notFound(err) {
		return nil, domain.ErrDeviceInvalidCode
	}
	if err != nil {
		return nil, err
	}
	return deviceAuthSessionToDomain(&row), nil
}

func (r *deviceAuthRepository) GetByDeviceCode(ctx context.Context, code string) (*domain.DeviceAuthSession, error) {
	return readSession(r.sessions(ctx).Where("device_code = ?", code))
}

func (r *deviceAuthRepository) GetByUserCode(ctx context.Context, code string) (*domain.DeviceAuthSession, error) {
	return readSession(r.sessions(ctx).Where("user_code = ?", code))
}

func (r *deviceAuthRepository) MarkAuthorized(ctx context.Context, code, userID string, now time.Time) error {
	result := r.sessions(ctx).Where("user_code = ? AND status = ? AND expires_at > ?", code, "pending", now).Updates(map[string]any{"status": "authorized", "user_id": userID, "authorized_at": now})
	return affected(result, domain.ErrDeviceInvalidCode)
}

func (r *deviceAuthRepository) ConsumeAuthorized(ctx context.Context, code string, now time.Time) (*domain.DeviceAuthSession, error) {
	result := r.sessions(ctx).Where("device_code = ? AND status = ? AND expires_at > ?", code, "authorized", now).Updates(map[string]any{"status": "consumed", "consumed_at": now})
	if err := affected(result, domain.ErrDeviceConsumed); err != nil {
		return nil, err
	}
	return r.GetByDeviceCode(ctx, code)
}

func (r *deviceAuthRepository) UpdatePollState(ctx context.Context, code string, at time.Time, interval int) error {
	return r.sessions(ctx).Where("device_code = ?", code).Updates(map[string]any{"last_polled_at": at, "interval": interval}).Error
}

func (r *deviceAuthRepository) IncrementInvalidAttempts(ctx context.Context, code string) (*domain.DeviceAuthSession, error) {
	if err := r.sessions(ctx).Where("user_code = ?", code).Update("invalid_attempts", gorm.Expr("invalid_attempts + 1")).Error; err != nil {
		return nil, err
	}
	return r.GetByUserCode(ctx, code)
}

func (r *deviceAuthRepository) Deny(ctx context.Context, code string) error {
	return r.sessions(ctx).Where("user_code = ? AND status = ?", code, "pending").Update("status", "denied").Error
}

func (r *deviceAuthRepository) Expire(ctx context.Context, code string, now time.Time) error {
	return r.sessions(ctx).Where("device_code = ? AND status IN ? AND expires_at <= ?", code, []string{"pending", "authorized"}, now).Update("status", "expired").Error
}

func (r *deviceAuthRepository) DeleteExpired(ctx context.Context, now time.Time) error {
	return r.sessions(ctx).Where("expires_at < ?", now.Add(-time.Hour)).Delete(&model.DeviceAuthSession{}).Error
}
