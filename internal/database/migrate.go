package database

import (
	"fmt"

	"gorm.io/gorm"

	"shadmin/internal/model"
)

// Migrate is deliberately additive. Rewriting types or constraints can rebuild
// SQLite tables and discard columns managed by an installation. Use reviewed,
// versioned SQL for those changes. Parents precede child and association tables.
func Migrate(db *gorm.DB) error {
	models := []any{
		&model.AuthzState{},
		&model.Department{},
		&model.User{},
		&model.Role{},
		&model.Menu{},
		&model.APIResource{},
		&model.UserRole{},
		&model.RoleMenu{},
		&model.MenuAPIResource{},
		&model.UserIdentity{},
		&model.UserInvitation{},
		&model.DictType{},
		&model.DictItem{},
		&model.DeviceAuthSession{},
		&model.LoginLog{},
		&model.ActivityLog{},
	}
	for _, m := range models {
		if err := addMissing(db, m); err != nil {
			return fmt.Errorf("migrate %T: %w", m, err)
		}
	}
	return nil
}

func addMissing(db *gorm.DB, m any) error {
	migrator := db.Migrator()
	if !migrator.HasTable(m) {
		return migrator.CreateTable(m)
	}
	stmt := &gorm.Statement{DB: db}
	if err := stmt.Parse(m); err != nil {
		return err
	}
	columns, err := migrator.ColumnTypes(m)
	if err != nil {
		return err
	}
	existing := make(map[string]bool, len(columns))
	for _, c := range columns {
		existing[c.Name()] = true
	}
	for _, col := range stmt.Schema.DBNames {
		if !existing[col] {
			if err := migrator.AddColumn(m, col); err != nil {
				return err
			}
		}
	}
	for _, index := range stmt.Schema.ParseIndexes() {
		if !migrator.HasIndex(m, index.Name) {
			if err := migrator.CreateIndex(m, index.Name); err != nil {
				return err
			}
		}
	}
	return nil
}
