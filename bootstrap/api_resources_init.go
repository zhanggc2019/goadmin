package bootstrap

import (
	"context"
	"errors"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"shadmin/domain"
	"shadmin/internal/constants"
	"shadmin/internal/model"
	"shadmin/repository"
)

// InitApiResources preserves bindings on retained routes. A no-op scan rolls
// back the generation advance as well as any queued cache notifications.
func InitApiResources(app *Application) error {
	discovered := scanGinRoutes(app.ApiEngine)
	unchanged := errors.New("unchanged inventory")
	err := repository.WithAuthorizationTx(context.Background(), app.DB, func(ctx context.Context, tx *gorm.DB) error {
		var existing []*model.APIResource
		if err := tx.Find(&existing).Error; err != nil {
			return err
		}
		if apiResourceInventoryMatches(existing, discovered) {
			return unchanged
		}
		keep := make(map[string]bool, len(discovered))
		rows := make([]model.APIResource, 0, len(discovered))
		for _, r := range discovered {
			id := domain.GenerateApiResourceID(r.Method, r.Path)
			keep[id] = true
			rows = append(rows, model.APIResource{
				ID:       id,
				Method:   r.Method,
				Path:     r.Path,
				Handler:  r.Handler,
				Module:   r.Module,
				IsPublic: r.IsPublic,
			})
		}
		var removed []string
		hasActivity := false
		for _, r := range existing {
			if !keep[r.ID] {
				removed = append(removed, r.ID)
			}
			if r.ID == activityMenu.resources[0] {
				hasActivity = true
			}
		}
		if len(removed) > 0 {
			if err := tx.Delete(&model.APIResource{}, "id IN ?", removed).Error; err != nil {
				return err
			}
		}
		if len(rows) > 0 {
			upsert := clause.OnConflict{Columns: []clause.Column{{Name: "id"}}, DoUpdates: clause.AssignmentColumns([]string{"method", "path", "handler", "module", "is_public", "updated_at"})}
			if err := tx.Clauses(upsert).CreateInBatches(&rows, 100).Error; err != nil {
				return err
			}
		}
		if !hasActivity && keep[activityMenu.resources[0]] {
			return addActivityMenu(ctx, tx)
		}
		return nil
	})
	if errors.Is(err, unchanged) {
		return nil
	}
	return err
}

func apiResourceInventoryMatches(existing []*model.APIResource, discovered []*domain.ApiResource) bool {
	if len(existing) != len(discovered) {
		return false
	}

	byID := make(map[string]*model.APIResource, len(existing))
	for _, resource := range existing {
		byID[resource.ID] = resource
	}
	for _, resource := range discovered {
		id := domain.GenerateApiResourceID(resource.Method, resource.Path)
		current, ok := byID[id]
		if !ok || current.Method != resource.Method || current.Path != resource.Path ||
			current.Handler != resource.Handler || current.Module != resource.Module || current.IsPublic != resource.IsPublic {
			return false
		}
	}
	return true
}

func scanGinRoutes(ginEngine *gin.Engine) []*domain.ApiResource {
	var resources []*domain.ApiResource

	routes := ginEngine.Routes()

	for _, route := range routes {
		if shouldSkipRoute(route.Path) {
			continue
		}

		module := extractModuleFromPath(route.Path)

		handlerName := route.Handler

		isPublic := isPublicEndpoint(route.Path)

		resource := &domain.ApiResource{
			Method:   route.Method,
			Path:     route.Path,
			Handler:  handlerName,
			Module:   module,
			IsPublic: isPublic,
		}

		resources = append(resources, resource)
	}

	return resources
}

func shouldSkipRoute(path string) bool {
	allSkipPaths := constants.GetAPIPathsToSkip()

	for _, skipPath := range allSkipPaths {
		if strings.HasPrefix(path, skipPath) {
			return true
		}
	}

	return false
}

func extractModuleFromPath(path string) string {
	parts := strings.Split(strings.Trim(path, "/"), "/")

	if len(parts) >= 3 && parts[0] == "api" && parts[1] == "v1" {
		return parts[2]
	}

	if len(parts) >= 1 {
		return parts[0]
	}

	return "unknown"
}

func isPublicEndpoint(path string) bool {
	publicPaths := append(constants.PublicAPIPaths, constants.SwaggerAPIPaths...)

	for _, publicPath := range publicPaths {
		if strings.HasPrefix(path, publicPath) {
			return true
		}
	}

	return false
}
