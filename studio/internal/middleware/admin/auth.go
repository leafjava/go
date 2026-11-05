// Package admin 把后台仓储签发的身份抄成 pkg 能识别的结构。
// pkg 不能 import internal，所以抄写放在这一层。真仓库见 internal/middleware/admin/adapter.go。
package admin

import (
	"github.com/gin-gonic/gin"

	"studio/internal/config"
	adminsvc "studio/internal/service/admin"
	"studio/pkg/ginmw"
)

// RequireLogin 保护 /admin/api 里需要登录的路由。
func RequireLogin() gin.HandlerFunc {
	return ginmw.AdminAuth(func(token string) (ginmw.AdminClaims, error) {
		claims, err := adminsvc.Parse(config.GetConfig().JWT.Secret, token)
		if err != nil {
			return ginmw.AdminClaims{}, err
		}
		return ginmw.AdminClaims{
			UserID:   claims.UserID,
			Username: claims.Username,
			RoleID:   claims.RoleID,
		}, nil
	})
}
