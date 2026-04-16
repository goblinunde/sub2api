import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

import XraySubscriptionsView from '../XraySubscriptionsView.vue'

const xrayAPIMocks = vi.hoisted(() => ({
  listSubscriptions: vi.fn(),
  listNodesBySubscription: vi.fn(),
  listInstances: vi.fn(),
  createSubscription: vi.fn(),
  updateSubscription: vi.fn(),
  deleteSubscription: vi.fn(),
  syncSubscription: vi.fn(),
  createInstance: vi.fn(),
  updateInstance: vi.fn(),
  deleteInstance: vi.fn(),
  startInstance: vi.fn(),
  stopInstance: vi.fn(),
  setDefaultInstance: vi.fn(),
}))

const appStoreMocks = vi.hoisted(() => ({
  showSuccess: vi.fn(),
  showError: vi.fn(),
  showWarning: vi.fn(),
  showInfo: vi.fn(),
}))

vi.mock('@/api/admin', () => ({
  adminAPI: {
    xray: xrayAPIMocks,
  },
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => appStoreMocks,
}))

vi.mock('@/utils/apiError', () => ({
  extractApiErrorMessage: (error: unknown, fallback: string) =>
    (error as { message?: string })?.message || fallback,
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({
    push: vi.fn(),
  }),
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string, params?: Record<string, unknown>) => {
        if (params?.count != null) {
          return `${key}:${params.count}`
        }
        if (params?.name != null) {
          return `${key}:${params.name}`
        }
        return key
      },
    }),
  }
})

const BaseDialogStub = {
  props: ['show', 'title'],
  template: `
    <div v-if="show" class="base-dialog-stub">
      <div class="dialog-title">{{ title }}</div>
      <slot />
      <slot name="footer" />
    </div>
  `,
}

const ConfirmDialogStub = {
  props: ['show', 'title', 'message'],
  emits: ['confirm', 'cancel'],
  template: `
    <div v-if="show" class="confirm-dialog-stub">
      <div class="dialog-title">{{ title }}</div>
      <div class="dialog-message">{{ message }}</div>
      <button data-test="confirm-dialog-confirm" @click="$emit('confirm')">confirm</button>
      <button data-test="confirm-dialog-cancel" @click="$emit('cancel')">cancel</button>
    </div>
  `,
}

const AppLayoutStub = { template: '<div><slot /></div>' }
const IconStub = { template: '<span />' }

const subscriptionsFixture = [
  {
    id: 1,
    name: 'Alpha Feed',
    url: 'https://example.com/sub-alpha',
    enabled: true,
    user_agent: 'ClashMeta',
    refresh_interval_minutes: 60,
    last_sync_at: 1710000000000,
    last_sync_status: 'success',
    last_error: '',
    created_at: 1710000000000,
    updated_at: 1710000000000,
  },
  {
    id: 2,
    name: 'Beta Feed',
    url: 'https://example.com/sub-beta',
    enabled: false,
    user_agent: '',
    refresh_interval_minutes: 120,
    last_sync_at: null,
    last_sync_status: 'never',
    last_error: '',
    created_at: 1710000000000,
    updated_at: 1710000000000,
  },
]

const nodesFixture = {
  1: [
    {
      id: 101,
      subscription_id: 1,
      name: 'Alpha Tokyo',
      protocol: 'vmess',
      server: 'alpha.example.com',
      server_port: 443,
      raw_link: 'vmess://example',
      node_hash: 'hash-101',
      enabled: true,
      tls_enabled: true,
      network: 'ws',
      security_mode: 'tls',
      metadata: { host: 'alpha.example.com' },
      created_at: 1710000000000,
      updated_at: 1710000000000,
    },
  ],
  2: [
    {
      id: 201,
      subscription_id: 2,
      name: 'Beta Singapore',
      protocol: 'vless',
      server: 'beta.example.com',
      server_port: 8443,
      raw_link: 'vless://example',
      node_hash: 'hash-201',
      enabled: true,
      tls_enabled: true,
      network: 'tcp',
      security_mode: 'reality',
      metadata: { sni: 'beta.example.com' },
      created_at: 1710000000000,
      updated_at: 1710000000000,
    },
  ],
}

const instancesFixture = [
  {
    id: 501,
    name: 'Alpha Socks',
    node_id: 101,
    enabled: true,
    is_default: false,
    listen_host: '127.0.0.1',
    listen_port: 2080,
    inbound_type: 'socks5',
    status: 'stopped',
    pid: null,
    config_path: '/tmp/alpha.json',
    log_path: '/tmp/alpha.log',
    last_started_at: null,
    last_stopped_at: null,
    last_error: '',
    auto_start: true,
    created_at: 1710000000000,
    updated_at: 1710000000000,
  },
]

const mountView = () =>
  mount(XraySubscriptionsView, {
    global: {
      stubs: {
        AppLayout: AppLayoutStub,
        BaseDialog: BaseDialogStub,
        ConfirmDialog: ConfirmDialogStub,
        Icon: IconStub,
      },
    },
  })

describe('XraySubscriptionsView', () => {
  beforeEach(() => {
    vi.clearAllMocks()

    xrayAPIMocks.listSubscriptions.mockResolvedValue(subscriptionsFixture)
    xrayAPIMocks.listNodesBySubscription.mockImplementation(async (subscriptionId: number) => {
      return nodesFixture[subscriptionId as keyof typeof nodesFixture] || []
    })
    xrayAPIMocks.listInstances.mockResolvedValue(instancesFixture)
    xrayAPIMocks.createSubscription.mockResolvedValue({
      ...subscriptionsFixture[0],
      id: 3,
      name: 'Gamma Feed',
    })
    xrayAPIMocks.syncSubscription.mockResolvedValue({
      subscription: {
        ...subscriptionsFixture[0],
        last_sync_status: 'success',
        updated_at: 1710000100000,
      },
      nodes: [
        ...nodesFixture[1],
        {
          id: 102,
          subscription_id: 1,
          name: 'Alpha Osaka',
          protocol: 'trojan',
          server: 'alpha-osaka.example.com',
          server_port: 443,
          raw_link: 'trojan://example',
          node_hash: 'hash-102',
          enabled: true,
          tls_enabled: true,
          network: 'tcp',
          security_mode: 'tls',
          metadata: {},
          created_at: 1710000000000,
          updated_at: 1710000100000,
        },
      ],
    })
    xrayAPIMocks.createInstance.mockResolvedValue({
      ...instancesFixture[0],
      id: 601,
      name: 'Beta Socks',
      node_id: 201,
    })
    xrayAPIMocks.startInstance.mockResolvedValue({
      ...instancesFixture[0],
      status: 'running',
      pid: 4321,
    })
    xrayAPIMocks.stopInstance.mockResolvedValue({
      ...instancesFixture[0],
      status: 'stopped',
      pid: null,
    })
    xrayAPIMocks.setDefaultInstance.mockResolvedValue({
      ...instancesFixture[0],
      is_default: true,
    })
  })

  it('loads subscriptions, nodes, and instances on mount', async () => {
    const wrapper = mountView()
    await flushPromises()

    expect(xrayAPIMocks.listSubscriptions).toHaveBeenCalledTimes(1)
    expect(xrayAPIMocks.listInstances).toHaveBeenCalledTimes(1)
    expect(xrayAPIMocks.listNodesBySubscription).toHaveBeenCalledTimes(2)
    expect(xrayAPIMocks.listNodesBySubscription).toHaveBeenCalledWith(1)
    expect(xrayAPIMocks.listNodesBySubscription).toHaveBeenCalledWith(2)

    expect(wrapper.find('[data-test="subscription-row-1"]').exists()).toBe(true)
    expect(wrapper.find('[data-test="subscription-row-2"]').exists()).toBe(true)
    expect(wrapper.find('[data-test="node-row-101"]').exists()).toBe(true)
    expect(wrapper.find('[data-test="instance-row-501"]').exists()).toBe(true)
  })

  it('creates subscriptions and instances from the inline dialogs', async () => {
    const wrapper = mountView()
    await flushPromises()

    await wrapper.get('[data-test="open-create-subscription"]').trigger('click')
    await wrapper.get('[data-test="subscription-form-name"]').setValue('Gamma Feed')
    await wrapper.get('[data-test="subscription-form-url"]').setValue('https://example.com/sub-gamma')
    await wrapper.get('[data-test="subscription-form-user-agent"]').setValue('ClashMeta')
    await wrapper.get('[data-test="subscription-form-refresh-interval"]').setValue('90')
    await wrapper.get('[data-test="subscription-form-enabled"]').setValue(false)
    await wrapper.get('[data-test="submit-subscription-form"]').trigger('submit')
    await flushPromises()

    expect(xrayAPIMocks.createSubscription).toHaveBeenCalledWith({
      name: 'Gamma Feed',
      url: 'https://example.com/sub-gamma',
      enabled: false,
      user_agent: 'ClashMeta',
      refresh_interval_minutes: 90,
    })

    await wrapper.get('[data-test="open-create-instance"]').trigger('click')
    await wrapper.get('[data-test="instance-form-name"]').setValue('Beta Socks')
    await wrapper.get('[data-test="instance-form-node"]').setValue('201')
    await wrapper.get('[data-test="instance-form-listen-host"]').setValue('127.0.0.1')
    await wrapper.get('[data-test="instance-form-listen-port"]').setValue('2081')
    await wrapper.get('[data-test="instance-form-auto-start"]').setValue(true)
    await wrapper.get('[data-test="submit-instance-form"]').trigger('submit')
    await flushPromises()

    expect(xrayAPIMocks.createInstance).toHaveBeenCalledWith({
      name: 'Beta Socks',
      node_id: 201,
      enabled: true,
      is_default: false,
      listen_host: '127.0.0.1',
      listen_port: 2081,
      inbound_type: 'socks5',
      auto_start: true,
    })
  })

  it('syncs subscriptions and performs instance actions', async () => {
    const wrapper = mountView()
    await flushPromises()

    await wrapper.get('[data-test="sync-subscription-1"]').trigger('click')
    await flushPromises()

    expect(xrayAPIMocks.syncSubscription).toHaveBeenCalledWith(1)
    expect(wrapper.find('[data-test="node-row-102"]').exists()).toBe(true)

    await wrapper.get('[data-test="start-instance-501"]').trigger('click')
    await flushPromises()
    expect(xrayAPIMocks.startInstance).toHaveBeenCalledWith(501)

    await wrapper.get('[data-test="set-default-instance-501"]').trigger('click')
    await flushPromises()
    expect(xrayAPIMocks.setDefaultInstance).toHaveBeenCalledWith(501)

    await wrapper.get('[data-test="stop-instance-501"]').trigger('click')
    await flushPromises()
    expect(xrayAPIMocks.stopInstance).toHaveBeenCalledWith(501)
  })

  it('shows a backend-unavailable hint instead of a raw 404 toast when xray routes are missing', async () => {
    xrayAPIMocks.listSubscriptions.mockRejectedValueOnce({
      status: 404,
      message: 'Request failed with status code 404',
    })

    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.find('[data-test="xray-api-unavailable"]').exists()).toBe(true)
    expect(appStoreMocks.showError).not.toHaveBeenCalled()
  })
})
