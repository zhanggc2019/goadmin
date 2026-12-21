package bootstrap

import (
	"gorm.io/gorm"

	"shadmin/internal/model"
	"shadmin/repository"
)

func (app *Application) registerAuthorizationGenerationHook() {
	if app.CasbinScheduler == nil {
		return
	}
	app.DB.Callback().Update().After("gorm:commit_or_rollback_transaction").Register("shadmin:sync_authz", func(tx *gorm.DB) {
		if tx.Error == nil && tx.RowsAffected > 0 && tx.Statement.Table == "authz_states" {
			repository.AfterCommit(tx.Statement.Context, app.CasbinScheduler.TriggerSync)
		}
	})
}

func (app *Application) registerUserStatusCacheHook() {
	const key = "shadmin:changed_users"
	before := func(tx *gorm.DB) {
		if tx.Error != nil || tx.Statement.Table != "users" {
			return
		}
		if u, ok := tx.Statement.Model.(*model.User); ok && u.ID != "" {
			tx.InstanceSet(key, []string{u.ID})
			return
		}
		// Resolve bulk targets before the predicate or the rows disappear.
		q := tx.Session(&gorm.Session{NewDB: true}).Model(&model.User{})
		if where, ok := tx.Statement.Clauses["WHERE"]; ok {
			q = q.Clauses(where.Expression)
		}
		var ids []string
		if err := q.Pluck("id", &ids).Error; err != nil {
			tx.AddError(err)
			return
		}
		tx.InstanceSet(key, ids)
	}
	after := func(tx *gorm.DB) {
		if tx.Error != nil || tx.RowsAffected == 0 {
			return
		}
		targets, ok := tx.InstanceGet(key)
		if !ok {
			return
		}
		repository.AfterCommit(tx.Statement.Context, func() {
			for _, id := range targets.([]string) {
				app.UserStatusCache.Invalidate(id)
			}
		})
	}
	callbacks := app.DB.Callback()
	callbacks.Update().Before("gorm:update").Register(key, before)
	callbacks.Delete().Before("gorm:delete").Register(key, before)
	callbacks.Update().After("gorm:commit_or_rollback_transaction").Register("shadmin:invalidate_users", after)
	callbacks.Delete().After("gorm:commit_or_rollback_transaction").Register("shadmin:invalidate_users", after)
}
