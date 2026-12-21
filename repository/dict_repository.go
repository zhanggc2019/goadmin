package repository

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"shadmin/domain"
	"shadmin/internal/constants"
	"shadmin/internal/model"
)

type dictRepository struct {
	client *gorm.DB
}

func NewDictRepository(client *gorm.DB) domain.DictRepository {
	return &dictRepository{
		client: client,
	}
}

func (dr *dictRepository) convertDictTypeToDomain(row *model.DictType) *domain.DictType {
	if row == nil {
		return nil
	}

	return &domain.DictType{
		ID:        row.ID,
		Code:      row.Code,
		Name:      row.Name,
		Status:    row.Status,
		Remark:    row.Remark,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

func (dr *dictRepository) convertDictItemToDomain(item *model.DictItem) *domain.DictItem {
	if item == nil {
		return nil
	}

	return &domain.DictItem{
		ID:        item.ID,
		TypeID:    item.TypeID,
		Label:     item.Label,
		Value:     item.Value,
		Sort:      item.Sort,
		IsDefault: item.IsDefault,
		Status:    item.Status,
		Color:     item.Color,
		Remark:    item.Remark,
		CreatedAt: item.CreatedAt,
		UpdatedAt: item.UpdatedAt,
	}
}

func (dr *dictRepository) CreateType(ctx context.Context, d *domain.DictType) error {
	row := model.DictType{Code: d.Code, Name: d.Name, Status: d.Status, Remark: d.Remark}
	err := clientFromContext(ctx, dr.client).Create(&row).Error
	if isUniqueConstraintError(err) {
		return domain.ErrDictTypeCodeExists
	}
	if err == nil {
		*d = *dr.convertDictTypeToDomain(&row)
	}
	return err
}

func (dr *dictRepository) getType(q *gorm.DB) (*domain.DictType, error) {
	var row model.DictType
	err := q.Take(&row).Error
	if notFound(err) {
		return nil, domain.ErrDictTypeNotFound
	}
	if err != nil {
		return nil, err
	}
	return dr.convertDictTypeToDomain(&row), nil
}

func (dr *dictRepository) GetTypeByID(ctx context.Context, id string) (*domain.DictType, error) {
	return dr.getType(clientFromContext(ctx, dr.client).Where("id = ?", id))
}

func (dr *dictRepository) GetTypeByCode(ctx context.Context, code string) (*domain.DictType, error) {
	return dr.getType(clientFromContext(ctx, dr.client).Where("code = ?", code))
}

func (dr *dictRepository) FetchTypes(ctx context.Context, p domain.DictTypeQueryParams) (*domain.PagedResult[*domain.DictType], error) {
	q := clientFromContext(ctx, dr.client).Model(&model.DictType{})
	if p.Code != "" {
		q = q.Where("code LIKE ? ESCAPE '!'", contains(p.Code))
	}
	if p.Name != "" {
		q = q.Where("name LIKE ? ESCAPE '!'", contains(p.Name))
	}
	if p.Status != "" {
		q = q.Where("status = ?", p.Status)
	}
	if p.Keyword != "" {
		q = q.Where("(code LIKE ? ESCAPE '!' OR name LIKE ? ESCAPE '!')", contains(p.Keyword), contains(p.Keyword))
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, err
	}
	if p.SortBy != "" {
		q = q.Order(ApplySorting(p.SortBy, p.Order, map[string]string{"code": "code", "name": "name"}, "created_at"))
	} else {
		q = q.Order("created_at DESC")
	}
	offset, limit := p.Paginate()
	var rows []*model.DictType
	if err := q.Order("id").Offset(offset).Limit(limit).Find(&rows).Error; err != nil {
		return nil, err
	}
	return domain.NewPagedResult(mapSlice(rows, dr.convertDictTypeToDomain), int(total), p.Page, p.PageSize), nil
}

func (dr *dictRepository) UpdateType(ctx context.Context, id string, u domain.UpdateDictTypeRequest) error {
	values := map[string]any{}
	if u.Code != nil {
		values["code"] = *u.Code
	}
	if u.Name != nil {
		values["name"] = *u.Name
	}
	if u.Status != nil {
		values["status"] = *u.Status
	}
	if u.Remark != nil {
		values["remark"] = *u.Remark
	}
	result := clientFromContext(ctx, dr.client).Model(&model.DictType{}).Where("id = ?", id).Updates(values)
	if isUniqueConstraintError(result.Error) {
		return domain.ErrDictTypeCodeExists
	}
	return affected(result, domain.ErrDictTypeNotFound)
}

// Lock the parent before changing default items or deleting a type. SQLite
// serializes writes with BEGIN IMMEDIATE and ignores FOR UPDATE.
func lockType(tx *gorm.DB, id string) error {
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").Take(&model.DictType{}, "id = ?", id).Error
	if notFound(err) {
		return domain.ErrDictTypeNotFound
	}
	return err
}

func (dr *dictRepository) DeleteType(ctx context.Context, id string) error {
	return withTransaction(ctx, dr.client, func(_ context.Context, tx *gorm.DB) error {
		if err := lockType(tx, id); err != nil {
			return err
		}
		used, err := exists(tx.Model(&model.DictItem{}).Where("type_id = ?", id))
		if err != nil {
			return err
		}
		if used {
			return domain.ErrDictTypeHasItems
		}
		return affected(tx.Delete(&model.DictType{}, "id = ?", id), domain.ErrDictTypeNotFound)
	})
}

func clearDefault(tx *gorm.DB, typeID string) error {
	return tx.Model(&model.DictItem{}).Where("type_id = ? AND is_default = ?", typeID, true).Update("is_default", false).Error
}

func (dr *dictRepository) CreateItem(ctx context.Context, item *domain.DictItem) error {
	row := model.DictItem{
		TypeID:    item.TypeID,
		Label:     item.Label,
		Value:     item.Value,
		Sort:      item.Sort,
		IsDefault: item.IsDefault,
		Status:    item.Status,
		Color:     item.Color,
		Remark:    item.Remark,
	}
	err := withTransaction(ctx, dr.client, func(_ context.Context, tx *gorm.DB) error {
		if err := lockType(tx, item.TypeID); err != nil {
			return err
		}
		if item.IsDefault {
			if err := clearDefault(tx, item.TypeID); err != nil {
				return err
			}
		}
		return dictItemWriteError(tx.Create(&row).Error)
	})
	if err == nil {
		*item = *dr.convertDictItemToDomain(&row)
	}
	return err
}

func (dr *dictRepository) GetItemByID(ctx context.Context, id string) (*domain.DictItem, error) {
	var row model.DictItem
	err := clientFromContext(ctx, dr.client).Take(&row, "id = ?", id).Error
	if notFound(err) {
		return nil, domain.ErrDictItemNotFound
	}
	if err != nil {
		return nil, err
	}
	return dr.convertDictItemToDomain(&row), nil
}

func (dr *dictRepository) FetchItems(ctx context.Context, p domain.DictItemQueryParams) (*domain.PagedResult[*domain.DictItem], error) {
	q := clientFromContext(ctx, dr.client).Model(&model.DictItem{})
	if p.TypeID != "" {
		q = q.Where("type_id = ?", p.TypeID)
	} else if p.TypeCode != "" {
		q = q.Where("type_id IN (SELECT id FROM dict_types WHERE code = ?)", p.TypeCode)
	}
	if p.Label != "" {
		q = q.Where("label LIKE ? ESCAPE '!'", contains(p.Label))
	}
	if p.Value != "" {
		q = q.Where("value LIKE ? ESCAPE '!'", contains(p.Value))
	}
	if p.Status != "" {
		q = q.Where("status = ?", p.Status)
	}
	if p.Keyword != "" {
		q = q.Where("(label LIKE ? ESCAPE '!' OR value LIKE ? ESCAPE '!')", contains(p.Keyword), contains(p.Keyword))
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, err
	}
	if p.SortBy != "" {
		q = q.Order(ApplySorting(p.SortBy, p.Order, map[string]string{"label": "label", "value": "value", "sort": "sort"}, "sort"))
	} else {
		q = q.Order("sort, created_at DESC")
	}
	offset, limit := p.Paginate()
	var rows []*model.DictItem
	if err := q.Order("id").Offset(offset).Limit(limit).Find(&rows).Error; err != nil {
		return nil, err
	}
	return domain.NewPagedResult(mapSlice(rows, dr.convertDictItemToDomain), int(total), p.Page, p.PageSize), nil
}

func (dr *dictRepository) UpdateItem(ctx context.Context, id string, u domain.UpdateDictItemRequest) error {
	return withTransaction(ctx, dr.client, func(ctx context.Context, tx *gorm.DB) error {
		values := map[string]any{}
		if u.Label != nil {
			values["label"] = *u.Label
		}
		if u.Value != nil {
			values["value"] = *u.Value
		}
		if u.Sort != nil {
			values["sort"] = *u.Sort
		}
		if u.Status != nil {
			values["status"] = *u.Status
		}
		if u.Color != nil {
			values["color"] = *u.Color
		}
		if u.Remark != nil {
			values["remark"] = *u.Remark
		}
		if u.IsDefault != nil {
			if *u.IsDefault {
				item, err := dr.GetItemByID(ctx, id)
				if err != nil {
					return err
				}
				if err = lockType(tx, item.TypeID); err != nil {
					return err
				}
				if err = clearDefault(tx, item.TypeID); err != nil {
					return err
				}
			}
			values["is_default"] = *u.IsDefault
		}
		result := tx.Model(&model.DictItem{}).Where("id = ?", id).Updates(values)
		return dictItemWriteError(affected(result, domain.ErrDictItemNotFound))
	})
}

func dictItemWriteError(err error) error {
	switch {
	case isUniqueConstraintOn(err, "dict_items.type_id, dict_items.label", "dictitem_type_id_label"):
		return domain.ErrDictItemLabelExists
	case isUniqueConstraintOn(err, "dict_items.type_id, dict_items.value", "dictitem_type_id_value"):
		return domain.ErrDictItemValueExists
	default:
		return err
	}
}

func (dr *dictRepository) DeleteItem(ctx context.Context, id string) error {
	return affected(clientFromContext(ctx, dr.client).Delete(&model.DictItem{}, "id = ?", id), domain.ErrDictItemNotFound)
}

func (dr *dictRepository) GetItemsByTypeCode(ctx context.Context, code, status string) ([]*domain.DictItem, error) {
	if status == "" {
		status = constants.StatusActive
	}
	var rows []*model.DictItem
	err := clientFromContext(ctx, dr.client).Where("type_id IN (SELECT id FROM dict_types WHERE code = ?) AND status = ?", code, status).Order("sort, created_at DESC").Find(&rows).Error
	if err != nil {
		return nil, err
	}
	return mapSlice(rows, dr.convertDictItemToDomain), nil
}
