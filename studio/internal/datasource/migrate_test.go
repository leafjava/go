package datasource

import "testing"

func TestSplitSQLSkipsEmpty(t *testing.T) {
	got := splitSQL("SELECT 1;\n\nSELECT 2;\n")
	if len(got) != 2 || got[0] != "SELECT 1" || got[1] != "SELECT 2" {
		t.Fatalf("got %#v", got)
	}
}
