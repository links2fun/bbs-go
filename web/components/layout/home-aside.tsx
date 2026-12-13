"use client"

import * as React from "react"
import Link from "@/components/common/link"
import { Laptop, Moon, Sun, Trophy } from "lucide-react"

import { UserAvatar } from "@/components/common/avatar"
import { CheckInCard, TasksUserCard } from "@/components/tasks/task-widgets"
import { useTheme } from "@/components/theme-provider"
import { Button } from "@/components/ui/button"
import { useAppState } from "@/components/app/app-provider"
import { apiFetch } from "@/lib/api/client"
import type { Badge, UserSummary } from "@/lib/api/types"
import type { FriendLink } from "@/lib/api/misc"
import type { TFunction } from "@/lib/i18n"
import { useI18n } from "@/lib/i18n/provider"
import { cn } from "@/lib/utils"

function displayName(user: UserSummary) {
  return user.nickname || user.username || "User"
}

function WidgetCard({
  title,
  actions,
  children,
}: {
  title?: string
  actions?: React.ReactNode
  children: React.ReactNode
}) {
  return (
    <section className="rounded-md bg-background px-3 py-1">
      {title || actions ? (
        <div className="flex items-center justify-between border-b py-2 text-base font-medium">
          <span>{title}</span>
          {actions ? (
            <div className="shrink-0 text-sm font-normal">{actions}</div>
          ) : null}
        </div>
      ) : null}
      <div className="py-2 break-all">{children}</div>
    </section>
  )
}

function SiteNotice({ title, content }: { title: string; content?: string }) {
  if (!content) {
    return null
  }

  return (
    <WidgetCard title={title}>
      <div
        className="prose prose-sm max-w-none text-sm text-muted-foreground"
        dangerouslySetInnerHTML={{ __html: content }}
      />
    </WidgetCard>
  )
}

function ScoreRank({
  title,
  users,
  t,
}: {
  title: string
  users: UserSummary[]
  t: TFunction
}) {
  if (!users.length) {
    return null
  }

  return (
    <WidgetCard title={title}>
      <ul className="score-rank">
        {users.slice(0, 10).map((user) => (
          <li
            key={user.id}
            className="flex list-none items-center border-b py-2.5 text-[13px] last:border-b-0"
          >
            <UserAvatar user={user} size={35} />
            <div className="ml-[9px] w-full text-xs leading-[1.4]">
              <Link
                href={`/user/${user.id}`}
                className="block text-sm leading-5 text-foreground hover:text-sky-500/80"
              >
                {displayName(user)}
              </Link>
              <p className="block text-[11px] leading-5 text-muted-foreground">
                {user.topicCount ?? 0} {t("component.scoreRank.topic")}{" "}
                <span>•</span> {user.commentCount ?? 0}{" "}
                {t("component.scoreRank.comment")}
              </p>
            </div>
            <div className="w-[120px]">
              <span className="float-right inline-flex h-[21px] items-center rounded-xl bg-muted px-1.5 text-xs leading-[21px] text-muted-foreground [text-shadow:0_0_1px_#fff]">
                <Trophy className="mr-[3px] size-3" />
                <span>{user.score ?? 0}</span>
              </span>
            </div>
          </li>
        ))}
      </ul>
    </WidgetCard>
  )
}

function FriendLinks({
  title,
  more,
  links,
}: {
  title: string
  more: string
  links: FriendLink[]
}) {
  if (!links.length) {
    return null
  }

  return (
    <WidgetCard
      title={title}
      actions={
        <Link
          href="/links"
          className="text-muted-foreground hover:text-primary"
        >
          {more}
        </Link>
      }
    >
      <ul className="links">
        {links.map((link) => (
          <li key={link.id} className="link">
            <a
              href={link.url || "#"}
              title={link.title}
              className="link-title"
              target="_blank"
              rel="noreferrer"
            >
              {link.title}
            </a>
            {link.summary ? (
              <p className="link-summary">{link.summary}</p>
            ) : null}
          </li>
        ))}
      </ul>
    </WidgetCard>
  )
}

function ThemeSwitcher({ t }: { t: TFunction }) {
  const { theme, setTheme } = useTheme()
  const active = theme ?? "system"
  const options = [
    { value: "system", icon: Laptop, label: t("common.theme.system") },
    { value: "light", icon: Sun, label: t("common.theme.light") },
    { value: "dark", icon: Moon, label: t("common.theme.dark") },
  ] as const

  return (
    <div className="grid grid-cols-3 gap-1">
      {options.map((option) => {
        const Icon = option.icon
        const selected = active === option.value
        return (
          <button
            key={option.value}
            type="button"
            onClick={() => setTheme(option.value)}
            className={cn(
              "inline-flex items-center justify-center gap-1 rounded-md border px-2 py-1.5 text-xs transition-colors",
              selected
                ? "border-border bg-muted text-foreground"
                : "border-transparent text-muted-foreground hover:bg-muted/60 hover:text-foreground"
            )}
          >
            <Icon className="size-3.5" />
            {option.label}
          </button>
        )
      })}
    </div>
  )
}

function ThemeCard({ t }: { t: TFunction }) {
  return (
    <section className="rounded-md bg-background px-3 py-3">
      <div className="mb-2 text-xs text-muted-foreground">
        {t("component.guestAuth.theme")}
      </div>
      <ThemeSwitcher t={t} />
    </section>
  )
}

function GuestAuthCard({ t }: { t: TFunction }) {
  return (
    <section className="rounded-md bg-background px-3 py-3">
      <div className="text-sm font-medium text-foreground">
        {t("component.guestAuth.title")}
      </div>
      <p className="mt-1 text-xs leading-5 text-muted-foreground">
        {t("component.guestAuth.description")}
      </p>
      <div className="mt-3 flex gap-2">
        <Button size="sm" className="flex-1" asChild>
          <Link href="/user/signup">{t("component.guestAuth.register")}</Link>
        </Button>
        <Button size="sm" variant="outline" className="flex-1" asChild>
          <Link href="/user/signin">{t("component.guestAuth.login")}</Link>
        </Button>
      </div>
    </section>
  )
}

export function HomeAside() {
  const { config, currentUser: user } = useAppState()
  const { t } = useI18n()
  const [scoreRank, setScoreRank] = React.useState<UserSummary[]>([])
  const [friendLinks, setFriendLinks] = React.useState<FriendLink[]>([])
  const [badges, setBadges] = React.useState<Badge[]>([])

  React.useEffect(() => {
    let mounted = true
    void Promise.all([
      apiFetch<UserSummary[]>("/api/user/score/rank").catch(() => []),
      apiFetch<FriendLink[]>("/api/link/top_links").catch(() => []),
    ]).then(([nextScoreRank, nextLinks]) => {
      if (!mounted) return
      setScoreRank(Array.isArray(nextScoreRank) ? nextScoreRank : [])
      setFriendLinks(Array.isArray(nextLinks) ? nextLinks : [])
    })

    return () => {
      mounted = false
    }
  }, [])

  React.useEffect(() => {
    if (!user) {
      setBadges([])
      return
    }
    let mounted = true
    void apiFetch<Badge[]>("/api/badge/badges", {
      params: { userId: user.id },
    })
      .then((nextBadges) => {
        if (mounted) setBadges(nextBadges || [])
      })
      .catch(() => {
        if (mounted) setBadges([])
      })

    return () => {
      mounted = false
    }
  }, [user])

  return (
    <>
      <SiteNotice
        title={t("component.siteNotice.title")}
        content={config?.siteNotification}
      />
      {user ? (
        <>
          <TasksUserCard user={user} badges={badges} />
          <CheckInCard />
        </>
      ) : (
        <GuestAuthCard t={t} />
      )}
      <ScoreRank
        title={t("component.scoreRank.title")}
        users={scoreRank}
        t={t}
      />
      <ThemeCard t={t} />
      <FriendLinks
        title={t("component.friendLinks.title")}
        more={t("component.friendLinks.more")}
        links={friendLinks}
      />
    </>
  )
}
