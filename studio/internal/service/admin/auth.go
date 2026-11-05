// Package admin 处理后台登录签发的 JWT。
package admin

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"studio/internal/model"
	repoadmin "studio/internal/repository/admin"
)

// ErrBadLogin 表示账号或密码不对。对外不要区分是哪一个错了。
var ErrBadLogin = errors.New("账号或密码错误")

// Claims 是业务侧的登录身份。抄到 pkg/ginmw.AdminClaims 的工作放在中间件里。
type Claims struct {
	UserID   int64
	Username string
	RoleID   int64
}

// Login 校验密码并签发 token。secret 由调用方从配置取出，方便单测不加载 yaml。
func Login(ctx context.Context, managers repoadmin.ManagerRepository, secret, username, password string) (string, error) {
	user, err := managers.FindByUsername(ctx, username)
	if errors.Is(err, repoadmin.ErrNotFound) {
		return "", ErrBadLogin
	}
	if err != nil {
		return "", err
	}
	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)) != nil {
		return "", ErrBadLogin
	}
	return Sign(secret, user)
}

// Sign 用 HS256 签发 24 小时有效的 token。
func Sign(secret string, user model.Manager) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"uid":      user.ID,
		"username": user.Username,
		"role_id":  user.RoleID,
		"exp":      time.Now().Add(24 * time.Hour).Unix(),
	})
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", fmt.Errorf("签发 token: %w", err)
	}
	return signed, nil
}

// Parse 校验 token 并取出身份。
func Parse(secret, token string) (Claims, error) {
	parsed, err := jwt.Parse(token, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("签名算法不对")
		}
		return []byte(secret), nil
	})
	if err != nil || !parsed.Valid {
		return Claims{}, fmt.Errorf("token 无效: %w", err)
	}
	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok {
		return Claims{}, fmt.Errorf("token 载荷不对")
	}
	return Claims{
		UserID:   asInt64(claims["uid"]),
		Username: asString(claims["username"]),
		RoleID:   asInt64(claims["role_id"]),
	}, nil
}

func asInt64(v any) int64 {
	switch n := v.(type) {
	case float64:
		return int64(n)
	case int64:
		return n
	default:
		return 0
	}
}

func asString(v any) string {
	s, _ := v.(string)
	return s
}
