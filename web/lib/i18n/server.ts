import { getSiteConfig } from "@/lib/api/site"

import { createT, ensureLocaleMessages, normalizeLocale } from "."

export async function getServerLocale(fallback?: string) {
  if (fallback) {
    return normalizeLocale(fallback)
  }

  const config = await getSiteConfig().catch(() => null)
  return normalizeLocale(config?.language)
}

export async function getServerT(fallback?: string) {
  const locale = await getServerLocale(fallback)
  await ensureLocaleMessages(locale)
  return createT(locale)
}
