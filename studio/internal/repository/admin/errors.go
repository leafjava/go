package admin

import "errors"

// ErrNotFound 表示按主键或唯一键没有查到行。handler 用 errors.Is 判断。
var ErrNotFound = errors.New("记录不存在")
