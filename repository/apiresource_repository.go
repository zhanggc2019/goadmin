package repository

import (
	"context"

	"gorm.io/gorm"

	"shadmin/domain"
	"shadmin/internal/model"
)

type apiResourceRepository struct {
	client *gorm.DB
}

func NewApiResourceRepository(client *gorm.DB) domain.ApiResourceRepository {
	return &apiResourceRepository{
		client: client,
	}
}

func (arr *apiResourceRepository) convertApiResourceToDomain(apiResource *model.APIResource) *domain.ApiResource {
	if apiResource == nil {
		return nil
	}

	return &domain.ApiResource{
		ID:        apiResource.ID,
		Method:    apiResource.Method,
		Path:      apiResource.Path,
		Handler:   apiResource.Handler,
		Module:    apiResource.Module,
		IsPublic:  apiResource.IsPublic,
		CreatedAt: apiResource.CreatedAt,
		UpdatedAt: apiResource.UpdatedAt,
	}
}

func (arr *apiResourceRepository) FetchPaged(ctx context.Context, params domain.ApiResourceQueryParams) (*domain.ApiResourcePagedResult, error) {
	q := clientFromContext(ctx, arr.client).Model(&model.APIResource{})
	if params.Method != "" {
		q = q.Where("method = ?", params.Method)
	}
	if params.Module != "" {
		q = q.Where("module = ?", params.Module)
	}
	if params.IsPublic != nil {
		q = q.Where("is_public = ?", *params.IsPublic)
	}
	for _, k := range []string{params.Path, params.Keyword} {
		if k != "" {
			q = q.Where("path LIKE ? ESCAPE '!'", contains(k))
		}
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, err
	}
	offset, limit := params.Paginate()
	var rows []*model.APIResource
	if err := q.Order("module, path, method").Offset(offset).Limit(limit).Find(&rows).Error; err != nil {
		return nil, err
	}
	return domain.NewPagedResult(mapSlice(rows, arr.convertApiResourceToDomain), int(total), params.Page, params.PageSize), nil
}
