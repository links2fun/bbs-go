package markdown

import (
	"bbs-go/internal/pkg/html"
	"crypto/sha256"
	"encoding/hex"
	"sync"
	"time"

	"github.com/88250/lute"
	"github.com/goburrow/cache"
	"github.com/mlogclub/simple/common/strs"
)

var (
	engine *lute.Lute
	once   sync.Once

	// hashKeyLen sha256 十六进制长度 + 1 位分隔符
	hashKeyLen = sha256.Size*2 + 1

	// htmlCache 按正文哈希缓存渲染结果。
	// 列表页每页都要把 30 条正文渲染成 HTML 再取摘要，重复访问同一页时这部分是纯浪费；
	// 缓存后除首次外都命中内存。正文不会原地修改（编辑产生新内容），用内容哈希做 key 即可。
	// key 里带上原文（哈希 + 分隔符 + 正文），因为 LoadingCache 只能从 key 计算 value。
	htmlCache = cache.NewLoadingCache(
		func(key cache.Key) (value cache.Value, e error) {
			s := key.(string)
			// 前 64 位是 sha256 十六进制，第 65 位是分隔符
			value = getEngine().MarkdownStr("", s[hashKeyLen:])
			return
		},
		cache.WithMaximumSize(4096),
		cache.WithExpireAfterAccess(10*time.Minute),
	)
)

func getEngine() *lute.Lute {
	once.Do(func() {
		engine = lute.New(func(lute *lute.Lute) {
			// lute.SetToC(true)
			lute.SetSanitize(true)
			lute.SetGFMTaskListItem(true)
		})
	})
	return engine
}

func ToHTML(markdownStr string) string {
	if strs.IsBlank(markdownStr) {
		return ""
	}
	return getEngine().MarkdownStr("", markdownStr)
}

// ToHTMLCached 与 ToHTML 结果完全一致，但按正文哈希缓存，适合列表等高重复场景。
func ToHTMLCached(markdownStr string) string {
	if strs.IsBlank(markdownStr) {
		return ""
	}
	sum := sha256.Sum256([]byte(markdownStr))
	val, err := htmlCache.Get(hex.EncodeToString(sum[:]) + "|" + markdownStr)
	if err != nil || val == nil {
		// 缓存异常时退化为直接渲染，保证功能不受影响
		return ToHTML(markdownStr)
	}
	return val.(string)
}

func GetSummary(markdownStr string, summaryLen int) string {
	htmlStr := ToHTMLCached(markdownStr)
	return html.GetSummary(htmlStr, summaryLen)
}
