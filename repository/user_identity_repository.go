package repository

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"shadmin/domain"
	"shadmin/internal/model"
)

type userIdentityRepository struct {
	client *gorm.DB
}

func NewUserIdentityRepository(client *gorm.DB) domain.UserIdentityRepository {
	return &userIdentityRepository{client: client}
}

func userIdentityToDomain(a *model.UserIdentity) *domain.UserIdentity {
	if a == nil {
		return nil
	}
	return &domain.UserIdentity{
		ID:              a.ID,
		UserID:          a.UserID,
		Provider:        a.Provider,
		ProviderSubject: a.ProviderSubject,
		CreatedAt:       a.CreatedAt,
		UpdatedAt:       a.UpdatedAt,
	}
}

// FindByProviderAndSubject 未找到时返回 (nil, nil)。
func (r *userIdentityRepository) FindByProviderAndSubject(ctx context.Context, provider, subject string) (*domain.UserIdentity, error) {
	if provider == "" || subject == "" {
		return nil, nil
	}

	var a model.UserIdentity
	err := clientFromContext(ctx, r.client).Take(&a, "provider = ? AND provider_subject = ?", provider, subject).Error
	if err != nil {
		if notFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("query user identity: %w", err)
	}
	return userIdentityToDomain(&a), nil
}

// Upsert 按 (provider, provider_subject) 写入；已存在时只更新 user_id。
func (r *userIdentityRepository) Upsert(ctx context.Context, account *domain.UserIdentity) error {
	if account == nil {
		return fmt.Errorf("user identity is nil")
	}
	if account.Provider == "" || account.ProviderSubject == "" {
		return fmt.Errorf("provider and provider_subject are required")
	}

	db := clientFromContext(ctx, r.client)
	var row model.UserIdentity
	err := db.Take(&row, "provider = ? AND provider_subject = ?", account.Provider, account.ProviderSubject).Error
	switch {
	case notFound(err):
		row = model.UserIdentity{UserID: account.UserID, Provider: account.Provider, ProviderSubject: account.ProviderSubject}
		err = db.Create(&row).Error
		if isUniqueConstraintError(err) {
			return fmt.Errorf("%w: %w", domain.ErrUserIdentityConflict, err)
		}
	case err == nil:
		err = affected(db.Model(&row).Update("user_id", account.UserID), gorm.ErrRecordNotFound)
	}
	if err != nil {
		return fmt.Errorf("save user identity: %w", err)
	}
	account.ID, account.CreatedAt, account.UpdatedAt = row.ID, row.CreatedAt, row.UpdatedAt
	return nil
}
