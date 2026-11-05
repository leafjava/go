package api

import (
	"context"
	"strconv"

	"studio/internal/hotrank"
)

func withViews(ctx context.Context, card PostCard) PostCard {
	pending, err := hotrank.Pending(ctx, card.ID)
	if err != nil {
		pending = 0
	}
	card.Views = card.HotNum + pending
	return card
}

func incr(ctx context.Context, id int64) error {
	return hotrank.IncrPost(ctx, id)
}

func itoa(id int64) string {
	return strconv.FormatInt(id, 10)
}
