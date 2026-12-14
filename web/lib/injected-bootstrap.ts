import type { SiteConfig } from "@/lib/api/types"

type BootstrapWindow = Window & {
  // Go 端返回 SPA 入口 HTML 时注入的站点默认语言与站点公开配置
  __BBSGO_LOCALE__?: string
  __BBSGO_SITE_CONFIG__?: SiteConfig
}

function getBootstrapWindow(): BootstrapWindow | undefined {
  if (typeof window === "undefined") return undefined
  return window as BootstrapWindow
}

/** 站点默认语言：首帧直接用它，避免"先英文再切中文"的闪烁。 */
export function getInjectedLocale(): string | undefined {
  const value = getBootstrapWindow()?.__BBSGO_LOCALE__
  return typeof value === "string" && value ? value : undefined
}

/** 站点公开配置：首屏无需再等一次 /api/config/configs 请求。 */
export function getInjectedSiteConfig(): SiteConfig | undefined {
  const value = getBootstrapWindow()?.__BBSGO_SITE_CONFIG__
  return value && typeof value === "object" ? value : undefined
}