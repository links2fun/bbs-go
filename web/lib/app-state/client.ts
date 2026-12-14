"use client"

import { apiFetch } from "@/lib/api/client"
import type { SiteConfig, UserSummary } from "@/lib/api/types"
import { getInjectedSiteConfig } from "@/lib/injected-bootstrap"

export type ClientAppStateHydration = {
  config?: SiteConfig | null
  currentUser: UserSummary | null
  unreadMessageCount: number
}

export async function loadClientAppState(): Promise<ClientAppStateHydration> {
  // 站点配置已由 Go 端写进入口 HTML，命中时不再请求 /api/config/configs：
  // 首屏少一次往返，也不会出现标题、导航、页脚短暂空白。
  const injectedConfig = getInjectedSiteConfig()
  // 当前用户与未读数合并到 /api/user/bootstrap 一次取回，
  // 不再「先查当前用户、再查未读数」串行等两个往返。
  const [config, bootstrap] = await Promise.all([
    injectedConfig
      ? Promise.resolve<SiteConfig | undefined>(injectedConfig)
      : apiFetch<SiteConfig>("/api/config/configs").catch(() => undefined),
    apiFetch<{ user?: UserSummary | null; unreadMessageCount?: number }>(
      "/api/user/bootstrap"
    ).catch(() => undefined),
  ])

  return {
    config,
    currentUser: bootstrap?.user ?? null,
    unreadMessageCount: bootstrap?.unreadMessageCount ?? 0,
  }
}
