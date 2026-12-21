package repository

import (
	"context"

	"gorm.io/gorm"

	"shadmin/domain"
)

type unitOfWork struct{ client *gorm.DB }

func NewUnitOfWork(client *gorm.DB) domain.UnitOfWork { return &unitOfWork{client} }
func (u *unitOfWork) Do(ctx context.Context, fn func(context.Context) error) error {
	return withTransaction(ctx, u.client, func(ctx context.Context, _ *gorm.DB) error { return fn(ctx) })
}

type txKey struct{}
type txState struct {
	tx          *gorm.DB
	bumped      bool
	afterCommit []func()
}

func clientFromContext(ctx context.Context, fallback *gorm.DB) *gorm.DB {
	if s, ok := ctx.Value(txKey{}).(*txState); ok {
		return s.tx.WithContext(ctx)
	}
	return fallback.WithContext(ctx)
}

func withTransaction(ctx context.Context, db *gorm.DB, fn func(context.Context, *gorm.DB) error) error {
	if s, ok := ctx.Value(txKey{}).(*txState); ok {
		return fn(ctx, s.tx.WithContext(ctx))
	}
	s := &txState{}
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		s.tx = tx
		txCtx := context.WithValue(ctx, txKey{}, s)
		return fn(txCtx, tx.WithContext(txCtx))
	})
	if err != nil {
		return err
	}
	for _, notify := range s.afterCommit {
		notify()
	}
	return nil
}

// AfterCommit is called after GORM's implicit write transaction. When a unit
// of work owns the transaction, defer notification until the outer commit.
func AfterCommit(ctx context.Context, notify func()) {
	if s, ok := ctx.Value(txKey{}).(*txState); ok {
		s.afterCommit = append(s.afterCommit, notify)
		return
	}
	notify()
}
