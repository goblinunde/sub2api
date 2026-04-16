import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

import { describe, expect, it } from 'vitest'

const currentDir = dirname(fileURLToPath(import.meta.url))
const sidebarPath = resolve(currentDir, '../AppSidebar.vue')
const routerPath = resolve(currentDir, '../../../router/index.ts')
const zhLocalePath = resolve(currentDir, '../../../i18n/locales/zh.ts')
const enLocalePath = resolve(currentDir, '../../../i18n/locales/en.ts')

const sidebarSource = readFileSync(sidebarPath, 'utf8')
const routerSource = readFileSync(routerPath, 'utf8')
const zhLocaleSource = readFileSync(zhLocalePath, 'utf8')
const enLocaleSource = readFileSync(enLocalePath, 'utf8')

describe('Admin Xray navigation', () => {
  it('keeps billing subscriptions and adds a separate xray subscriptions entry', () => {
    expect(sidebarSource).toContain("{ path: '/admin/subscriptions', label: t('nav.subscriptions')")
    expect(sidebarSource).toContain("{ path: '/admin/xray-subscriptions', label: t('nav.xraySubscriptions')")
  })

  it('registers a dedicated admin xray subscriptions route', () => {
    expect(routerSource).toContain("path: '/admin/xray-subscriptions'")
    expect(routerSource).toContain("name: 'AdminXraySubscriptions'")
    expect(routerSource).toContain("component: () => import('@/views/admin/XraySubscriptionsView.vue')")
    expect(routerSource).toContain("titleKey: 'admin.xraySubscriptions.title'")
  })

  it('defines locale labels for the new xray subscriptions page', () => {
    expect(zhLocaleSource).toContain("xraySubscriptions: '机场订阅'")
    expect(enLocaleSource).toContain("xraySubscriptions: 'Xray Subscriptions'")
    expect(zhLocaleSource).toContain("title: '机场订阅'")
    expect(enLocaleSource).toContain("title: 'Xray Subscriptions'")
  })
})
