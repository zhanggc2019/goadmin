package repository

import (
	"context"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"shadmin/domain"
	"shadmin/internal/model"
)

type menuRepository struct {
	client *gorm.DB
}

func NewMenuRepository(client *gorm.DB) domain.MenuRepository {
	return &menuRepository{
		client: client,
	}
}

func menuToDomain(m *model.Menu) *domain.Menu {
	var apiResourceIDs []string
	for _, apiResource := range m.APIResources {
		apiResourceIDs = append(apiResourceIDs, apiResource.ID)
	}

	return &domain.Menu{
		ID:           m.ID,
		Name:         m.Name,
		Sequence:     m.Sequence,
		Type:         m.Type,
		Path:         emptyToNil(m.Path),
		Icon:         m.Icon,
		Component:    emptyToNil(m.Component),
		RouteName:    emptyToNil(m.RouteName),
		Query:        emptyToNil(m.Query),
		IsFrame:      m.IsFrame,
		Visible:      m.Visible,
		Permissions:  emptyToNil(m.Permissions),
		Status:       m.Status,
		ParentID:     m.ParentID,
		ApiResources: apiResourceIDs,
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt,
	}
}

func (mr *menuRepository) GetMenuTree(ctx context.Context) ([]domain.MenuTreeNode, error) {
	var menus []*model.Menu
	err := clientFromContext(ctx, mr.client).Where("status = ?", domain.MenuStatusActive).Order("sequence").Find(&menus).Error
	if err != nil {
		return nil, err
	}

	var allNodes []domain.MenuTreeNode
	for _, m := range menus {
		node := domain.MenuTreeNode{
			ID:          m.ID,
			Name:        m.Name,
			Sequence:    m.Sequence,
			Type:        m.Type,
			Path:        emptyToNil(m.Path),
			Icon:        m.Icon,
			Component:   emptyToNil(m.Component),
			RouteName:   emptyToNil(m.RouteName),
			Query:       emptyToNil(m.Query),
			IsFrame:     m.IsFrame,
			Visible:     m.Visible,
			Permissions: emptyToNil(m.Permissions),
			Status:      m.Status,
			ParentID:    m.ParentID,
			Children:    []domain.MenuTreeNode{},
		}
		allNodes = append(allNodes, node)
	}

	return buildTree(allNodes,
		func(n domain.MenuTreeNode) string { return n.ID },
		func(n domain.MenuTreeNode) *string { return n.ParentID },
		func(n *domain.MenuTreeNode, children []domain.MenuTreeNode) { n.Children = children },
	), nil
}

// GetMenus 返回全部匹配项，不分页。
func (mr *menuRepository) GetMenus(ctx context.Context, params domain.MenuQueryParams) (*domain.PagedResult[domain.Menu], error) {
	query := clientFromContext(ctx, mr.client)
	if kw := strings.TrimSpace(params.Keyword); kw != "" {
		query = query.Where("name LIKE ? ESCAPE '!' OR path LIKE ? ESCAPE '!'", contains(kw), contains(kw))
	}
	var menus []*model.Menu
	err := query.Preload("APIResources").Order("sequence").Order("created_at").Find(&menus).Error
	if err != nil {
		return nil, err
	}

	result := make([]domain.Menu, 0, len(menus))
	for _, m := range menus {
		result = append(result, *menuToDomain(m))
	}

	return domain.NewPagedResult(result, len(result), 1, max(len(result), 1)), nil
}

func (mr *menuRepository) GetMenuByID(ctx context.Context, id string) (*domain.Menu, error) {
	m := &model.Menu{}
	err := clientFromContext(ctx, mr.client).Preload("APIResources").Take(m, "id = ?", id).Error
	if err != nil {
		if notFound(err) {
			return nil, domain.ErrMenuNotFound
		}
		return nil, err
	}

	return menuToDomain(m), nil
}

func (mr *menuRepository) GetMenuPermissionsByIDs(ctx context.Context, ids []string) ([]*domain.Menu, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	var menus []model.Menu
	err := clientFromContext(ctx, mr.client).Where("id IN ?", ids).Select("id", "type", "permissions").Find(&menus).Error
	if err != nil {
		return nil, err
	}

	result := make([]*domain.Menu, 0, len(menus))
	for _, m := range menus {
		result = append(result, &domain.Menu{
			ID:          m.ID,
			Type:        m.Type,
			Permissions: emptyToNil(m.Permissions),
		})
	}
	return result, nil
}

func (mr *menuRepository) CreateMenu(ctx context.Context, req *domain.CreateMenuRequest) (*domain.Menu, error) {
	row := model.Menu{Name: req.Name, Sequence: req.Sequence, Type: req.Type, Icon: req.Icon, IsFrame: req.IsFrame, Visible: req.Visible, Status: req.Status, ParentID: req.ParentID,
		Path: derefString(req.Path), Component: derefString(req.Component), RouteName: derefString(req.RouteName), Query: derefString(req.Query), Permissions: derefString(req.Permissions)}
	err := WithAuthorizationTx(ctx, mr.client, func(_ context.Context, tx *gorm.DB) error {
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
		return setMenuResources(tx, row.ID, req.ApiResources)
	})
	if err != nil {
		return nil, err
	}
	return mr.GetMenuByID(ctx, row.ID)
}

func (mr *menuRepository) UpdateMenu(ctx context.Context, id string, req *domain.UpdateMenuRequest) (*domain.Menu, error) {
	err := WithAuthorizationTx(ctx, mr.client, func(_ context.Context, tx *gorm.DB) error {
		values := map[string]any{
			"name":     req.Name,
			"sequence": req.Sequence,
			"type":     req.Type,
			"icon":     req.Icon,
			"is_frame": req.IsFrame,
			"visible":  req.Visible,
			"status":   req.Status,
		}
		for key, val := range map[string]*string{
			"path":        req.Path,
			"component":   req.Component,
			"route_name":  req.RouteName,
			"query":       req.Query,
			"permissions": req.Permissions,
			"parent_id":   req.ParentID,
		} {
			if val != nil {
				values[key] = *val
			}
		}
		result := tx.Model(&model.Menu{}).Where("id = ?", id).Updates(values)
		if err := affected(result, domain.ErrMenuNotFound); err != nil {
			return err
		}
		return setMenuResources(tx, id, req.ApiResources)
	})
	if err != nil {
		return nil, err
	}
	return mr.GetMenuByID(ctx, id)
}

func (mr *menuRepository) GetChildrenMenus(ctx context.Context, parentID string) ([]*domain.Menu, error) {
	var menus []*model.Menu
	if err := clientFromContext(ctx, mr.client).Where("parent_id = ?", parentID).Order("sequence").Find(&menus).Error; err != nil {
		return nil, err
	}
	return mapSlice(menus, menuToDomain), nil
}

func (mr *menuRepository) DeleteMenu(ctx context.Context, id string) error {
	return WithAuthorizationTx(ctx, mr.client, func(_ context.Context, tx *gorm.DB) error {
		return affected(tx.Delete(&model.Menu{}, "id = ?", id), domain.ErrMenuNotFound)
	})
}

func (mr *menuRepository) DeleteMenuTree(ctx context.Context, id string) error {
	return WithAuthorizationTx(ctx, mr.client, func(_ context.Context, tx *gorm.DB) error {
		ids := []string{id}
		seen := map[string]bool{id: true}
		for start := 0; start < len(ids); {
			var children []string
			end := len(ids)
			if err := tx.Model(&model.Menu{}).Where("parent_id IN ?", ids[start:end]).Pluck("id", &children).Error; err != nil {
				return err
			}
			for _, child := range children {
				if seen[child] {
					return fmt.Errorf("cyclic menu hierarchy")
				}
				seen[child] = true
				ids = append(ids, child)
			}
			start = end
		}
		return tx.Delete(&model.Menu{}, "id IN ?", ids).Error
	})
}
