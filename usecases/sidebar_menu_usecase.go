package usecases

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/pagination"

	"app/models"
	"app/repositories/sql"
)

// activeMenusKey caches the active menu tree that every page shares. The tree
// holds all access levels, so one entry serves every user.
const activeMenusKey = "sidebar-menus:active"

type SidebarMenuUsecase struct {
	repo sql.SidebarMenuRepository
}

func NewSidebarMenuUsecase(repo sql.SidebarMenuRepository) *SidebarMenuUsecase {
	return &SidebarMenuUsecase{repo: repo}
}

func DefaultSidebarMenuUsecase() *SidebarMenuUsecase {
	return NewSidebarMenuUsecase(sql.NewSidebarMenuRepository())
}

func (u *SidebarMenuUsecase) List(
	ctx context.Context,
	search string,
	page pagination.Page,
) (*pagination.Paginator[models.SidebarMenu], error) {
	return u.repo.Paginate(ctx, strings.TrimSpace(search), page)
}

func (u *SidebarMenuUsecase) ListAll(ctx context.Context, search string) ([]models.SidebarMenu, error) {
	return u.repo.ListAll(ctx, strings.TrimSpace(search))
}

func (u *SidebarMenuUsecase) ListActiveForUser(ctx context.Context, user *models.User) ([]models.SidebarMenu, error) {
	menus, err := cache.Remember(ctx, activeMenusKey, 10*time.Minute, u.repo.ListActive)
	if err != nil {
		return nil, err
	}

	if user == nil || user.UserAccessLevelID == nil {
		for i := range menus {
			menus[i].Children = filterActiveMenus(menus[i].Children, nil)
		}
		return menus, nil
	}

	levelID := *user.UserAccessLevelID
	var filtered []models.SidebarMenu
	for _, menu := range menus {
		if !menuHasAccessLevel(menu, levelID) {
			continue
		}
		menu.Children = filterActiveMenus(menu.Children, &levelID)
		filtered = append(filtered, menu)
	}

	return filtered, nil
}

// ForgetActiveMenus clears the cached menu tree. Call it after any change to
// menus or to the access levels they are attached to.
func (u *SidebarMenuUsecase) ForgetActiveMenus(ctx context.Context) error {
	return cache.Forget(ctx, activeMenusKey)
}

func (u *SidebarMenuUsecase) ListParentOptions(ctx context.Context, excludeID *int64) ([]models.SidebarMenu, error) {
	return u.repo.ListParentOptions(ctx, excludeID)
}

func (u *SidebarMenuUsecase) ListAccessLevels(ctx context.Context) ([]models.UserAccessLevel, error) {
	return u.repo.ListAccessLevels(ctx)
}

func (u *SidebarMenuUsecase) FindWithRelations(ctx context.Context, id int64) (models.SidebarMenu, error) {
	return u.repo.FindWithRelations(ctx, id)
}

func (u *SidebarMenuUsecase) Create(ctx context.Context, data sql.CreateSidebarMenuData) (models.SidebarMenu, error) {
	menu, err := u.repo.Create(ctx, data)
	if err != nil {
		return models.SidebarMenu{}, err
	}

	return menu, u.ForgetActiveMenus(ctx)
}

func (u *SidebarMenuUsecase) Update(
	ctx context.Context,
	menu models.SidebarMenu,
	data sql.UpdateSidebarMenuData,
) (models.SidebarMenu, error) {
	menu, err := u.repo.Update(ctx, menu, data)
	if err != nil {
		return models.SidebarMenu{}, err
	}

	return menu, u.ForgetActiveMenus(ctx)
}

func (u *SidebarMenuUsecase) Reorder(ctx context.Context, orderedIDs []int64) error {
	if err := u.repo.Reorder(ctx, orderedIDs); err != nil {
		return err
	}

	return u.ForgetActiveMenus(ctx)
}

func (u *SidebarMenuUsecase) Delete(ctx context.Context, menu models.SidebarMenu) error {
	if err := u.repo.Delete(ctx, menu); err != nil {
		return err
	}

	return u.ForgetActiveMenus(ctx)
}

func menuHasAccessLevel(menu models.SidebarMenu, levelID int64) bool {
	if len(menu.UserAccessLevels) == 0 {
		return true
	}
	for _, level := range menu.UserAccessLevels {
		if level.ID == levelID {
			return true
		}
	}
	return false
}

func filterActiveMenus(menus []models.SidebarMenu, levelID *int64) []models.SidebarMenu {
	var result []models.SidebarMenu
	for _, menu := range menus {
		if !menu.IsActive {
			continue
		}
		if levelID != nil && !menuHasAccessLevel(menu, *levelID) {
			continue
		}
		result = append(result, menu)
	}
	slices.SortFunc(result, func(a, b models.SidebarMenu) int {
		if c := cmp.Compare(a.SortOrder, b.SortOrder); c != 0 {
			return c
		}
		return cmp.Compare(a.ID, b.ID)
	})
	return result
}
