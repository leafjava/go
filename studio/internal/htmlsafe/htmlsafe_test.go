package htmlsafe

import (
	"strings"
	"testing"
)

func TestSanitizeDropsScriptAndHandler(t *testing.T) {
	got := Sanitize(`<p onclick="alert(1)">ok</p><script>alert(1)</script>`)
	if strings.Contains(strings.ToLower(got), "script") || strings.Contains(got, "onclick") || strings.Contains(got, "alert") {
		t.Fatalf("got %s", got)
	}
	if !strings.Contains(got, "ok") {
		t.Fatalf("正文被删掉了: %s", got)
	}
}
