// Package ginmw 放与具体业务表无关的 Gin 中间件。本包不能 import internal。
package ginmw

import (
	"strings"

	"github.com/gin-gonic/gin"

	"studio/pkg/response"
)

// AdminClaimsKey 是 Gin 上下文里管理员身份的键。
const AdminClaimsKey = "admin.claims"

// AdminClaims 是校验通过后的管理员身份。字段由 internal 的解析结果抄过来。
type AdminClaims struct {
	UserID   int64
	Username string
	RoleID   int64
}

// AdminAuth 校验 Authorization: Bearer。parse 由 cmd 装配时注入，避免本包依赖签发实现。
func AdminAuth(parse func(token string) (AdminClaims, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		token := strings.TrimPrefix(header, "Bearer ")
		if token == "" || token == header {
			response.Error(c, 0, "请先登录")
			c.Abort()
			return
		}
		claims, err := parse(token)
		if err != nil {
			response.Error(c, 0, "登录已失效")
			c.Abort()
			return
		}
		c.Set(AdminClaimsKey, claims)
		c.Next()
	}
}

// CurrentAdmin 取出中间件写下的身份。
func CurrentAdmin(c *gin.Context) (AdminClaims, bool) {
	v, ok := c.Get(AdminClaimsKey)
	if !ok {
		return AdminClaims{}, false
	}
	claims, ok := v.(AdminClaims)
	return claims, ok
}
