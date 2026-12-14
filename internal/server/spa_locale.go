package server

import (
	"encoding/json"
	"html"
	"regexp"
	"strconv"
	"strings"

	"bbs-go/internal/models/dto"
	"bbs-go/internal/services"
)

// defaultSiteTitle 产品默认名：仅在站点未安装、或后台没填站点标题时兜底。
// 入口 HTML 的 <title> 已不再写死，统一由这里注入。
const defaultSiteTitle = "BBS-GO"

var (
	htmlLangPattern  = regexp.MustCompile(`(<html[^>]*\s)lang="[^"]*"`)
	htmlTitlePattern = regexp.MustCompile(`(?is)<title[^>]*>.*?</title>`)
)

// injectSiteLocale 把站点语言与站点公开配置写进 SPA 入口 HTML：
//  1. 修正 <html lang="...">，让 HTML 语义与页面语言一致；
//  2. 把构建时写死的 <title>BBS-GO</title> 换成后台设置的站点名称，
//     避免首屏加载期间浏览器标签页显示 "BBS-GO"；
//  3. 注入 window.__BBSGO_LOCALE__，前端首帧即可同步读到正确语言，
//     避免"先渲染英文、拿到 /api/config/configs 后再跳成中文"的闪烁；
//  4. 注入 window.__BBSGO_SITE_CONFIG__，前端挂载后无需再等一次
//     /api/config/configs 请求即可渲染站点标题、导航、页脚等内容。
func injectSiteLocale(body []byte) []byte {
	lang := string(services.SysConfigService.GetLanguage())
	sysConfig := services.SysConfigService.BuildOpenConfig()
	page := string(body)

	if htmlLangPattern.MatchString(page) {
		page = htmlLangPattern.ReplaceAllString(page, `${1}lang="`+lang+`"`)
	} else if idx := strings.Index(page, "<html"); idx >= 0 {
		if end := strings.Index(page[idx:], ">"); end >= 0 {
			pos := idx + end
			page = page[:pos] + ` lang="` + lang + `"` + page[pos:]
		}
	}

	page = injectSiteTitle(page, siteTitleOf(sysConfig))

	script := `<script>window.__BBSGO_LOCALE__=` + strconv.Quote(lang) + `;` + siteConfigScript(sysConfig) + `</script>`
	if idx := strings.Index(page, "</head>"); idx >= 0 {
		page = page[:idx] + script + page[idx:]
	} else {
		page += script
	}

	return []byte(page)
}

func siteTitleOf(sysConfig *dto.SysConfigOpenResponse) string {
	if sysConfig != nil {
		if title := strings.TrimSpace(sysConfig.SiteTitle); title != "" {
			return title
		}
	}
	return defaultSiteTitle
}

// injectSiteTitle 用站点名称替换入口 HTML 里的 <title>。
// siteTitle 为空（未安装、或后台没设置）时保持构建时的默认标题。
// 标题按 HTML 文本转义后写入，站点名里出现 < > & 也不会破坏文档结构。
func injectSiteTitle(htmlText string, siteTitle string) string {
	siteTitle = strings.TrimSpace(siteTitle)
	if siteTitle == "" {
		return htmlText
	}

	tag := "<title>" + html.EscapeString(siteTitle) + "</title>"
	if htmlTitlePattern.MatchString(htmlText) {
		// 用 ReplaceAllStringFunc 而不是 ReplaceAllString，防止站点名里的 $ 被当作分组引用
		return htmlTitlePattern.ReplaceAllStringFunc(htmlText, func(string) string {
			return tag
		})
	}
	if idx := strings.Index(htmlText, "</head>"); idx >= 0 {
		return htmlText[:idx] + tag + htmlText[idx:]
	}
	return htmlText
}

// siteConfigScript 生成站点公开配置的内联脚本片段。
// 站点未安装或序列化失败时返回空串，前端会回退到 /api/config/configs。
func siteConfigScript(sysConfig *dto.SysConfigOpenResponse) string {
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