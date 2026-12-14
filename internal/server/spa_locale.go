package server

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"

	"bbs-go/internal/services"
)

var htmlLangPattern = regexp.MustCompile(`(<html[^>]*\s)lang="[^"]*"`)

// injectSiteLocale 把站点语言与站点公开配置写进 SPA 入口 HTML：
//  1. 修正 <html lang="...">，让 HTML 语义与页面语言一致；
//  2. 注入 window.__BBSGO_LOCALE__，前端首帧即可同步读到正确语言，
//     避免"先渲染英文、拿到 /api/config/configs 后再跳成中文"的闪烁；
//  3. 注入 window.__BBSGO_SITE_CONFIG__，前端挂载后无需再等一次
//     /api/config/configs 请求即可渲染站点标题、导航、页脚等内容。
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

	script := `<script>window.__BBSGO_LOCALE__=` + strconv.Quote(lang) + `;` + siteConfigScript() + `</script>`
	if idx := strings.Index(html, "</head>"); idx >= 0 {
		html = html[:idx] + script + html[idx:]
	} else {
		html += script
	}

	return []byte(html)
}

// siteConfigScript 生成站点公开配置的内联脚本片段。
// 站点未安装或序列化失败时返回空串，前端会回退到 /api/config/configs。
func siteConfigScript() string {
	sysConfig := services.SysConfigService.BuildOpenConfig()
	if sysConfig == nil {
		return ""
	}
	data, err := json.Marshal(sysConfig)
	if err != nil {
		return ""
	}
	// json.Marshal 默认会转义 <、>、&，已能避免提前闭合 script 标签。
	return `window.__BBSGO_SITE_CONFIG__=` + string(data) + `;`
}