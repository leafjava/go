package cache

import (
	"context"
	"testing"
	"time"
)

func TestFetchWithoutRedisCallsLoader(t *testing.T) {
	SetClient(nil, "")
	got, err := Fetch(context.Background(), "k", time.Second, func() (int, error) {
		return 7, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if got != 7 {
		t.Fatalf("got %d", got)
	}
}
