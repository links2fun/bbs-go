"use client"

import * as React from "react"
import { I18nextProvider, useTranslation } from "react-i18next"

import {
  createI18nextInstance,
  ensureLocaleMessages,
  type Locale,
  type TFunction,
} from "."

const I18nContext = React.createContext<{
  locale: Locale
  t: TFunction
}>({
  locale: "zh-CN",
  t: (key) => key,
})

export function I18nProvider({
  children,
  locale = "zh-CN",
}: {
  children: React.ReactNode
  locale?: Locale
}) {
  const [i18n] = React.useState(() => createI18nextInstance(locale))

  return (
    <I18nextProvider i18n={i18n}>
      <I18nContextBridge locale={locale}>{children}</I18nContextBridge>
    </I18nextProvider>
  )
}

function I18nContextBridge({
  children,
  locale,
}: {
  children: React.ReactNode
  locale: Locale
}) {
  const { i18n, t: translate } = useTranslation()

  React.useEffect(() => {
    let active = true

    // 语言包按需加载：非当前语言不进入首屏包，切换语言时才拉取并注册
    async function applyLocale() {
      const messages = await ensureLocaleMessages(locale)
      if (!active) return

      // 资源要注册到 provider 自己的实例上，全局实例只是兜底
      if (!i18n.hasResourceBundle(locale, "translation")) {
        i18n.addResourceBundle(locale, "translation", messages, true, true)
      }
      if (i18n.resolvedLanguage !== locale) {
        void i18n.changeLanguage(locale)
      }
    }

    void applyLocale()

    return () => {
      active = false
    }
  }, [i18n, locale])

  const t = React.useCallback<TFunction>(
    (key, params) => {
      const value = translate(key, params)
      return typeof value === "string" && value ? value : key
    },
    [translate]
  )

  return (
    <I18nContext.Provider value={{ locale, t }}>
      {children}
    </I18nContext.Provider>
  )
}

export function useI18n() {
  return React.useContext(I18nContext)
}