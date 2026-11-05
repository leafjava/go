// Package setting 把 sq_setting 放进进程内存。业务读配置走 Setting，不自己查表。
// 写完必须 Invalidate，否则要等进程重启才看得到新值。
package setting

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
)

type snapshot struct {
	m map[string]string
}

var (
	current atomic.Pointer[snapshot]
	loader  func(context.Context) (map[string]string, error)
	loadMu  sync.Mutex
)

// Init 注入加载函数。pkg 不能 import internal，所以由 cmd 把仓储函数传进来。
func Init(fn func(context.Context) (map[string]string, error)) {
	loader = fn
}

// Setting 读取一个配置。没有、为空、或还没加载时返回 def。
func Setting(key, def string) string {
	s := current.Load()
	if s == nil {
		return def
	}
	v, ok := s.m[key]
	if !ok || v == "" {
		return def
	}
	return v
}

// Invalidate 立刻重新加载。后台改完配置后调用。
func Invalidate(ctx context.Context) error {
	if loader == nil {
		return fmt.Errorf("setting 未 Init")
	}
	loadMu.Lock()
	defer loadMu.Unlock()
	m, err := loader(ctx)
	if err != nil {
		return fmt.Errorf("重载配置: %w", err)
	}
	if m == nil {
		m = map[string]string{}
	}
	current.Store(&snapshot{m: m})
	return nil
}
