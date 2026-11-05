// Package api 组合菜单和文章，决定缓存，并拼出页面和 JSON 共用的数据。
package api

import (
	"context"
	"time"

	"studio/internal/hotcache"
	"studio/internal/htmlsafe"
	"studio/internal/model"
	repoadmin "studio/internal/repository/admin"
	"studio/pkg/setting"
)

const contentTTL = 30 * time.Second

// MenuItem 是前台导航的一条。
type MenuItem struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// PostCard 是列表上的一篇文章。Views 在缓存外加上，不写进缓存。
type PostCard struct {
	ID     int64  `json:"id"`
	Title  string `json:"title"`
	HotNum int    `json:"hot_num"`
	Views  int    `json:"views"`
}

// PostDetail 是文章详情。
type PostDetail struct {
	PostCard
	Body string `json:"body"`
}

// HomePage 是首页模板的数据。
type HomePage struct {
	SiteName string
	Menus    []MenuItem
	Posts    []PostCard
}

type storedPost struct {
	ID     int64
	Title  string
	HotNum int
	Body   string
}

// BuildSidebar 组装顶栏菜单。缓存的是菜单本身，不是带浏览量的页面。
func BuildSidebar(ctx context.Context, menus repoadmin.MenuRepository) ([]MenuItem, error) {
	rows, err := hotcache.Fetch(ctx, "site:menus", contentTTL, func() ([]model.Menu, error) {
		return menus.All(ctx)
	})
	if err != nil {
		return nil, err
	}
	items := make([]MenuItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, MenuItem{Name: row.Name, URL: row.URL})
	}
	return items, nil
}

// ListPosts 返回文章列表。Views 在取出缓存之后才加上。
func ListPosts(ctx context.Context, posts repoadmin.PostRepository) ([]PostCard, error) {
	rows, err := hotcache.Fetch(ctx, "post:list", contentTTL, func() ([]storedPost, error) {
		list, err := posts.ListPublished(ctx)
		if err != nil {
			return nil, err
		}
		stored := make([]storedPost, 0, len(list))
		for _, row := range list {
			stored = append(stored, storedPost{ID: row.ID, Title: row.Title, HotNum: row.HotNum})
		}
		return stored, nil
	})
	if err != nil {
		return nil, err
	}
	cards := make([]PostCard, 0, len(rows))
	for _, row := range rows {
		cards = append(cards, withViews(ctx, PostCard{ID: row.ID, Title: row.Title, HotNum: row.HotNum}))
	}
	return cards, nil
}

// GetPost 返回详情，并记一次浏览。正文在进缓存前过滤。
func GetPost(ctx context.Context, posts repoadmin.PostRepository, id int64) (PostDetail, error) {
	row, err := hotcache.Fetch(ctx, "post:"+itoa(id), contentTTL, func() (storedPost, error) {
		found, err := posts.Find(ctx, id)
		if err != nil {
			return storedPost{}, err
		}
		return storedPost{
			ID:     found.ID,
			Title:  found.Title,
			HotNum: found.HotNum,
			Body:   htmlsafe.Sanitize(found.Body),
		}, nil
	})
	if err != nil {
		return PostDetail{}, err
	}
	_ = incr(ctx, id)
	card := withViews(ctx, PostCard{ID: row.ID, Title: row.Title, HotNum: row.HotNum})
	return PostDetail{PostCard: card, Body: row.Body}, nil
}

// LoadHome 给首页模板用。站名来自内存里的动态配置。
func LoadHome(ctx context.Context, menus repoadmin.MenuRepository, posts repoadmin.PostRepository) (HomePage, error) {
	items, err := BuildSidebar(ctx, menus)
	if err != nil {
		return HomePage{}, err
	}
	cards, err := ListPosts(ctx, posts)
	if err != nil {
		return HomePage{}, err
	}
	return HomePage{
		SiteName: setting.Setting("site_name", "Studio"),
		Menus:    items,
		Posts:    cards,
	}, nil
}
