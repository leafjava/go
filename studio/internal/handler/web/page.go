// Package web 渲染 HTML。JSON 接口不放在这里。
package web

import (
	"errors"
	"html/template"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"studio/internal/logger"
	repoadmin "studio/internal/repository/admin"
	apisvc "studio/internal/service/api"
	"studio/pkg/setting"
)

// Handler 渲染前台页面。
type Handler struct {
	tpl   *template.Template
	menus repoadmin.MenuRepository
	posts repoadmin.PostRepository
}

// NewHandler 使用启动时解析好的模板。
func NewHandler(tpl *template.Template) *Handler {
	return &Handler{
		tpl:   tpl,
		menus: repoadmin.NewMenuRepository(),
		posts: repoadmin.NewPostRepository(),
	}
}

type postPage struct {
	SiteName string
	Title    string
	Views    int
	Body     template.HTML
}

// Home 渲染首页。
func (h *Handler) Home(c *gin.Context) {
	page, err := apisvc.LoadHome(c.Request.Context(), h.menus, h.posts)
	if err != nil {
		logger.L().Error("首页失败", zap.Error(err))
		c.String(http.StatusInternalServerError, "页面暂时打不开")
		return
	}
	h.render(c, "home", page)
}

// Post 渲染文章页。正文已经在 service 里过滤过，这里才转成不转义的 HTML。
func (h *Handler) Post(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.String(http.StatusNotFound, "页面不存在")
		return
	}
	detail, err := apisvc.GetPost(c.Request.Context(), h.posts, id)
	if errors.Is(err, repoadmin.ErrNotFound) {
		c.String(http.StatusNotFound, "页面不存在")
		return
	}
	if err != nil {
		logger.L().Error("文章页失败", zap.Error(err))
		c.String(http.StatusInternalServerError, "页面暂时打不开")
		return
	}
	h.render(c, "post", postPage{
		SiteName: setting.Setting("site_name", "Studio"),
		Title:    detail.Title,
		Views:    detail.Views,
		Body:     template.HTML(detail.Body),
	})
}

// NotFound 是 web 域最后兜住的未匹配路径。
func (h *Handler) NotFound(c *gin.Context) {
	c.String(http.StatusNotFound, "页面不存在")
}

func (h *Handler) render(c *gin.Context, name string, data any) {
	c.Status(http.StatusOK)
	c.Header("Content-Type", "text/html; charset=utf-8")
	if err := h.tpl.ExecuteTemplate(c.Writer, name, data); err != nil {
		logger.L().Error("模板渲染失败", zap.String("template", name), zap.Error(err))
	}
}
