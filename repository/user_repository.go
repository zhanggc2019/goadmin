package repository

import (
	"context"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"shadmin/domain"
	"shadmin/internal/constants"
	"shadmin/internal/model"
)

func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func userToDomain(u *model.User, withPassword bool) *domain.User {
	domainUser := &domain.User{
		ID:           u.ID,
		Username:     u.Username,
		Nickname:     u.Nickname,
		Email:        derefString(u.Email),
		Phone:        derefString(u.Phone),
		Source:       u.Source,
		Avatar:       u.Avatar,
		IsAdmin:      u.IsAdmin,
		Status:       u.Status,
		DepartmentID: u.DepartmentID,
		CreatedAt:    u.CreatedAt,
		UpdatedAt:    u.UpdatedAt,
	}
	if withPassword {
		domainUser.Password = derefString(u.Password)
	}

	if u.Roles != nil {
		var roleIDs []string
		for _, role := range u.Roles {
			roleIDs = append(roleIDs, role.ID)
		}
		domainUser.Roles = roleIDs
		if len(roleIDs) > 0 {
			domainUser.IsActive = true
		}
	}

	if u.Department != nil {
		domainUser.DepartmentName = u.Department.Name
	}

	return domainUser
}

type userRepository struct {
	client *gorm.DB
}

func NewUserRepository(client *gorm.DB) domain.UserRepository {
	return &userRepository{
		client: client,
	}
}

func (ur *userRepository) Create(ctx context.Context, u *domain.User) error {
	return ur.create(ctx, u, nil)
}

func (ur *userRepository) CreateWithRoles(ctx context.Context, u *domain.User, roleIDs []string) error {
	return ur.create(ctx, u, &roleIDs)
}

func (ur *userRepository) create(ctx context.Context, u *domain.User, roleIDs *[]string) error {
	created := model.User{
		Username: u.Username, Nickname: u.Nickname, Email: emptyToNil(u.Email), Phone: emptyToNil(u.Phone), Password: emptyToNil(u.Password),
		Avatar: u.Avatar, Status: u.Status, InvitedAt: u.InvitedAt, InvitedBy: u.InvitedBy, DepartmentID: u.DepartmentID, Source: u.Source,
	}
	err := WithAuthorizationTx(ctx, ur.client, func(_ context.Context, tx *gorm.DB) error {
		if err := tx.Create(&created).Error; err != nil {
			return err
		}
		if roleIDs != nil {
			return setUserRoles(tx, created.ID, *roleIDs)
		}
		return nil
	})

	if err != nil {
		if isUniqueConstraintError(err) {
			return domain.ErrUserExists
		}
		return fmt.Errorf("create user: %w", err)
	}

	u.ID = created.ID
	u.Status = created.Status
	u.CreatedAt = created.CreatedAt
	u.UpdatedAt = created.UpdatedAt
	if roleIDs != nil {
		u.Roles = append([]string(nil), *roleIDs...)
		u.IsActive = len(*roleIDs) > 0
	}
	return nil
}

func (ur *userRepository) Query(ctx context.Context, filter domain.UserQueryFilter) (*domain.UserPagedResult, error) {
	q := clientFromContext(ctx, ur.client).Model(&model.User{})
	if filter.Status != "" {
		q = q.Where("status IN ?", csvValues(filter.Status))
	}
	if filter.Username != "" {
		q = q.Where("username LIKE ? ESCAPE '!'", contains(filter.Username))
	}
	if filter.Email != "" {
		q = q.Where("email LIKE ? ESCAPE '!'", contains(filter.Email))
	}
	if k := strings.TrimSpace(filter.Keyword); k != "" {
		like := contains(k)
		q = q.Where("(username LIKE ? ESCAPE '!' OR nickname LIKE ? ESCAPE '!' OR email LIKE ? ESCAPE '!')", like, like, like)
	}
	if ids := csvValues(filter.Role); len(ids) > 0 {
		q = q.Where("id IN (SELECT user_id FROM user_roles WHERE role_id IN ?)", ids)
	}
	if filter.IsAdmin != nil {
		q = q.Where("is_admin = ?", *filter.IsAdmin)
	}
	if filter.DepartmentID != "" {
		q = q.Where("department_id = ?", filter.DepartmentID)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, err
	}
	if filter.IncludeRoles {
		q = q.Preload("Roles")
	}
	offset, limit := filter.Paginate()
	order := ApplySorting(filter.SortBy, filter.Order, map[string]string{"username": "username", "email": "email"}, "created_at")
	var users []*model.User
	if err := q.Omit("password").Preload("Department").Order(order).Order("id").Offset(offset).Limit(limit).Find(&users).Error; err != nil {
		return nil, err
	}
	result := mapSlice(users, func(u *model.User) *domain.User { return userToDomain(u, false) })
	return domain.NewPagedResult(result, int(total), filter.Page, filter.PageSize), nil
}

func csvValues(s string) []string {
	var result []string
	for item := range strings.SplitSeq(s, ",") {
		if v := strings.TrimSpace(item); v != "" {
			result = append(result, v)
		}
	}
	return result
}

func (ur *userRepository) get(q *gorm.DB) (*domain.User, error) {
	var u model.User
	err := q.Preload("Roles").Preload("Department").Take(&u).Error
	if notFound(err) {
		return nil, domain.ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	return userToDomain(&u, true), nil
}

func (ur *userRepository) GetByIdentifier(ctx context.Context, identifier string) (*domain.User, error) {
	// Local passwords cannot authenticate an account from a different provider.
	return ur.get(clientFromContext(ctx, ur.client).Where("source = ? AND (username = ? OR email = ? OR phone = ?)", constants.UserSourceLocal, identifier, identifier, identifier))
}

func (ur *userRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	return ur.get(clientFromContext(ctx, ur.client).Where("id = ?", id))
}

// Update 仅更新不影响授权的字段。
// Status and role changes must use UpdateWithAuthorization or UpdateWithRoles.
// IsAdmin 仅允许在创建时设置。
func (ur *userRepository) Update(ctx context.Context, u *domain.User) error {
	return ur.update(ctx, u, nil, false)
}

// UpdateWithAuthorization 在同一事务内更新用户并推进授权代数。
func (ur *userRepository) UpdateWithAuthorization(ctx context.Context, u *domain.User) error {
	return ur.update(ctx, u, nil, true)
}

func (ur *userRepository) UpdateWithRoles(ctx context.Context, u *domain.User, roleIDs []string) error {
	return ur.update(ctx, u, &roleIDs, true)
}

func (ur *userRepository) update(ctx context.Context, u *domain.User, roleIDs *[]string, authorizationChanged bool) error {
	updated := model.User{ID: u.ID}
	mutate := func(txCtx context.Context, tx *gorm.DB) error {
		values := map[string]any{
			"username":      u.Username,
			"nickname":      u.Nickname,
			"avatar":        u.Avatar,
			"email":         emptyToNil(u.Email),
			"phone":         emptyToNil(u.Phone),
			"department_id": emptyToNil(derefString(u.DepartmentID)),
		}
		if authorizationChanged {
			values["status"] = u.Status
		} else {
			status, err := ur.GetStatusByID(txCtx, u.ID)
			if err != nil {
				return err
			}
			if status != u.Status {
				return fmt.Errorf("user status changes require UpdateWithAuthorization")
			}
		}
		if u.Password != "" {
			values["password"] = u.Password
		}
		if err := affected(tx.Model(&updated).Where("id = ?", u.ID).Updates(values), domain.ErrUserNotFound); err != nil {
			return err
		}
		if roleIDs != nil {
			return setUserRoles(tx, u.ID, *roleIDs)
		}
		return nil
	}

	var err error
	if authorizationChanged {
		err = WithAuthorizationTx(ctx, ur.client, mutate)
	} else {
		err = withTransaction(ctx, ur.client, mutate)
	}
	if err != nil {
		if notFound(err) {
			return domain.ErrUserNotFound
		}
		if isUniqueConstraintError(err) {
			return domain.ErrUserExists
		}
		return fmt.Errorf("update user: %w", err)
	}

	u.UpdatedAt = updated.UpdatedAt
	return nil
}

// UpdateIdentityProfile 不推进授权代数。
func (ur *userRepository) UpdateIdentityProfile(ctx context.Context, userID, nickname, avatar string) error {
	return mapUserUpdateError(affected(clientFromContext(ctx, ur.client).Model(&model.User{ID: userID}).Where("id = ?", userID).Updates(map[string]any{"nickname": nickname, "avatar": avatar}), domain.ErrUserNotFound))
}

func (ur *userRepository) Delete(ctx context.Context, id string) error {
	return WithAuthorizationTx(ctx, ur.client, func(_ context.Context, tx *gorm.DB) error {
		return affected(tx.Delete(&model.User{ID: id}, "id = ?", id), domain.ErrUserNotFound)
	})
}

func (ur *userRepository) GetStatusByID(ctx context.Context, id string) (string, error) {
	var u model.User
	err := clientFromContext(ctx, ur.client).Select("status").Take(&u, "id = ?", id).Error
	if notFound(err) {
		return "", domain.ErrUserNotFound
	}
	return u.Status, err
}

func (ur *userRepository) GetRoleIDs(ctx context.Context, id string) ([]string, error) {
	var u model.User
	err := clientFromContext(ctx, ur.client).Select("id").Preload("Roles").Take(&u, "id = ?", id).Error
	if notFound(err) {
		return nil, domain.ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(u.Roles))
	for i, r := range u.Roles {
		ids[i] = r.ID
	}
	return ids, nil
}
