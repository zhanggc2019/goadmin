package repository

import (
	"errors"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"shadmin/internal/model"
)

// isUniqueConstraintOn matches SQLite columns or the PostgreSQL/MySQL index name.
// Inspect the key, not the duplicate value, which may contain another index name.
func isUniqueConstraintOn(err error, columns, index string) bool {
	if !isUniqueConstraintError(err) {
		return false
	}
	message := strings.ToLower(err.Error())
	if strings.Contains(message, "unique constraint failed: "+columns) ||
		strings.Contains(message, `unique constraint "`+index+`"`) {
		return true
	}
	if pos := strings.LastIndex(message, "for key '"); pos >= 0 {
		key, _, _ := strings.Cut(message[pos+len("for key '"):], "'")
		return key == index || strings.HasSuffix(key, "."+index)
	}
	return false
}

func emptyToNil(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// ApplySorting only emits columns selected by the repository.
func ApplySorting(sortBy, order string, fields map[string]string, fallback string) clause.OrderByColumn {
	if name, ok := fields[sortBy]; ok {
		fallback = name
	}
	return clause.OrderByColumn{Column: clause.Column{Name: fallback}, Desc: order == "desc"}
}

func notFound(err error) bool { return errors.Is(err, gorm.ErrRecordNotFound) }
func affected(result *gorm.DB, missing error) error {
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return missing
	}
	return nil
}

func exists(q *gorm.DB) (bool, error) {
	var n int64
	err := q.Count(&n).Error
	return n > 0, err
}

func isUniqueConstraintError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return errors.Is(err, gorm.ErrDuplicatedKey) || strings.Contains(msg, "unique constraint") || strings.Contains(msg, "duplicate key") || strings.Contains(msg, "duplicate entry")
}

// Match literal text, even if a filter contains SQL wildcard characters.
func contains(s string) string {
	return "%" + strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(s) + "%"
}

// Replace only junction rows. Association saves must never create missing
// users, roles, menus or resources. The caller owns the transaction.
func replaceLinks[T any](tx *gorm.DB, where string, id string, links []T) error {
	if err := tx.Where(where, id).Delete(new(T)).Error; err != nil {
		return err
	}
	if len(links) == 0 {
		return nil
	}
	return tx.CreateInBatches(&links, 200).Error
}

func setUserRoles(tx *gorm.DB, id string, ids []string) error {
	links := make([]model.UserRole, len(ids))
	for i, r := range ids {
		links[i] = model.UserRole{UserID: id, RoleID: r}
	}
	return replaceLinks(tx, "user_id = ?", id, links)
}

func setRoleMenus(tx *gorm.DB, id string, ids []string) error {
	links := make([]model.RoleMenu, len(ids))
	for i, m := range ids {
		links[i] = model.RoleMenu{RoleID: id, MenuID: m}
	}
	return replaceLinks(tx, "role_id = ?", id, links)
}

func setMenuResources(tx *gorm.DB, id string, ids []string) error {
	links := make([]model.MenuAPIResource, len(ids))
	for i, a := range ids {
		links[i] = model.MenuAPIResource{MenuID: id, APIResourceID: a}
	}
	return replaceLinks(tx, "menu_id = ?", id, links)
}

func mapSlice[E any, D any](ents []*E, convert func(*E) *D) []*D {
	result := make([]*D, 0, len(ents))
	for _, e := range ents {
		result = append(result, convert(e))
	}
	return result
}

func buildTree[T any](
	nodes []T,
	id func(T) string,
	parentID func(T) *string,
	setChildren func(*T, []T),
) []T {
	childrenByParent := make(map[string][]T, len(nodes))
	roots := make([]T, 0)
	for _, n := range nodes {
		p := parentID(n)
		if p == nil || *p == "" {
			roots = append(roots, n)
			continue
		}
		childrenByParent[*p] = append(childrenByParent[*p], n)
	}

	// 保留输入中的子节点顺序。
	var attach func(T) T
	attach = func(n T) T {
		kids := childrenByParent[id(n)]
		children := make([]T, 0, len(kids))
		for _, kid := range kids {
			children = append(children, attach(kid))
		}
		setChildren(&n, children)
		return n
	}

	for i := range roots {
		roots[i] = attach(roots[i])
	}
	return roots
}
