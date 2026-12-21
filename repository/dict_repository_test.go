package repository

import (
	"context"
	"errors"
	"testing"

	"gorm.io/gorm"

	"shadmin/domain"
	"shadmin/internal/model"
)

func createDictTypeForTest(t *testing.T, repo domain.DictRepository, code string) *domain.DictType {
	t.Helper()
	dictType := &domain.DictType{Code: code, Name: code, Status: domain.StatusActive}
	if err := repo.CreateType(context.Background(), dictType); err != nil {
		t.Fatalf("create dict type %s: %v", code, err)
	}
	return dictType
}

func TestDictRepositoryMapsWriteTimeConflicts(t *testing.T) {
	for _, operation := range []string{"create", "update"} {
		for _, field := range []string{"label", "value"} {
			t.Run(operation+"/"+field, func(t *testing.T) {
				client := newAuthorizationStateTestClient(t)
				repo := NewDictRepository(client)
				ctx := context.Background()
				dictType := createDictTypeForTest(t, repo, "write_conflict")
				item := &domain.DictItem{TypeID: dictType.ID, Label: "new-label", Value: "new-value", Status: domain.StatusActive}
				var initialCount int64
				if operation == "update" {
					item.Label, item.Value = "old-label", "old-value"
					if err := repo.CreateItem(ctx, item); err != nil {
						t.Fatal(err)
					}
					initialCount = 1
				}

				inserted := false
				inject := func(tx *gorm.DB) {
					if inserted || tx.Statement.Table != "dict_items" {
						return
					}
					inserted = true
					label, value := "other-label", "other-value"
					if field == "label" {
						label = "new-label"
					} else {
						value = "new-value"
					}
					// Inject a collision immediately before the write in the same transaction.
					failure := tx.Session(&gorm.Session{NewDB: true}).Create(&model.DictItem{TypeID: dictType.ID, Label: label, Value: value}).Error
					if failure != nil {
						tx.AddError(failure)
					}
				}
				if operation == "create" {
					client.Callback().Create().Before("gorm:create").Register("test:conflict", inject)
				} else {
					client.Callback().Update().Before("gorm:update").Register("test:conflict", inject)
				}

				var err error
				if operation == "create" {
					err = repo.CreateItem(ctx, item)
				} else {
					label, value := "new-label", "new-value"
					err = repo.UpdateItem(ctx, item.ID, domain.UpdateDictItemRequest{Label: &label, Value: &value})
				}
				wantErr := domain.ErrDictItemLabelExists
				if field == "value" {
					wantErr = domain.ErrDictItemValueExists
				}
				if !inserted || !errors.Is(err, wantErr) {
					t.Fatalf("write error = %v, injected = %v; want %v", err, inserted, wantErr)
				}
				var count int64
				if err := client.Model(&model.DictItem{}).Count(&count).Error; err != nil || count != initialCount {
					t.Fatalf("items after rollback = %d, err = %v; want %d", count, err, initialCount)
				}
			})
		}
	}
}

// 重复 label 映射为领域错误（409）。
func TestDictRepositoryRejectsDuplicateLabel(t *testing.T) {
	client := newAuthorizationStateTestClient(t)
	repo := NewDictRepository(client)
	ctx := context.Background()

	dictType := createDictTypeForTest(t, repo, "payment_status")
	first := &domain.DictItem{
		TypeID: dictType.ID, Label: "已支付", Value: "paid", Status: domain.StatusActive,
	}
	if err := repo.CreateItem(ctx, first); err != nil {
		t.Fatalf("create first item: %v", err)
	}

	duplicate := &domain.DictItem{
		TypeID: dictType.ID, Label: "已支付", Value: "settled", Status: domain.StatusActive,
	}
	if err := repo.CreateItem(ctx, duplicate); !errors.Is(err, domain.ErrDictItemLabelExists) {
		t.Fatalf("create with duplicate label = %v; want ErrDictItemLabelExists", err)
	}

	second := &domain.DictItem{
		TypeID: dictType.ID, Label: "未支付", Value: "unpaid", Status: domain.StatusActive,
	}
	if err := repo.CreateItem(ctx, second); err != nil {
		t.Fatalf("create second item: %v", err)
	}

	renameToDuplicate := "已支付"
	err := repo.UpdateItem(ctx, second.ID, domain.UpdateDictItemRequest{Label: &renameToDuplicate})
	if !errors.Is(err, domain.ErrDictItemLabelExists) {
		t.Fatalf("update to duplicate label = %v; want ErrDictItemLabelExists", err)
	}

	sameLabel := "未支付"
	if err := repo.UpdateItem(ctx, second.ID, domain.UpdateDictItemRequest{Label: &sameLabel}); err != nil {
		t.Fatalf("update to same label: %v", err)
	}
}
