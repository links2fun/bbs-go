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
  const [config, currentUser] = await Promise.all([
    injectedConfig
      ? Promise.resolve<SiteConfig | undefined>(injectedConfig)
      : apiFetch<SiteConfig>("/api/config/configs").catch(() => undefined),
    apiFetch<UserSummary | null>("/api/user/current").catch(() => null),
  ])
  const unreadMessageCount = currentUser
    ? await apiFetch<{ count?: number }>("/api/user/msg_recent")
        .then((data) => data.count || 0)
        .catch(() => 0)
    : 0

  return {
    config,
    currentUser,
    unreadMessageCount,
  }
}
