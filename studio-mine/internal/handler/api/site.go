package api

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"studio/internal/logger"
	repoadmin "studio/internal/repository/admin"
	apisvc "studio/internal/service/api"
	"studio/pkg/response"
)

type Handler struct {
	menus repoadmin.MenuRepository
	posts repoadmin.PostRepository
}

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

func (h *Handler) SiteMenus(c *gin.Context) {
	items, err := apisvc.BuildSidebar(c.Request.Context(), h.menus)
	if err != nil {
		logger.L().Error("菜单加载失败", zap.Error(err))
		h.writeFail(c, "菜单加载失败")
		return
	}
	h.writeOK(c, items)
}

func (h *Handler) ListPosts(c *gin.Context) {
	cards, err := apisvc.ListPosts(c.Request.Context(), h.posts)
	if err != nil {
		logger.L().Error("文章列表失败", zap.Error(err))
		h.writeFail(c, "文章列表失败")
		return
	}
	h.writeOK(c, cards)
}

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
