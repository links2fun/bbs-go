"use client"

import * as React from "react"

import { useIsLogin } from "@/components/app/app-provider"
import {
  usePathname,
  useRouter,
  useSearchParams,
} from "@/lib/router/navigation"

/** 拼出带 redirect 的登录地址，登录后回到当前页面。 */
export function signinPathFor(fullPath: string) {
  const redirect = fullPath.startsWith("/user/signin") ? "/" : fullPath
  return `/user/signin?redirect=${encodeURIComponent(redirect)}`
}

/**
 * 动作类按钮（签到、点赞、收藏、投票等）的前置登录校验。
 *
 * 已登录返回 true；未登录直接跳到登录页并带上当前地址，返回 false。
 * 这样未登录用户不会先发出一个注定失败的请求、再被 toast 告知"请先登录"。
 */
export function useRequireLogin() {
  const isLogin = useIsLogin()
  const pathname = usePathname()
  const searchParams = useSearchParams()
  const router = useRouter()

  return React.useCallback(() => {
    if (isLogin) return true

    const search = searchParams.toString()
    router.push(signinPathFor(search ? `${pathname}?${search}` : pathname))
    return false
  }, [isLogin, pathname, router, searchParams])
}