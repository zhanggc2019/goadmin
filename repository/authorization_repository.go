package repository

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"shadmin/domain"
	"shadmin/internal/model"
)

type authorizationRepository struct {
	client *gorm.DB
}

func NewAuthorizationRepository(client *gorm.DB) domain.AuthorizationSource {
	return &authorizationRepository{client: client}
}

func (r *authorizationRepository) Generation(ctx context.Context) (int64, error) {
	return CurrentAuthorizationGeneration(ctx, r.client)
}

func (r *authorizationRepository) ActiveUserRoles(ctx context.Context) ([]domain.UserRoleBinding, error) {
	var users []model.User
	err := clientFromContext(ctx, r.client).Select("id").Where("status = ?", "active").Preload("Roles", "status = ?", "active").Find(&users).Error
	if err != nil {
		return nil, fmt.Errorf("query active user-role relationships: %w", err)
	}

	bindings := make([]domain.UserRoleBinding, 0, len(users))
	for _, u := range users {
		b := domain.UserRoleBinding{UserID: u.ID}
		for _, r := range u.Roles {
			b.RoleIDs = append(b.RoleIDs, r.ID)
		}
		bindings = append(bindings, b)
	}
	return bindings, nil
}

func (r *authorizationRepository) ActiveRoles(ctx context.Context) ([]domain.AuthorizedRole, error) {
	var roles []model.Role
	err := clientFromContext(ctx, r.client).Where("status = ?", "active").Preload("Menus.APIResources").Find(&roles).Error
	if err != nil {
		return nil, fmt.Errorf("query active role permissions: %w", err)
	}

	result := make([]domain.AuthorizedRole, 0, len(roles))
	for _, ro := range roles {
		ar := domain.AuthorizedRole{ID: ro.ID, Name: ro.Name}
		for _, m := range ro.Menus {
			for _, res := range m.APIResources {
				ar.Resources = append(ar.Resources, domain.AuthorizedResource{
					Method:   res.Method,
					Path:     res.Path,
					IsPublic: res.IsPublic,
				})
			}
		}
		result = append(result, ar)
	}
	return result, nil
}
