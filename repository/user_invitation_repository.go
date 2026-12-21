package repository

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"shadmin/domain"
	"shadmin/internal/constants"
	"shadmin/internal/model"
)

type userInvitationRepository struct {
	client *gorm.DB
}

func NewUserInvitationRepository(client *gorm.DB) domain.UserInvitationRepository {
	return &userInvitationRepository{client: client}
}

func (r *userInvitationRepository) CreateOrRotate(ctx context.Context, account *domain.User, invitation *domain.UserInvitation, roleIDs []string) (*domain.User, error) {
	if account == nil || invitation == nil || account.InvitedAt == nil {
		return nil, fmt.Errorf("user, invited_at, and invitation are required")
	}

	var savedUser *domain.User
	err := WithAuthorizationTx(ctx, r.client, func(txCtx context.Context, tx *gorm.DB) error {
		var count int64
		if err := tx.Model(&model.Role{}).Where("id IN ? AND status = ?", roleIDs, constants.StatusActive).Count(&count).Error; err != nil {
			return err
		}
		if len(roleIDs) == 0 || int(count) != len(roleIDs) {
			return domain.ErrInvitationRoleInvalid
		}
		var stored model.User
		err := tx.Where("LOWER(email) = LOWER(?) AND source = ?", account.Email, constants.UserSourceLocal).Take(&stored).Error
		switch {
		case notFound(err):
			stored = model.User{
				Username:  account.Username,
				Email:     &account.Email,
				Source:    constants.UserSourceLocal,
				Status:    constants.UserStatusInvited,
				InvitedAt: account.InvitedAt,
				InvitedBy: account.InvitedBy,
			}
			if err = tx.Create(&stored).Error; isUniqueConstraintError(err) {
				return domain.ErrUserAlreadyExists
			}
			if err != nil {
				return err
			}
		case err != nil:
			return err
		default:
			if stored.Status != constants.UserStatusInvited || stored.IsAdmin {
				return domain.ErrUserAlreadyExists
			}
			if err = tx.Model(&stored).Updates(map[string]any{"invited_at": account.InvitedAt, "invited_by": account.InvitedBy}).Error; err != nil {
				return err
			}
			if err = tx.Model(&model.UserInvitation{}).Where("user_id = ? AND accepted_at IS NULL AND revoked_at IS NULL", stored.ID).Update("revoked_at", invitation.CreatedAt).Error; err != nil {
				return err
			}
		}
		if err = setUserRoles(tx, stored.ID, roleIDs); err != nil {
			return err
		}
		invitation.UserID = stored.ID
		if err = tx.Create(&model.UserInvitation{
			UserID:    stored.ID,
			TokenHash: invitation.TokenHash,
			ExpiresAt: invitation.ExpiresAt,
			CreatedBy: invitation.CreatedBy,
			CreatedAt: invitation.CreatedAt,
		}).Error; err != nil {
			return err
		}

		savedUser = &domain.User{
			ID:        stored.ID,
			Username:  stored.Username,
			Email:     account.Email,
			Source:    string(stored.Source),
			Status:    string(stored.Status),
			Roles:     append([]string(nil), roleIDs...),
			InvitedAt: account.InvitedAt,
			InvitedBy: account.InvitedBy,
			CreatedAt: stored.CreatedAt,
			UpdatedAt: stored.UpdatedAt,
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("create user invitation: %w", err)
	}
	return savedUser, nil
}

func (r *userInvitationRepository) Accept(ctx context.Context, tokenHash, username, passwordHash string, now time.Time) error {
	return WithAuthorizationTx(ctx, r.client, func(txCtx context.Context, tx *gorm.DB) error {
		var inv model.UserInvitation
		err := tx.Take(&inv, "token_hash = ?", tokenHash).Error
		if notFound(err) {
			return domain.ErrInvalidInvitation
		}
		if err != nil {
			return err
		}
		if !now.Before(inv.ExpiresAt) {
			return domain.ErrInvalidInvitation
		}
		consume := tx.Model(&inv).Where("accepted_at IS NULL AND revoked_at IS NULL").Update("accepted_at", now)
		if err := affected(consume, domain.ErrInvalidInvitation); err != nil {
			return err
		}
		result := tx.Model(&model.User{ID: inv.UserID}).Where("id = ? AND status = ?", inv.UserID, constants.UserStatusInvited).Updates(map[string]any{
			"username": username,
			"password": passwordHash,
			"status":   constants.UserStatusActive,
		})
		if isUniqueConstraintError(result.Error) {
			return domain.ErrUsernameExists
		}
		return affected(result, domain.ErrInvalidInvitation)
	})
}
