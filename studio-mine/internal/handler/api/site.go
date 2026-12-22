package api

import (
	"studio/internal/logger"
	apisvc "studio/internal/service/api"
	"studio/pkg/response"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type Handler struct {
	menus apisvc.MenuReader
}

func NewHandler(menus apisvc.MenuReader) *Handler {
	return &Handler{
		menus: menus,
	}
}

func (h *Handler) writeOK(c *gin.Context, data any) {
	response.Success(c, data)
}

func (h *Handler) writeFail(c *gin.Context, msg string) {
	response.Error(c, 0, msg)
}

func (h *Handler) SiteMenus(c *gin.Context) {
	items, err := apisvc.BuildSidebar(c.Request.Context(), h.menus)
	if err != nil {
		logger.L().Error("菜单加载失败", zap.Error(err))
		h.writeFail(c, "菜单加载失败")
		return
	}
	h.writeOK(c, items)
}
