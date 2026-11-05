// Package admin 是后台 JSON。登录公开，改配置必须先经过 JWT。
package admin

import (
	"errors"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"studio/internal/config"
	"studio/internal/logger"
	repoadmin "studio/internal/repository/admin"
	adminsvc "studio/internal/service/admin"
	"studio/pkg/ginmw"
	"studio/pkg/response"
	"studio/pkg/setting"
)

// Handler 持有后台接口的仓储。
type Handler struct {
	managers repoadmin.ManagerRepository
	settings repoadmin.SettingRepository
}

// NewHandler 装配后台依赖。
func NewHandler() *Handler {
	return &Handler{
		managers: repoadmin.NewManagerRepository(),
		settings: repoadmin.NewSettingRepository(),
	}
}

func (h *Handler) writeOK(c *gin.Context, data any) {
	response.Success(c, data)
}

func (h *Handler) writeFail(c *gin.Context, msg string) {
	response.Error(c, 0, msg)
}

type loginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// Login 签发后台 token。
func (h *Handler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		h.writeFail(c, "参数错误")
		return
	}
	token, err := adminsvc.Login(c.Request.Context(), h.managers, config.GetConfig().JWT.Secret, req.Username, req.Password)
	if errors.Is(err, adminsvc.ErrBadLogin) {
		h.writeFail(c, "账号或密码错误")
		return
	}
	if err != nil {
		logger.L().Error("登录失败", zap.Error(err))
		h.writeFail(c, "登录失败")
		return
	}
	h.writeOK(c, gin.H{"token": token})
}

// Me 返回当前登录管理员。
func (h *Handler) Me(c *gin.Context) {
	claims, ok := ginmw.CurrentAdmin(c)
	if !ok {
		h.writeFail(c, "请先登录")
		return
	}
	h.writeOK(c, gin.H{"username": claims.Username, "role_id": claims.RoleID})
}

type settingReq struct {
	VarName string `json:"var_name" binding:"required"`
	Value   string `json:"value" binding:"required"`
}

// UpdateSetting 写 sq_setting，然后让内存配置立刻重载。
func (h *Handler) UpdateSetting(c *gin.Context) {
	var req settingReq
	if err := c.ShouldBindJSON(&req); err != nil {
		h.writeFail(c, "参数错误")
		return
	}
	ctx := c.Request.Context()
	if err := h.settings.Upsert(ctx, req.VarName, req.Value); err != nil {
		logger.L().Error("写入配置失败", zap.Error(err))
		h.writeFail(c, "保存失败")
		return
	}
	if err := setting.Invalidate(ctx); err != nil {
		logger.L().Error("重载配置失败", zap.Error(err))
		h.writeFail(c, "已写入但重载失败")
		return
	}
	h.writeOK(c, gin.H{"var_name": req.VarName, "value": setting.Setting(req.VarName, "")})
}
