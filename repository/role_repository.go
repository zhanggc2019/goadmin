package repository

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"shadmin/domain"
	"shadmin/internal/model"
)

type roleRepository struct {
	client *gorm.DB
}

func NewRoleRepository(client *gorm.DB) domain.RoleRepository {
	return &roleRepository{
		client: client,
	}
}

func (rr *roleRepository) convertRoleToDomain(role *model.Role) *domain.Role {
	if role == nil {
		return nil
	}

	domainRole := &domain.Role{
		ID:        role.ID,
		Name:      role.Name,
		IsSystem:  role.IsSystem,
		Sequence:  role.Sequence,
		Status:    role.Status,
		CreatedAt: role.CreatedAt,
		UpdatedAt: role.UpdatedAt,
	}

	if role.Menus != nil {
		menuIDs := make([]string, len(role.Menus))
		for i, menu := range role.Menus {
			menuIDs[i] = menu.ID
		}
		domainRole.MenuIDs = menuIDs
	}

	return domainRole
}

func (rr *roleRepository) Create(ctx context.Context, role *domain.Role) error {
	row := model.Role{Name: role.Name, Sequence: role.Sequence, Status: role.Status}
	err := WithAuthorizationTx(ctx, rr.client, func(_ context.Context, tx *gorm.DB) error {
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
		return setRoleMenus(tx, row.ID, role.MenuIDs)
	})
	if isUniqueConstraintOn(err, "roles.name", "role_name") {
		return domain.ErrRoleNameExists
	}
	if err != nil {
		return err
	}
	role.ID, role.CreatedAt, role.UpdatedAt = row.ID, row.CreatedAt, row.UpdatedAt
	return nil
}

func (rr *roleRepository) roles(ctx context.Context) *gorm.DB {
	return clientFromContext(ctx, rr.client).Preload("Menus")
}

func (rr *roleRepository) list(q *gorm.DB) ([]*domain.Role, error) {
	var rows []*model.Role
	if err := q.Order("sequence").Order("id").Find(&rows).Error; err != nil {
		return nil, err
	}
	return mapSlice(rows, rr.convertRoleToDomain), nil
}

func (rr *roleRepository) Fetch(ctx context.Context) ([]*domain.Role, error) {
	return rr.list(rr.roles(ctx))
}

func (rr *roleRepository) get(q *gorm.DB) (*domain.Role, error) {
	var row model.Role
	if err := q.Take(&row).Error; err != nil {
		if notFound(err) {
			return nil, domain.ErrRoleNotFound
		}
		return nil, err
	}
	return rr.convertRoleToDomain(&row), nil
}

func (rr *roleRepository) GetByID(ctx context.Context, id string) (*domain.Role, error) {
	return rr.get(rr.roles(ctx).Where("id = ?", id))
}

func (rr *roleRepository) GetByName(ctx context.Context, name string) (*domain.Role, error) {
	return rr.get(rr.roles(ctx).Where("name = ?", name))
}

func (rr *roleRepository) GetByIDs(ctx context.Context, ids []string) ([]*domain.Role, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	return rr.list(rr.roles(ctx).Where("id IN ?", ids))
}

func (rr *roleRepository) ExistsByName(ctx context.Context, name string) (bool, error) {
	return exists(clientFromContext(ctx, rr.client).Model(&model.Role{}).Where("name = ?", name))
}

func (rr *roleRepository) Update(ctx context.Context, role *domain.Role) error {
	row := model.Role{ID: role.ID}
	err := WithAuthorizationTx(ctx, rr.client, func(_ context.Context, tx *gorm.DB) error {
		result := tx.Model(&row).Where("id = ?", role.ID).Updates(map[string]any{"name": role.Name, "sequence": role.Sequence, "status": role.Status})
		if err := affected(result, domain.ErrRoleNotFound); err != nil {
			return err
		}
		return setRoleMenus(tx, role.ID, role.MenuIDs)
	})
	if isUniqueConstraintOn(err, "roles.name", "role_name") {
		return domain.ErrRoleNameExists
	}
	if err == nil {
		role.UpdatedAt = row.UpdatedAt
	}
	return err
}

func (rr *roleRepository) DeleteIfUnused(ctx context.Context, id, name string) error {
	return WithAuthorizationTx(ctx, rr.client, func(_ context.Context, tx *gorm.DB) error {
		var n int64
		if err := tx.Model(&model.UserRole{}).Where("role_id = ?", id).Count(&n).Error; err != nil {
			return err
		}
		if n > 0 {
			return fmt.Errorf("%w: role %s still assigned to %d users", domain.ErrRoleInUse, name, n)
		}
		return affected(tx.Delete(&model.Role{}, "id = ?", id), domain.ErrRoleNotFound)
	})
}
