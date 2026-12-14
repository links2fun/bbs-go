import type { SiteConfig, Topic } from "@/lib/api/types"

/**
 * 产品默认站点名。仅在站点配置还没拿到（未安装、接口失败）时兜底，
 * 正常情况一律显示后台设置的站点标题。
 * 与 Go 端 internal/server/spa_locale.go 的 defaultSiteTitle 保持一致。
 */
export const DEFAULT_SITE_TITLE = "BBS-GO"

export function resolveSiteTitle(config: SiteConfig | null | undefined) {
  const title = config?.siteTitle?.trim()
  return title || DEFAULT_SITE_TITLE
}

type Metadata = {
  title?: string
  description?: string
  keywords?: string[]
}

export function siteTitle(config: SiteConfig | null | undefined, ...parts: Array<string | undefined>) {
  return [...parts.filter(Boolean), config?.siteTitle].filter(Boolean).join(" - ")
}

export function topicSiteTitle(config: SiteConfig | null | undefined, topic: Topic | null | undefined) {
  if (!topic) {
    return siteTitle(config)
  }

  return topic.type === 1 ? siteTitle(config, topic.content) : siteTitle(config, topic.title)
}

export function siteDescription(config: SiteConfig | null | undefined) {
  return config?.siteDescription || undefined
}

export function siteKeywords(config: SiteConfig | null | undefined) {
  return config?.siteKeywords?.length ? config.siteKeywords : undefined
}

export function siteMetadata(
  config: SiteConfig | null | undefined,
  parts: Array<string | undefined> = [],
  options: { includeSiteMeta?: boolean } = {},
): Metadata {
  return {
    title: siteTitle(config, ...parts),
    description: options.includeSiteMeta ? siteDescription(config) : undefined,
    keywords: options.includeSiteMeta ? siteKeywords(config) : undefined,
  }
}

export function safeRedirect(path: string | undefined, fallback = "/") {
  if (!path || !path.startsWith("/") || path.startsWith("//") || path.includes("\\")) {
    return fallback
  }

  try {
    const url = new URL(path, "http://local")
    if (url.origin !== "http://local" || !url.pathname.startsWith("/")) {
      return fallback
    }

    return `${url.pathname}${url.search}${url.hash}`
  } catch {
    return fallback
  }
}
