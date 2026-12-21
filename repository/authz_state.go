package repository

import (
	"context"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"shadmin/internal/constants"
	"shadmin/internal/model"
)

func EnsureAuthorizationState(ctx context.Context, client *gorm.DB) error {
	db := clientFromContext(ctx, client)
	var n int64
	if err := db.Model(&model.AuthzState{}).Where("id = ?", constants.AuthorizationStateID).Count(&n).Error; err != nil {
		return fmt.Errorf("check authorization state: %w", err)
	}
	if n != 0 {
		return nil
	}
	return db.Clauses(clause.OnConflict{DoNothing: true}).Create(&model.AuthzState{ID: constants.AuthorizationStateID}).Error
}

// WithAuthorizationTx serializes permission changes on one row and advances
// its generation exactly once, even inside a larger unit of work.
func WithAuthorizationTx(ctx context.Context, client *gorm.DB, mutate func(context.Context, *gorm.DB) error) error {
	return withTransaction(ctx, client, func(ctx context.Context, tx *gorm.DB) error {
		state := ctx.Value(txKey{}).(*txState)
		if !state.bumped {
			if err := BumpAuthorizationGeneration(ctx, tx); err != nil {
				return err
			}
			state.bumped = true
		}
		return mutate(ctx, tx)
	})
}

func BumpAuthorizationGeneration(ctx context.Context, tx *gorm.DB) error {
	result := tx.WithContext(ctx).Model(&model.AuthzState{}).Where("id = ?", constants.AuthorizationStateID).Update("generation", gorm.Expr("generation + 1"))
	if err := affected(result, gorm.ErrRecordNotFound); err != nil {
		return fmt.Errorf("advance authorization generation: %w", err)
	}
	return nil
}

func CurrentAuthorizationGeneration(ctx context.Context, client *gorm.DB) (int64, error) {
	var state model.AuthzState
	if err := clientFromContext(ctx, client).Take(&state, "id = ?", constants.AuthorizationStateID).Error; err != nil {
		return 0, fmt.Errorf("read authorization generation: %w", err)
	}
	return state.Generation, nil
}
