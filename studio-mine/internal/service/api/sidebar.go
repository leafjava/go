package api

import (
	"context"
	repoadmin "studio/internal/repository/admin"
)

type MenuItem struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

func BuildSidebar(ctx context.Context, menus repoadmin.MenuRepository) ([]MenuItem, error) {
	rows, err := menus.All(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]MenuItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, MenuItem{Name: row.Name, URL: row.URL})
	}
	return items, nil
}
