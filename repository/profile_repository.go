package repository

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"shadmin/domain"
	"shadmin/internal/model"
)

type profileRepository struct {
	client *gorm.DB
}

func NewProfileRepository(client *gorm.DB) domain.ProfileRepository {
	return &profileRepository{
		client: client,
	}
}

func (pr *profileRepository) GetByID(ctx context.Context, id, _ string) (*domain.Profile, error) {
	var u model.User
	err := clientFromContext(ctx, pr.client).Omit("password").Take(&u, "id = ?", id).Error
	if err != nil {
		if notFound(err) {
			return nil, domain.ErrUserNotFound
		}
		return nil, fmt.Errorf("get profile by id: %w", err)
	}

	// OIDC 资料已在登录时同步到 users。
	profile := &domain.Profile{
		ID:        u.ID,
		Username:  u.Username,
		Nickname:  u.Nickname,
		Email:     derefString(u.Email),
		Phone:     derefString(u.Phone),
		Bio:       u.Bio,
		Avatar:    u.Avatar,
		Status:    string(u.Status),
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}

	return profile, nil
}

func (pr *profileRepository) UpdateProfile(ctx context.Context, userID string, updateData domain.ProfileUpdate) error {
	changes := map[string]any{}
	if updateData.Name != "" {
		changes["username"] = updateData.Name
	}
	if updateData.Avatar != "" {
		changes["avatar"] = updateData.Avatar
	}
	if updateData.Bio != "" {
		changes["bio"] = updateData.Bio
	}
	return pr.update(ctx, userID, changes)
}

func (pr *profileRepository) UpdatePassword(ctx context.Context, userID, hashedPassword string) error {
	return pr.update(ctx, userID, map[string]any{"password": hashedPassword})
}

func (pr *profileRepository) update(ctx context.Context, id string, values map[string]any) error {
	result := clientFromContext(ctx, pr.client).Model(&model.User{ID: id}).Where("id = ?", id).Updates(values)
	return mapUserUpdateError(affected(result, domain.ErrUserNotFound))
}

func mapUserUpdateError(err error) error {
	switch {
	case err == nil:
		return nil
	case notFound(err):
		return domain.ErrUserNotFound
	case isUniqueConstraintError(err):
		return domain.ErrUserExists
	}
	return err
}

func (pr *profileRepository) GetPasswordHash(ctx context.Context, userID string) (string, error) {
	var u model.User
	err := clientFromContext(ctx, pr.client).Select("password").Take(&u, "id = ?", userID).Error
	if err != nil {
		if notFound(err) {
			return "", domain.ErrUserNotFound
		}
		return "", err
	}
	return derefString(u.Password), nil
}
