package sql

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/models"
)

type CreateSidebarMenuData struct {
	ParentID       *int64
	Label          string
	Href           string
	Icon           string
	ActivePrefix   *string
	SortOrder      int
	IsActive       bool
	AccessLevelIDs []int64
}

type UpdateSidebarMenuData struct {
	ParentID       *int64
	Label          string
	Href           string
	Icon           string
	ActivePrefix   *string
	SortOrder      int
	IsActive       bool
	AccessLevelIDs []int64
}

type SidebarMenuRepository interface {
	Paginate(ctx context.Context, search string, page pagination.Page) (*pagination.Paginator[models.SidebarMenu], error)
	ListAll(ctx context.Context, search string) ([]models.SidebarMenu, error)
	ListActive(ctx context.Context) ([]models.SidebarMenu, error)
	ListParentOptions(ctx context.Context, excludeID *int64) ([]models.SidebarMenu, error)
	ListAccessLevels(ctx context.Context) ([]models.UserAccessLevel, error)
	FindWithRelations(ctx context.Context, id int64) (models.SidebarMenu, error)
	Create(ctx context.Context, data CreateSidebarMenuData) (models.SidebarMenu, error)
	Update(ctx context.Context, menu models.SidebarMenu, data UpdateSidebarMenuData) (models.SidebarMenu, error)
	Reorder(ctx context.Context, orderedIDs []int64) error
	Delete(ctx context.Context, menu models.SidebarMenu) error
}

type SQLSidebarMenuRepository struct{}

func NewSidebarMenuRepository() SidebarMenuRepository {
	return SQLSidebarMenuRepository{}
}

func (SQLSidebarMenuRepository) Paginate(
	ctx context.Context,
	search string,
	page pagination.Page,
) (*pagination.Paginator[models.SidebarMenu], error) {
	query := model.Query[models.SidebarMenu]().
		With("parent", "user_access_levels")

	if search != "" {
		pattern := "%" + search + "%"
		query = query.WhereGroup(func(q *model.Builder[models.SidebarMenu]) *model.Builder[models.SidebarMenu] {
			return q.WhereLike("label", pattern, false).OrWhereLike("href", pattern, false)
		})
	}

	return query.OrderBy("sort_order").OrderBy("id").Paginate(ctx, page)
}

func (SQLSidebarMenuRepository) ListAll(ctx context.Context, search string) ([]models.SidebarMenu, error) {
	query := model.Query[models.SidebarMenu]().
		With("parent", "user_access_levels")

	if search != "" {
		pattern := "%" + search + "%"
		query = query.WhereGroup(func(q *model.Builder[models.SidebarMenu]) *model.Builder[models.SidebarMenu] {
			return q.WhereLike("label", pattern, false).OrWhereLike("href", pattern, false)
		})
	}

	return query.OrderBy("sort_order").OrderBy("id").Get(ctx)
}

func (SQLSidebarMenuRepository) ListActive(ctx context.Context) ([]models.SidebarMenu, error) {
	return model.Query[models.SidebarMenu]().
		With("children", "user_access_levels").
		Where("is_active", "=", true).
		WhereNull("parent_id").
		OrderBy("sort_order").
		OrderBy("id").
		Get(ctx)
}

func (SQLSidebarMenuRepository) ListParentOptions(ctx context.Context, excludeID *int64) ([]models.SidebarMenu, error) {
	query := model.Query[models.SidebarMenu]().
		WhereNull("parent_id").
		OrderBy("sort_order").
		OrderBy("id")

	if excludeID != nil {
		query = query.Where("id", "!=", *excludeID)
	}

	return query.Get(ctx)
}

func (SQLSidebarMenuRepository) ListAccessLevels(ctx context.Context) ([]models.UserAccessLevel, error) {
	return model.Query[models.UserAccessLevel]().
		OrderBy("level").
		OrderBy("id").
		Get(ctx)
}

func (SQLSidebarMenuRepository) FindWithRelations(ctx context.Context, id int64) (models.SidebarMenu, error) {
	return model.Query[models.SidebarMenu]().
		With("parent", "user_access_levels").
		Where("id", "=", id).
		First(ctx)
}

func (SQLSidebarMenuRepository) Create(ctx context.Context, data CreateSidebarMenuData) (models.SidebarMenu, error) {
	icon := data.Icon
	if icon == "" {
		icon = "circle"
	}

	menu := models.SidebarMenu{
		ParentID:     data.ParentID,
		Label:        data.Label,
		Href:         data.Href,
		Icon:         icon,
		ActivePrefix: data.ActivePrefix,
		SortOrder:    data.SortOrder,
		IsActive:     data.IsActive,
	}

	if err := model.Create(ctx, &menu); err != nil {
		return models.SidebarMenu{}, err
	}

	if _, err := model.Sync(ctx, &menu, "user_access_levels", data.AccessLevelIDs); err != nil {
		return models.SidebarMenu{}, err
	}

	return menu, nil
}

func (SQLSidebarMenuRepository) Update(
	ctx context.Context,
	menu models.SidebarMenu,
	data UpdateSidebarMenuData,
) (models.SidebarMenu, error) {
	icon := data.Icon
	if icon == "" {
		icon = "circle"
	}

	menu.ParentID = data.ParentID
	menu.Label = data.Label
	menu.Href = data.Href
	menu.Icon = icon
	menu.ActivePrefix = data.ActivePrefix
	menu.SortOrder = data.SortOrder
	menu.IsActive = data.IsActive

	if err := model.Save(ctx, &menu); err != nil {
		return models.SidebarMenu{}, err
	}

	if _, err := model.Sync(ctx, &menu, "user_access_levels", data.AccessLevelIDs); err != nil {
		return models.SidebarMenu{}, err
	}

	return menu, nil
}

func (SQLSidebarMenuRepository) Reorder(ctx context.Context, orderedIDs []int64) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		for index, id := range orderedIDs {
			_, err := model.Query[models.SidebarMenu]().
				Where("id", "=", id).
				Update(tx, db.Values{"sort_order": index + 1})
			if err != nil {
				return err
			}
		}
		return nil
	})
}

func (SQLSidebarMenuRepository) Delete(ctx context.Context, menu models.SidebarMenu) error {
	return model.Delete(ctx, &menu)
}
