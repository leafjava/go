// Package api 是前台 JSON。这里只取参数、调用 service、写响应，不写 SQL。
package api

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"

	"studio/internal/logger"
	repoadmin "studio/internal/repository/admin"
	apisvc "studio/internal/service/api"
	"studio/pkg/response"

	"go.uber.org/zap"
)

// Handler 持有前台 JSON 需要的仓储。
type Handler struct {
	menus repoadmin.MenuRepository
	posts repoadmin.PostRepository
}

// NewHandler 装配前台 JSON 依赖。
func NewHandler() *Handler {
	return &Handler{
		menus: repoadmin.NewMenuRepository(),
		posts: repoadmin.NewPostRepository(),
	}
}

func (h *Handler) writeOK(c *gin.Context, data any) {
	response.Success(c, data)
}

func (h *Handler) writeFail(c *gin.Context, msg string) {
	response.Error(c, 0, msg)
}

// SiteMenus 对应 GET /api/site/menus。
func (h *Handler) SiteMenus(c *gin.Context) {
	items, err := apisvc.BuildSidebar(c.Request.Context(), h.menus)
	if err != nil {
		logger.L().Error("菜单加载失败", zap.Error(err))
		h.writeFail(c, "菜单加载失败")
		return
	}
	h.writeOK(c, items)
}

// ListPosts 对应 GET /api/posts。
func (h *Handler) ListPosts(c *gin.Context) {
	cards, err := apisvc.ListPosts(c.Request.Context(), h.posts)
	if err != nil {
		logger.L().Error("文章列表失败", zap.Error(err))
		h.writeFail(c, "文章列表失败")
		return
	}
	h.writeOK(c, cards)
}

// GetPost 对应 GET /api/posts/:id。文章不存在时 HTTP 仍是 200，status 为 0。
func (h *Handler) GetPost(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		h.writeFail(c, "无效的 ID")
		return
	}
	detail, err := apisvc.GetPost(c.Request.Context(), h.posts, id)
	if errors.Is(err, repoadmin.ErrNotFound) {
		h.writeFail(c, "文章不存在")
		return
	}
	if err != nil {
		logger.L().Error("文章详情失败", zap.Error(err))
		h.writeFail(c, "文章详情失败")
		return
	}
	h.writeOK(c, detail)
}

func parseID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	return id, err == nil && id > 0
}
