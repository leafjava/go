package datasource

import "testing"

func TestCatalogDefaultsToPresent(t *testing.T) {
	if !HasTable("sq_menu") {
		t.Fatal("目录未加载时不能把表判成缺失")
	}
	if !HasColumn("sq_post", "hot_num") {
		t.Fatal("目录未加载时不能把列判成缺失")
	}
}
