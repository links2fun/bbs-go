package server

import (
	"strings"
	"testing"
)

const testShellHTML = `<!doctype html>
<html lang="en-US">
  <head>
    <meta charset="UTF-8" />
    <title>BBS-GO</title>
  </head>
  <body><div id="root"></div></body>
</html>`

func TestInjectSiteTitleReplacesDefault(t *testing.T) {
	got := injectSiteTitle(testShellHTML, "酷猫工头")

	if !strings.Contains(got, "<title>酷猫工头</title>") {
		t.Fatalf("site title not injected: %s", got)
	}
	if strings.Contains(got, "<title>BBS-GO</title>") {
		t.Fatalf("default title should be replaced: %s", got)
	}
	if strings.Count(got, "<title>") != 1 {
		t.Fatalf("expect exactly one title tag: %s", got)
	}
}

func TestInjectSiteTitleKeepsDefaultWhenEmpty(t *testing.T) {
	for _, title := range []string{"", "   "} {
		if got := injectSiteTitle(testShellHTML, title); got != testShellHTML {
			t.Fatalf("empty title should keep shell unchanged, got: %s", got)
		}
	}
}

func TestInjectSiteTitleAppendsWhenMissing(t *testing.T) {
	shell := `<html><head><meta charset="utf-8" /></head><body></body></html>`
	got := injectSiteTitle(shell, "酷猫工头")

	want := `<html><head><meta charset="utf-8" /><title>酷猫工头</title></head><body></body></html>`
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestInjectSiteTitleEscapesAndKeepsDollarLiteral(t *testing.T) {
	// 站点名里的 < > & 必须转义，$ 不能被当成替换模板的分组引用
	got := injectSiteTitle(testShellHTML, `A&B <b> $1`)

	if !strings.Contains(got, "<title>A&amp;B &lt;b&gt; $1</title>") {
		t.Fatalf("title not escaped correctly: %s", got)
	}
}

func TestInjectSiteTitleTrimsWhitespace(t *testing.T) {
	got := injectSiteTitle(testShellHTML, "  酷猫工头  ")

	if !strings.Contains(got, "<title>酷猫工头</title>") {
		t.Fatalf("title should be trimmed: %s", got)
	}
}