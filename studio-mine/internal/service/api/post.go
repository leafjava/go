package api

import (
	"context"

	repoadmin "studio/internal/repository/admin"
)

type PostCard struct {
	ID     int64  `json:"id"`
	Title  string `json:"title"`
	HotNum int    `json:"hot_num"`
}

type PostDetail struct {
	PostCard
	Body string `json:"body"`
}

func ListPosts(ctx context.Context, posts repoadmin.PostRepository) ([]PostCard, error) {
	rows, err := posts.ListPublished(ctx)
	if err != nil {
		return nil, err
	}
	cards := make([]PostCard, 0, len(rows))
	for _, row := range rows {
		cards = append(cards, PostCard{ID: row.ID, Title: row.Title, HotNum: row.HotNum})
	}
	return cards, nil
}

func GetPost(ctx context.Context, posts repoadmin.PostRepository, id int64) (PostDetail, error) {
	row, err := posts.Find(ctx, id)
	if err != nil {
		return PostDetail{}, err
	}
	return PostDetail{
		PostCard: PostCard{ID: row.ID, Title: row.Title, HotNum: row.HotNum},
		Body:     row.Body,
	}, nil
}
