import i18next, { createInstance, type i18n as I18nextInstance } from "i18next"
import { initReactI18next } from "react-i18next"

import zhCN from "./messages/zh-CN"

// 语言包用 as const 定义，字面量类型过窄；这里放宽为 string，保留 key 结构
type RelaxStrings<T> = {
  [K in keyof T]: T[K] extends string ? string : RelaxStrings<T[K]>
}

export type Messages = RelaxStrings<typeof zhCN>
export type Locale = "zh-CN" | "zh-TW" | "en-US"
export type TFunction = (key: string, params?: Record<string, string | number>) => string

export const supportedLocales: Locale[] = ["zh-CN", "zh-TW", "en-US"]

// 简体中文是站点内置默认语言，随主包静态加载：既作为首屏兜底，
// 也保证任何语言切换的中间态都不会渲染出原始 key。
const loadedMessages: Partial<Record<Locale, Messages>> = {
  "zh-CN": zhCN as Messages,
}

// 其余语言按需加载，中文用户首屏不再为英文、繁体各下载 60+ KB。
const messageLoaders: Record<Locale, () => Promise<Messages>> = {
  "zh-CN": () => Promise.resolve(zhCN as Messages),
  "zh-TW": () =>
    import("./messages/zh-TW").then((mod) => mod.default as Messages),
  "en-US": () =>
    import("./messages/en-US").then((mod) => mod.default as Messages),
}

/** 已加载过的语言包，未加载返回 undefined。 */
export function getLoadedMessages(locale: Locale): Messages | undefined {
  return loadedMessages[locale]
}

/** 确保指定语言包已加载，可重复调用。 */
export async function ensureLocaleMessages(locale: Locale): Promise<Messages> {
  const cached = loadedMessages[locale]
  if (cached) return cached

  const messages = await messageLoaders[locale]()
  loadedMessages[locale] = messages
  return messages
}

function buildResources(): Record<Locale, { translation: Messages }> {
  const resources = {} as Record<Locale, { translation: Messages }>
  for (const locale of supportedLocales) {
    const messages = loadedMessages[locale]
    if (messages) {
      resources[locale] = { translation: messages }
    }
  }
  return resources
}

const i18nextBaseOptions = {
  fallbackLng: { "zh-TW": ["zh-CN", "en-US"], default: ["en-US"] },
  supportedLngs: supportedLocales,
  defaultNS: "translation",
  interpolation: {
    escapeValue: false,
    prefix: "{",
    suffix: "}",
  },
  react: {
    useSuspense: false,
  },
  returnNull: false,
  initAsync: false,
} as const

export function normalizeLocale(value: unknown): Locale {
  return value === "zh-CN" || value === "zh-TW" || value === "en-US"
    ? value
    : "zh-CN"
}

export function createI18nextInstance(locale: Locale = "zh-CN"): I18nextInstance {
  const instance = createInstance()
  void instance.use(initReactI18next).init({
    ...i18nextBaseOptions,
    lng: locale,
    resources: buildResources(),
  })
  return instance
}

export function createT(locale: Locale): TFunction {
  // 语言包尚未加载时退化为已加载的兜底语言（简体中文），避免渲染出 key
  const effectiveLocale = loadedMessages[locale] ? locale : "zh-CN"
  const fixedT = createI18nextInstance(effectiveLocale).getFixedT(effectiveLocale)

  return (key, params) => {
    const value = fixedT(key, params)
    if (typeof value !== "string" || value === "") {
      return key
    }

    return value
  }
}

export const i18n = i18next
void i18n.use(initReactI18next).init({
  ...i18nextBaseOptions,
  lng: "zh-CN",
  resources: buildResources(),
})