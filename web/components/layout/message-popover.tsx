"use client"

import * as React from "react"
import Link from "@/components/common/link"
import {
  Bell,
  ChevronRight,
  Heart,
  Info,
  Loader2,
  MessageCircle,
  UserPlus,
} from "lucide-react"

import {
  useAppState,
  useSetUnreadMessageCount,
} from "@/components/app/app-provider"
import { UserAvatar } from "@/components/common/avatar"
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover"
import { apiFetch } from "@/lib/api/client"
import type { PageData, UserMessage, UserSummary } from "@/lib/api/types"
import { prettyDate } from "@/lib/format"
import type { TFunction } from "@/lib/i18n"
import { useI18n } from "@/lib/i18n/provider"
import { cn } from "@/lib/utils"

type Filter = "all" | "like" | "reply" | "follow" | "system"

// 后端消息类型：0 话题评论 / 1 评论回复 / 2 点赞 / 3 收藏 / 4 推荐
// 5 话题删除 / 6 文章评论 / 7 升级 / 8 勋章 / 9 回答被采纳
const LIKE_TYPES = [2, 3, 4]
const REPLY_TYPES = [0, 1, 6, 9]
const SYSTEM_TYPES = [5, 7, 8]

const FILTERS: Filter[] = ["all", "like", "reply", "follow", "system"]

function matchFilter(type: number | undefined, filter: Filter) {
  if (filter === "all" || filter === "follow") return true
  const value = type ?? 0
  if (filter === "like") return LIKE_TYPES.includes(value)
  if (filter === "reply") return REPLY_TYPES.includes(value)
  return SYSTEM_TYPES.includes(value)
}

function filterLabel(t: TFunction, filter: Filter) {
  return t(`component.messagePopover.${filter}`)
}

export function MessagePopover({ count }: { count: number }) {
  const { currentUser } = useAppState()
  const setUnreadMessageCount = useSetUnreadMessageCount()
  const { t } = useI18n()
  const [open, setOpen] = React.useState(false)
  const [filter, setFilter] = React.useState<Filter>("all")
  const [messages, setMessages] = React.useState<UserMessage[]>([])
  const [fans, setFans] = React.useState<UserSummary[]>([])
  const [loading, setLoading] = React.useState(false)
  const [loaded, setLoaded] = React.useState(false)

  const load = React.useCallback(async () => {
    if (!currentUser) return
    setLoading(true)
    try {
      const [messageData, fanData] = await Promise.all([
        apiFetch<PageData<UserMessage>>("/api/user/messages").catch(
          () => null
        ),
        apiFetch<PageData<UserSummary>>("/api/fans/recent/fans", {
          params: { userId: String(currentUser.id) },
        }).catch(() => null),
      ])
      setMessages(
        Array.isArray(messageData?.results) ? messageData.results : []
      )
      setFans(Array.isArray(fanData?.results) ? fanData.results : [])
      // 该接口会把当前用户的消息全部标记为已读，同步清掉角标
      setUnreadMessageCount(0)
    } finally {
      setLoading(false)
      setLoaded(true)
    }
  }, [currentUser, setUnreadMessageCount])

  function handleOpenChange(next: boolean) {
    setOpen(next)
    if (next && !loaded) void load()
  }

  const visibleMessages = React.useMemo(
    () =>
      filter === "follow"
        ? []
        : messages.filter((item) => matchFilter(item.type, filter)),
    [messages, filter]
  )
  const showFans = filter === "all" || filter === "follow"
  const isEmpty =
    !loading && visibleMessages.length === 0 && (!showFans || !fans.length)

  return (
    <Popover open={open} onOpenChange={handleOpenChange}>
      <PopoverTrigger asChild>
        <button
          type="button"
          aria-label={t("component.messagePopover.title")}
          className="relative inline-flex h-8 w-8 cursor-pointer items-center justify-center rounded-md text-sm font-medium whitespace-nowrap transition-colors hover:bg-accent hover:text-accent-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:outline-none [&_svg]:pointer-events-none [&_svg]:shrink-0"
        >
          {count > 0 ? (
            // 有未读：实心蓝铃铛
            <Bell
              size={18}
              className="animate-swing fill-primary text-primary"
            />
          ) : (
            // 无未读：中空描边铃铛
            <Bell size={18} className="text-muted-foreground" />
          )}
          {count > 0 ? (
            <span className="absolute -top-0.5 -right-0.5 inline-flex h-4 min-w-4 items-center justify-center rounded-full bg-primary px-1 text-[10px] leading-none font-medium text-primary-foreground">
              {count > 99 ? "99+" : count}
            </span>
          ) : null}
        </button>
      </PopoverTrigger>
      <PopoverContent
        align="end"
        sideOffset={8}
        className="w-[min(92vw,360px)] gap-0 overflow-hidden p-0"
      >
        <div className="flex items-center justify-between border-b px-3 py-2.5">
          <span className="text-sm font-semibold text-foreground">
            {t("component.messagePopover.title")}
          </span>
          {count > 0 ? (
            <span className="text-xs text-muted-foreground">
              {t("component.messagePopover.unreadCount", { count })}
            </span>
          ) : null}
        </div>

        <div className="flex border-b">
          {FILTERS.map((item) => (
            <button
              key={item}
              type="button"
              onClick={() => setFilter(item)}
              className={cn(
                "-mb-px flex-1 cursor-pointer border-b-2 px-1 py-2 text-xs transition-colors",
                filter === item
                  ? "border-primary font-medium text-foreground"
                  : "border-transparent text-muted-foreground hover:text-foreground"
              )}
            >
              {filterLabel(t, item)}
            </button>
          ))}
        </div>

        <div className="max-h-[360px] overflow-y-auto">
          {loading ? (
            <div className="flex items-center justify-center gap-2 py-10 text-xs text-muted-foreground">
              <Loader2 className="size-4 animate-spin" />
              {t("component.messagePopover.loading")}
            </div>
          ) : isEmpty ? (
            <div className="py-10 text-center text-xs text-muted-foreground">
              {t("component.messagePopover.empty")}
            </div>
          ) : (
            <ul className="divide-y">
              {visibleMessages.map((message) => (
                <MessageItem
                  key={message.id}
                  message={message}
                  t={t}
                  onNavigate={() => setOpen(false)}
                />
              ))}
              {showFans
                ? fans.map((fan) => (
                    <FanItem
                      key={`fan-${fan.id}`}
                      fan={fan}
                      t={t}
                      onNavigate={() => setOpen(false)}
                    />
                  ))
                : null}
            </ul>
          )}
        </div>

        <Link
          href="/user/messages"
          onClick={() => setOpen(false)}
          className="flex items-center justify-center gap-1 border-t px-3 py-2.5 text-xs font-medium text-muted-foreground transition-colors hover:bg-muted/60 hover:text-foreground"
        >
          {t("component.messagePopover.viewAll")}
          <ChevronRight className="size-3" />
        </Link>
      </PopoverContent>
    </Popover>
  )
}

function ItemIcon({ type }: { type?: number }) {
  const value = type ?? 0
  if (LIKE_TYPES.includes(value)) {
    return <Heart className="size-3.5 text-rose-500" />
  }
  if (REPLY_TYPES.includes(value)) {
    return <MessageCircle className="size-3.5 text-sky-500" />
  }
  return <Info className="size-3.5 text-amber-500" />
}

function MessageItem({
  message,
  t,
  onNavigate,
}: {
  message: UserMessage
  t: TFunction
  onNavigate: () => void
}) {
  const href = message.detailUrl || "/user/messages"
  const unread = (message.status ?? 1) === 0
  const excerpt = message.content || message.quoteContent || ""

  return (
    <li>
      <Link
        href={href}
        onClick={onNavigate}
        className="flex gap-2.5 px-3 py-2.5 transition-colors hover:bg-muted/60"
      >
        <div className="relative shrink-0">
          <UserAvatar user={message.from} size={32} />
          {message.from?.id ? (
            <span className="absolute -right-1 -bottom-1 flex size-4 items-center justify-center rounded-full bg-background ring-1 ring-border">
              <ItemIcon type={message.type} />
            </span>
          ) : null}
        </div>
        <div className="min-w-0 flex-1">
          <div className="flex items-center gap-1.5">
            <span className="truncate text-xs font-medium text-foreground">
              {message.from?.nickname ||
                message.from?.username ||
                t("component.messagePopover.systemSender")}
            </span>
            <span className="shrink-0 truncate text-xs text-muted-foreground">
              {message.title}
            </span>
            {unread ? (
              <span className="ml-auto size-1.5 shrink-0 rounded-full bg-primary" />
            ) : null}
          </div>
          {excerpt ? (
            <p className="mt-1 line-clamp-2 text-xs leading-5 break-words text-muted-foreground">
              {excerpt}
            </p>
          ) : null}
          {message.createTime ? (
            <div className="mt-1 text-[11px] text-muted-foreground/80">
              {prettyDate(message.createTime, t)}
            </div>
          ) : null}
        </div>
      </Link>
    </li>
  )
}

function FanItem({
  fan,
  t,
  onNavigate,
}: {
  fan: UserSummary
  t: TFunction
  onNavigate: () => void
}) {
  return (
    <li>
      <Link
        href={`/user/${fan.id}`}
        onClick={onNavigate}
        className="flex items-center gap-2.5 px-3 py-2.5 transition-colors hover:bg-muted/60"
      >
        <div className="relative shrink-0">
          <UserAvatar user={fan} size={32} />
          <span className="absolute -right-1 -bottom-1 flex size-4 items-center justify-center rounded-full bg-background ring-1 ring-border">
            <UserPlus className="size-3.5 text-emerald-500" />
          </span>
        </div>
        <div className="min-w-0 flex-1">
          <div className="truncate text-xs font-medium text-foreground">
            {fan.nickname || fan.username}
          </div>
          <p className="mt-0.5 text-xs text-muted-foreground">
            {t("component.messagePopover.followYou")}
          </p>
        </div>
      </Link>
    </li>
  )
}
