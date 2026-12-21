package repository

import (
	"context"

	"gorm.io/gorm"

	"shadmin/domain"
	"shadmin/internal/constants"
	"shadmin/internal/model"
)

type departmentRepository struct {
	client *gorm.DB
}

func NewDepartmentRepository(client *gorm.DB) domain.DepartmentRepository {
	return &departmentRepository{client: client}
}

func (r *departmentRepository) Create(ctx context.Context, dept *domain.Department) error {
	d := model.Department{
		Name:     dept.Name,
		Sequence: dept.Sequence,
		Leader:   dept.Leader,
		Phone:    dept.Phone,
		Email:    dept.Email,
		Status:   dept.Status,
		ParentID: dept.ParentID,
	}
	err := clientFromContext(ctx, r.client).Create(&d).Error
	if err != nil {
		if isDepartmentNameConflict(err) {
			return domain.ErrDepartmentNameExists
		}
		return err
	}
	dept.ID = d.ID
	dept.CreatedAt = d.CreatedAt
	dept.UpdatedAt = d.UpdatedAt
	return nil
}

func (r *departmentRepository) GetByID(ctx context.Context, id string) (*domain.Department, error) {
	d := &model.Department{}
	err := clientFromContext(ctx, r.client).Take(d, "id = ?", id).Error
	if err != nil {
		if notFound(err) {
			return nil, domain.ErrDepartmentNotFound
		}
		return nil, err
	}
	return departmentToDomain(d), nil
}

func (r *departmentRepository) FetchTree(ctx context.Context) ([]domain.Department, error) {
	var depts []*model.Department
	err := clientFromContext(ctx, r.client).Order("sequence").Find(&depts).Error
	if err != nil {
		return nil, err
	}

	var all []domain.Department
	for _, d := range depts {
		all = append(all, *departmentToDomain(d))
	}
	return buildTree(all,
		func(d domain.Department) string { return d.ID },
		func(d domain.Department) *string { return d.ParentID },
		func(d *domain.Department, children []domain.Department) { d.Children = children },
	), nil
}

func (r *departmentRepository) FetchList(ctx context.Context, filter domain.DepartmentQueryFilter) ([]domain.Department, error) {
	q := clientFromContext(ctx, r.client)
	if filter.Name != "" {
		q = q.Where("name LIKE ? ESCAPE '!'", contains(filter.Name))
	}
	if filter.Status != "" {
		q = q.Where("status = ?", filter.Status)
	}
	if k := filter.Keyword; k != "" {
		q = q.Where("(name LIKE ? ESCAPE '!' OR leader LIKE ? ESCAPE '!')", contains(k), contains(k))
	}
	var depts []*model.Department
	err := q.Order("sequence").Find(&depts).Error
	if err != nil {
		return nil, err
	}

	var result []domain.Department
	for _, d := range depts {
		result = append(result, *departmentToDomain(d))
	}
	return result, nil
}

func (r *departmentRepository) Update(ctx context.Context, dept *domain.Department) error {
	d := model.Department{ID: dept.ID}
	values := map[string]any{
		"name":      dept.Name,
		"sequence":  dept.Sequence,
		"leader":    dept.Leader,
		"phone":     dept.Phone,
		"email":     dept.Email,
		"status":    dept.Status,
		"parent_id": dept.ParentID,
	}
	err := affected(clientFromContext(ctx, r.client).Model(&d).Where("id = ?", dept.ID).Updates(values), domain.ErrDepartmentNotFound)
	if err != nil {
		if isDepartmentNameConflict(err) {
			return domain.ErrDepartmentNameExists
		}
		return err
	}
	dept.UpdatedAt = d.UpdatedAt
	return nil
}

func isDepartmentNameConflict(err error) bool {
	return isUniqueConstraintOn(err, "departments.name, departments.parent_id", "department_name_parent_id")
}

func (r *departmentRepository) Delete(ctx context.Context, id string) error {
	return affected(clientFromContext(ctx, r.client).Delete(&model.Department{}, "id = ?", id), domain.ErrDepartmentNotFound)
}

func (r *departmentRepository) HasChildren(ctx context.Context, id string) (bool, error) {
	return exists(clientFromContext(ctx, r.client).Model(&model.Department{}).Where("parent_id = ?", id))
}

func (r *departmentRepository) HasUsers(ctx context.Context, id string) (bool, error) {
	return exists(clientFromContext(ctx, r.client).Model(&model.User{}).Where("department_id = ?", id))
}

func (r *departmentRepository) GetAllChildrenIDs(ctx context.Context, id string) ([]string, error) {
	var all []model.Department
	err := clientFromContext(ctx, r.client).Select("id", "parent_id", "status").Find(&all).Error
	if err != nil {
		return nil, err
	}

	childMap := make(map[string][]string)
	for _, d := range all {
		if d.ParentID != nil {
			childMap[*d.ParentID] = append(childMap[*d.ParentID], d.ID)
		}
	}

	var ids []string
	var collect func(parentID string)
	collect = func(parentID string) {
		for _, cid := range childMap[parentID] {
			ids = append(ids, cid)
			collect(cid)
		}
	}
	collect(id)
	return ids, nil
}

func (r *departmentRepository) HasActiveChildren(ctx context.Context, id string) (bool, error) {
	var all []model.Department
	err := clientFromContext(ctx, r.client).Select("id", "parent_id", "status").Find(&all).Error
	if err != nil {
		return false, err
	}

	childMap := make(map[string][]string)
	statusMap := make(map[string]string)
	for _, d := range all {
		statusMap[d.ID] = string(d.Status)
		if d.ParentID != nil {
			childMap[*d.ParentID] = append(childMap[*d.ParentID], d.ID)
		}
	}

	var hasActive bool
	var walk func(parentID string)
	walk = func(parentID string) {
		for _, cid := range childMap[parentID] {
			if statusMap[cid] == constants.StatusActive {
				hasActive = true
				return
			}
			walk(cid)
		}
	}
	walk(id)
	return hasActive, nil
}

func departmentToDomain(d *model.Department) *domain.Department {
	return &domain.Department{
		ID:        d.ID,
		ParentID:  d.ParentID,
		Name:      d.Name,
		Sequence:  d.Sequence,
		Leader:    d.Leader,
		Phone:     d.Phone,
		Email:     d.Email,
		Status:    string(d.Status),
		CreatedAt: d.CreatedAt,
		UpdatedAt: d.UpdatedAt,
	}
}
