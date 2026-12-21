package repository

import (
	"context"
	"testing"

	"shadmin/domain"
	"shadmin/internal/model"
)

func TestCreateWithRolesReturnsAndPersistsRoleIDs(t *testing.T) {
	client := newAuthorizationStateTestClient(t)
	ctx := context.Background()

	createdRole := &model.Role{Name: domain.RoleNameViewer, IsSystem: true, Status: domain.RoleStatusActive}
	err := client.WithContext(ctx).Create(createdRole).Error
	if err != nil {
		t.Fatalf("create viewer role: %v", err)
	}

	user := &domain.User{
		Username: "oauth-user",
		Status:   domain.UserStatusActive,
	}
	if err := NewUserRepository(client).CreateWithRoles(ctx, user, []string{createdRole.ID}); err != nil {
		t.Fatalf("create user with viewer role: %v", err)
	}
	if len(user.Roles) != 1 || user.Roles[0] != createdRole.ID {
		t.Fatalf("returned role IDs = %v, want [%s]", user.Roles, createdRole.ID)
	}
	if !user.IsActive {
		t.Fatal("user with a role should be marked active")
	}

	var persisted model.User
	err = client.Take(&persisted, "id = ?", user.ID).Error
	if err != nil {
		t.Fatalf("query created user: %v", err)
	}
	var roleIDs []string
	err = client.Model(&model.UserRole{}).Where("user_id = ?", persisted.ID).Pluck("role_id", &roleIDs).Error
	if err != nil {
		t.Fatalf("query persisted user roles: %v", err)
	}
	if len(roleIDs) != 1 || roleIDs[0] != createdRole.ID {
		t.Fatalf("persisted role IDs = %v, want [%s]", roleIDs, createdRole.ID)
	}
}
