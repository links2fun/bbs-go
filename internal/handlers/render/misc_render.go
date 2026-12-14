package render

import (
	"bbs-go/internal/cache"
	"bbs-go/internal/models/constants"
	"bbs-go/internal/models/resp"
	"bbs-go/internal/pkg/bbsurls"
	"bbs-go/internal/pkg/event"
	"bbs-go/internal/pkg/ginx"
	"bbs-go/internal/pkg/locales"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/gin-gonic/gin"
	gcache "github.com/goburrow/cache"
	"github.com/mlogclub/simple/common/dates"

	"github.com/microcosm-cc/bluemonday"

	"github.com/PuerkitoBio/goquery"
	"github.com/mlogclub/simple/common/strs"
	"github.com/mlogclub/simple/common/urls"
	"github.com/mlogclub/simple/web"

	"bbs-go/internal/models"
	"bbs-go/internal/services"
)

func xssProtection(htmlContent string) string {
	ugcProtection := bluemonday.UGCPolicy() // 用户生成内容模式
	ugcProtection.AllowAttrs("class").OnElements("code")
	ugcProtection.AllowAttrs("start").OnElements("ol", "ul", "li")
	return ugcProtection.Sanitize(htmlContent)
}

// handleHtmlContent 处理html内容
func handleHtmlContent(htmlContent string) string {
	htmlContent, _ = handleHtmlContentWithTocCached(htmlContent, false)
	return htmlContent
}

func handleTopicHtmlContent(htmlContent string) (string, []resp.TopicTocItem) {
	return handleHtmlContentWithTocCached(htmlContent, true)
}

// htmlProcessed 清洗+链接处理后的结果
type htmlProcessed struct {
	content string
	toc     []resp.TopicTocItem
}

// htmlProcessCache 缓存清洗与链接改写结果。
// 清洗（bluemonday）与 DOM 解析（goquery）单次约 0.3~0.8ms，
// 评论/文章列表一次要处理几十条，重复请求命中缓存可省掉这部分纯 CPU。
// key 由「是否构建目录 + 是否开启外链跳转 + 原始 html」组成，
// 两者都是影响结果的开关，配置变化不会读到旧值。
var htmlProcessCache = gcache.NewLoadingCache(
	func(key gcache.Key) (value gcache.Value, e error) {
		s := key.(string)
		idx := strings.Index(s, "|")
		// key 形如 "<是否构建目录><是否开启外链跳转>|<html>"，首字符即 buildToc 标记
		buildToc := strings.HasPrefix(s, "1")
		value = doHandleHtmlProcessed(s[idx+1:], buildToc)
		return
	},
	gcache.WithMaximumSize(4096),
	gcache.WithExpireAfterAccess(10*time.Minute),
)

func doHandleHtmlProcessed(htmlContent string, buildToc bool) htmlProcessed {
	content, toc := handleHtmlContentWithToc(htmlContent, buildToc)
	return htmlProcessed{content: content, toc: toc}
}

// handleHtmlContentWithTocCached 与 handleHtmlContentWithToc 结果一致，但按内容缓存。
func handleHtmlContentWithTocCached(htmlContent string, buildToc bool) (string, []resp.TopicTocItem) {
	if strs.IsBlank(htmlContent) {
		return htmlContent, nil
	}
	tocFlag := "0"
	if buildToc {
		tocFlag = "1"
	}
	redirectFlag := "0"
	if services.SysConfigService.IsUrlRedirect() {
		redirectFlag = "1"
	}
	val, err := htmlProcessCache.Get(tocFlag + redirectFlag + "|" + htmlContent)
	if err != nil || val == nil {
		processed := doHandleHtmlProcessed(htmlContent, buildToc)
		return processed.content, processed.toc
	}
	processed := val.(htmlProcessed)
	return processed.content, processed.toc
}

func handleHtmlContentWithToc(htmlContent string, buildToc bool) (string, []resp.TopicTocItem) {
	htmlContent = xssProtection(htmlContent)
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlContent))
	if err != nil {
		return htmlContent, nil
	}

	doc.Find("a").Each(func(_ int, selection *goquery.Selection) {
		href := selection.AttrOr("href", "")

		if strs.IsBlank(href) {
			return
		}

		// 不是内部链接
		if !bbsurls.IsInternalUrl(href) {
			selection.SetAttr("target", "_blank")
			selection.SetAttr("rel", "external nofollow") // 标记站外链接，搜索引擎爬虫不传递权重值

			if services.SysConfigService.IsUrlRedirect() { // 开启非内部链接跳转
				newHref := urls.ParseUrl(bbsurls.AbsUrl("/redirect")).AddQuery("url", href).BuildStr()
				selection.SetAttr("href", newHref)
			}
		}

		// 如果a标签没有title，那么设置title
		title := selection.AttrOr("title", "")
		if len(title) == 0 {
			selection.SetAttr("title", selection.Text())
		}
	})

	// 处理图片
	doc.Find("img").Each(func(_ int, selection *goquery.Selection) {
		src := selection.AttrOr("src", "")

		// 处理第三方图片
		if strings.Contains(src, "qpic.cn") {
			src = urls.ParseUrl("/api/img/proxy").AddQuery("url", src).BuildStr()
		}

		// 处理图片样式
		src = HandleOssImageStyleDetail(src)

		// // 处理lazyload
		// selection.SetAttr("data-src", src)
		// selection.RemoveAttr("src")

		selection.SetAttr("src", src)
	})

	var toc []resp.TopicTocItem
	if buildToc {
		toc = buildTopicToc(doc)
	}

	if htmlStr, err := doc.Find("body").Html(); err == nil {
		return htmlStr, toc
	}
	return htmlContent, toc
}

func buildTopicToc(doc *goquery.Document) []resp.TopicTocItem {
	var toc []resp.TopicTocItem
	usedIds := make(map[string]int)
	doc.Find("h2,h3,h4").Each(func(_ int, selection *goquery.Selection) {
		title := strings.TrimSpace(selection.Text())
		if strs.IsBlank(title) {
			return
		}

		level := headingLevel(selection)
		id := uniqueHeadingId(slugHeading(title), usedIds)
		selection.SetAttr("id", id)
		toc = append(toc, resp.TopicTocItem{
			Id:    id,
			Title: title,
			Level: level,
		})
	})
	return toc
}

func headingLevel(selection *goquery.Selection) int {
	switch goquery.NodeName(selection) {
	case "h2":
		return 2
	case "h3":
		return 3
	case "h4":
		return 4
	default:
		return 0
	}
}

func slugHeading(title string) string {
	var builder strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(title) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			builder.WriteRune(r)
			lastDash = false
			continue
		}
		if !lastDash {
			builder.WriteRune('-')
			lastDash = true
		}
	}

	slug := strings.Trim(builder.String(), "-")
	if strs.IsBlank(slug) {
		return "section"
	}
	return "topic-heading-" + slug
}

func uniqueHeadingId(base string, usedIds map[string]int) string {
	count := usedIds[base]
	usedIds[base] = count + 1
	if count == 0 {
		return base
	}
	return fmt.Sprintf("%s-%d", base, count+1)
}

/*
BuildLoginSuccess 处理登录成功后的返回数据

Parameter:

	user - login user
	redirect - 登录来源地址，需要控制登录成功之后跳转到该地址
*/
func BuildLoginSuccess(ctx *gin.Context, user *models.User, redirect string) *web.JsonResult {
	if user == nil || user.Status != constants.StatusOk {
		return web.JsonErrorMsg(locales.Get("errors.user_not_found_or_disabled"))
	}
	token, err := services.UserTokenService.Generate(user.Id)
	if err != nil {
		return web.JsonError(err)
	}
	ginx.SetCookieKV(ctx, constants.CookieTokenKey, token, ginx.CookieHTTPOnly(true), ginx.CookieExpires(365*24*time.Hour))
	event.Send(event.UserLoginEvent{
		UserId:     user.Id,
		LoginTime:  dates.NowTimestamp(),
		IsNewLogin: true,
	})

	// 与「登录态访问」每日只发一次去重
	cache.DailyVisitCache.MarkSentToday(user.Id)

	return web.NewEmptyRspBuilder().
		Put("token", token).
		Put("user", BuildUserProfile(user)).
		Put("redirect", redirect).JsonResult()
}
