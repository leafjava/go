package setting

import (
	"context"
	"testing"
)

func TestSettingUsesDefaultBeforeLoad(t *testing.T) {
	if got := Setting("missing-key-for-test", "默认"); got != "默认" {
		t.Fatalf("got %q", got)
	}
}

func TestInvalidateReplacesSnapshot(t *testing.T) {
	Init(func(context.Context) (map[string]string, error) {
		return map[string]string{"site_name": "课"}, nil
	})
	if err := Invalidate(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := Setting("site_name", "默认"); got != "课" {
		t.Fatalf("got %q", got)
	}
}
