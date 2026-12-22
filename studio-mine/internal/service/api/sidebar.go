package api

import "context"

type MenuItem struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type MenuReader interface {
	All(ctx context.Context) ([]MenuItem, error)
}

func BuildSidebar(ctx context.Context, menus MenuReader) ([]MenuItem, error) {
	return menus.All(ctx)
}
