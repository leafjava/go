// Package htmlsafe 在把后台正文送进模板前去掉脚本和事件属性。
// 真仓库的对应函数是 internal/handler/web/cyber_post.go 的 sanitizePostHTML。
package htmlsafe

import "regexp"

var (
	scriptTag = regexp.MustCompile(`(?is)<script[^>]*>.*?</script>`)
	eventAttr = regexp.MustCompile(`(?i)\s+on[a-z]+\s*=\s*("[^"]*"|'[^']*'|[^\s>]+)`)
)

// Sanitize 返回去掉 script 和 on* 属性之后的 HTML。
func Sanitize(raw string) string {
	s := scriptTag.ReplaceAllString(raw, "")
	return eventAttr.ReplaceAllString(s, "")
}
