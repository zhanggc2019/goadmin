package database

import (
	"os"
	"path/filepath"
	"testing"

	"gorm.io/gorm"

	"shadmin/internal/model"
)

func TestMigrate(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		name := "new"
		if legacy {
			name = "upgrade"
		}
		t.Run(name, func(t *testing.T) {
			db, err := OpenSQLite(filepath.Join(t.TempDir(), "admin.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer Close(db)
			if legacy {
				ddl, err := os.ReadFile("testdata/legacy.sql")
				if err != nil {
					t.Fatal(err)
				}
				if err = db.Exec(string(ddl)).Error; err != nil {
					t.Fatal(err)
				}
			} else if err = Migrate(db); err != nil {
				t.Fatal(err)
			}
			for _, q := range []string{
				"INSERT INTO users(id,username,created_at,updated_at) VALUES('u','legacy',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP)",
				"INSERT INTO roles(id,name,created_at,updated_at) VALUES('r','legacy',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP)",
				"INSERT INTO menus(id,name,created_at,updated_at) VALUES('m','legacy',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP)",
				"INSERT INTO api_resources(id,method,path,handler,created_at,updated_at) VALUES('a','GET','/example','handler',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP)",
				"INSERT INTO user_roles VALUES('u','r')", "INSERT INTO role_menus VALUES('r','m')", "INSERT INTO menu_api_resources VALUES('m','a')",
				"ALTER TABLE users ADD COLUMN extra TEXT", "UPDATE users SET extra='preserve'", "DROP INDEX user_email",
			} {
				if err = db.Exec(q).Error; err != nil {
					t.Fatalf("%s: %v", q, err)
				}
			}
			for range 2 {
				if err = Migrate(db); err != nil {
					t.Fatal(err)
				}
			}
			var u model.User
			if err = db.Preload("Roles.Menus.APIResources").Take(&u, "id = ?", "u").Error; err != nil {
				t.Fatal(err)
			}
			if len(u.Roles) != 1 || len(u.Roles[0].Menus) != 1 || len(u.Roles[0].Menus[0].APIResources) != 1 || u.Roles[0].Menus[0].APIResources[0].ID != "a" {
				t.Fatal("permission graph lost")
			}
			var extra string
			if err = db.Raw("SELECT extra FROM users").Scan(&extra).Error; err != nil || extra != "preserve" || !db.Migrator().HasIndex(&u, "user_email") {
				t.Fatalf("lost column or index: %q %v", extra, err)
			}
			if err = db.Create(&model.UserRole{UserID: "u", RoleID: "missing"}).Error; err == nil {
				t.Fatal("missing role accepted")
			}
			if err = db.Delete(&model.Role{ID: "r"}).Error; err != nil {
				t.Fatal(err)
			}
			assertEmpty(t, db, &model.UserRole{})
			assertEmpty(t, db, &model.RoleMenu{})
		})
	}
}

func assertEmpty(t *testing.T, db *gorm.DB, m any) {
	t.Helper()
	var n int64
	if err := db.Model(m).Count(&n).Error; err != nil || n != 0 {
		t.Fatalf("%T count %d: %v", m, n, err)
	}
}
