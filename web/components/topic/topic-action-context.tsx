"use client"

import * as React from "react"

import { useCurrentUser } from "@/components/app/app-provider"
import { apiFetch, toFormData } from "@/lib/api/client"
import type { EntityId } from "@/lib/api/types"
import { useI18n } from "@/lib/i18n/provider"
import { toast, useToastActions } from "@/lib/toast"
import { useRequireLogin } from "@/lib/use-require-login"

type ActionSource = "side" | "detail"

type TopicActionContextValue = {
  topicId: EntityId
  liked: boolean
  favorited: boolean
  likeCount: number
  commentCount: number
  /** 是否是自己发布的内容（此时不允许点赞） */
  likeBlocked: boolean
  toggleLike: (source: ActionSource) => Promise<void>
  toggleFavorite: (source: ActionSource) => Promise<void>
  scrollToComment: () => void
  scrollToTop: () => void
}

const TopicActionContext = React.createContext<TopicActionContextValue | null>(
  null
)

export function TopicActionProvider({
  topicId,
  authorId,
  liked: initialLiked,
  favorited: initialFavorited,
  likeCount: initialLikeCount,
  commentCount,
  children,
}: {
  topicId: EntityId
  authorId?: EntityId
  liked?: boolean
  favorited?: boolean
  likeCount?: number
  commentCount?: number
  children: React.ReactNode
}) {
  const { t } = useI18n()
  const { catchError } = useToastActions()
  const requireLogin = useRequireLogin()
  const currentUser = useCurrentUser()
  const likeBlocked = Boolean(
    authorId && currentUser?.id && String(currentUser.id) === String(authorId)
  )
  const [liked, setLiked] = React.useState(Boolean(initialLiked))
  const [favorited, setFavorited] = React.useState(Boolean(initialFavorited))
  const [likeCount, setLikeCount] = React.useState(initialLikeCount || 0)
  const [likePending, setLikePending] = React.useState(false)
  const [favoritePending, setFavoritePending] = React.useState(false)

  const toggleLike = React.useCallback(
    async (source: ActionSource) => {
      if (likePending) return
      // 未登录先跳登录页；自己的内容不允许点赞
      if (!requireLogin() || likeBlocked) return
      const nextLiked = !liked
      const previousLiked = liked
      const previousCount = likeCount
      setLikePending(true)
      setLiked(nextLiked)
      setLikeCount((current) =>
        nextLiked ? current + 1 : Math.max(0, current - 1)
      )

      try {
        await apiFetch(nextLiked ? "/api/like/like" : "/api/like/unlike", {
          method: "POST",
          body: toFormData({ entityType: "topic", entityId: topicId }),
        })
        if (source === "side") {
          toast.success(
            t(
              nextLiked
                ? "component.sideActionBar.likeSuccess"
                : "component.sideActionBar.likeCancel"
            )
          )
        } else {
          toast.success(t("pages.topic.detail.likeSuccess"))
        }
      } catch (error) {
        setLiked(previousLiked)
        setLikeCount(previousCount)
        catchError(error)
      } finally {
        setLikePending(false)
      }
    },
    [catchError, likeBlocked, likeCount, likePending, liked, requireLogin, t, topicId]
  )

  const toggleFavorite = React.useCallback(
    async (source: ActionSource) => {
      if (favoritePending) return
      if (!requireLogin()) return
      const nextFavorited = !favorited
      const previousFavorited = favorited
      setFavoritePending(true)
      setFavorited(nextFavorited)

      try {
        await apiFetch(
          nextFavorited ? "/api/favorite/add" : "/api/favorite/delete",
          {
            method: "POST",
            body: toFormData({ entityType: "topic", entityId: topicId }),
          }
        )
        if (source === "side") {
          toast.success(
            t(
              nextFavorited
                ? "component.sideActionBar.favoriteSuccess"
                : "component.sideActionBar.favoriteCancel"
            )
          )
        } else {
          toast.success(t("pages.topic.detail.favoriteSuccess"))
        }
      } catch (error) {
        setFavorited(previousFavorited)
        catchError(error)
      } finally {
        setFavoritePending(false)
      }
    },
    [catchError, favoritePending, favorited, requireLogin, t, topicId]
  )

  const value = React.useMemo<TopicActionContextValue>(
    () => ({
      topicId,
      liked,
      favorited,
      likeCount,
      commentCount: commentCount || 0,
      likeBlocked,
      toggleLike,
      toggleFavorite,
      scrollToComment: () => {
        const element = document.getElementById("JComment")
        if (element) {
          window.scrollTo({ top: element.offsetTop, behavior: "smooth" })
        }
      },
      scrollToTop: () => window.scrollTo({ top: 0, behavior: "smooth" }),
    }),
    [
      commentCount,
      favorited,
      likeBlocked,
      likeCount,
      liked,
      toggleFavorite,
      toggleLike,
      topicId,
    ]
  )

  return (
    <TopicActionContext.Provider value={value}>
      {children}
    </TopicActionContext.Provider>
  )
}

export function useTopicActions() {
  const value = React.useContext(TopicActionContext)
  if (!value) {
    throw new Error("useTopicActions must be used within TopicActionProvider")
  }
  return value
}
