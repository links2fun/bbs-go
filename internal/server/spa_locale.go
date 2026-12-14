package server

import (
	"regexp"
	"strconv"
	"strings"

	"bbs-go/internal/services"
)

var htmlLangPattern = regexp.MustCompile(`(<html[^>]*\s)lang="[^"]*"`)

// injectSiteLocale 把站点默认语言写进 SPA 入口 HTML：
//  1. 修正 <html lang="...">，让 HTML 语义与页面语言一致；
//  2. 注入 window.__BBSGO_LOCALE__，前端首帧即可同步读到正确语言，
//     避免"先渲染英文、拿到 /api/config/configs 后再跳成中文"的闪烁。
func injectSiteLocale(body []byte) []byte {
	lang := string(services.SysConfigService.GetLanguage())
	html := string(body)

	if htmlLangPattern.MatchString(html) {
		html = htmlLangPattern.ReplaceAllString(html, `${1}lang="`+lang+`"`)
	} else if idx := strings.Index(html, "<html"); idx >= 0 {
		if end := strings.Index(html[idx:], ">"); end >= 0 {
			pos := idx + end
			html = html[:pos] + ` lang="` + lang + `"` + html[pos:]
		}
	}

	script := `<script>window.__BBSGO_LOCALE__=` + strconv.Quote(lang) + `;</script>`
	if idx := strings.Index(html, "</head>"); idx >= 0 {
		html = html[:idx] + script + html[idx:]
	} else {
		html += script
	}

	return []byte(html)
}