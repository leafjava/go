package response

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestFailDataIsEmptyArray(t *testing.T) {
	raw, err := json.Marshal(Fail(0, "失败"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(raw, []byte(`"data":[]`)) {
		t.Fatalf("失败响应的 data 必须是空数组，得到 %s", raw)
	}
	if bytes.Contains(raw, []byte(`"data":null`)) {
		t.Fatalf("data 不能是 null，得到 %s", raw)
	}
}
