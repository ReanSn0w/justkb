import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { describe, expect, it, vi } from 'vitest'
import { tokensApi, type ApiToken } from '../../api'
import TokenSettings from './TokenSettings.vue'

vi.mock('../../api', async () => {
  const actual = await vi.importActual<typeof import('../../api')>('../../api')
  return { ...actual, tokensApi: { list: vi.fn(), create: vi.fn(), revoke: vi.fn() } }
})

describe('token settings', () => {
  it('shows a newly issued secret only until dialog closes', async () => {
    vi.mocked(tokensApi.list).mockResolvedValue({ items: [], next_cursor: null })
    vi.mocked(tokensApi.create).mockResolvedValue({
      id: 't',
      name: 'Agent',
      token_prefix: 'jkb',
      token: 'jkb_pat_secret',
      scopes: ['cards:read'],
      created_at: '',
      updated_at: '',
    })
    const wrapper = mount(TokenSettings, {
      global: {
        plugins: [createPinia()],
        stubs: {
          BaseDialog: {
            props: ['open'],
            template: '<div v-if="open"><slot/><slot name="actions"/></div>',
          },
        },
      },
    })
    await flushPromises()
    expect(wrapper.get('.token-list').text()).toContain('Выданные токены')
    expect(wrapper.get('.token-settings-sidebar').text()).toContain('Новый токен')
    expect(wrapper.get('.token-settings-sidebar').text()).toContain('Remote MCP')
    expect(wrapper.find('.token-list form').exists()).toBe(false)
    for (const heading of wrapper.findAll('h3')) {
      expect(heading.element.closest('.box')).toBeNull()
      expect(wrapper.find(`[aria-labelledby="${heading.attributes('id')}"]`).exists()).toBe(true)
    }
    await wrapper.find('input[placeholder="Codex"]').setValue('Agent')
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(wrapper.text()).toContain('jkb_pat_secret')
    await wrapper
      .findAll('button')
      .find((button) => button.text() === 'Готово')!
      .trigger('click')
    expect(wrapper.text()).not.toContain('jkb_pat_secret')
  })
})

it('shows only active tokens by default and reveals inactive tokens without deleting them', async () => {
  const base = {
    token_prefix: 'test',
    scopes: ['cards:read'] as ApiToken['scopes'],
    created_at: '',
    updated_at: '',
  }
  const active = { ...base, id: 'active', name: 'Active token' }
  const revoked = {
    ...base,
    id: 'revoked',
    name: 'Revoked token',
    revoked_at: '2020-01-01T00:00:00Z',
  }
  const expired = {
    ...base,
    id: 'expired',
    name: 'Expired token',
    expires_at: '2020-01-01T00:00:00Z',
  }
  vi.mocked(tokensApi.list).mockResolvedValue({
    items: [active, revoked, expired],
    next_cursor: null,
  })
  const wrapper = mount(TokenSettings, { global: { plugins: [createPinia()] } })
  await flushPromises()
  expect(wrapper.findAll('.token-list article')).toHaveLength(1)
  expect(wrapper.get('.token-list article').text()).toContain('Active token')
  await wrapper.get('[role=switch]').setValue(true)
  expect(wrapper.findAll('.token-list article')).toHaveLength(3)
  expect(wrapper.get('.token-list').text()).toContain('отозван')
  expect(wrapper.get('.token-list').text()).toContain('истёк')
  await wrapper.get('[role=switch]').setValue(false)
  expect(wrapper.findAll('.token-list article')).toHaveLength(1)
  wrapper.unmount()
  vi.mocked(tokensApi.list).mockResolvedValue({ items: [revoked], next_cursor: null })
  const empty = mount(TokenSettings, { global: { plugins: [createPinia()] } })
  await flushPromises()
  expect(empty.get('.token-list').text()).toContain('Активных токенов пока нет.')
  await empty.get('[role=switch]').setValue(true)
  expect(empty.findAll('.token-list article')).toHaveLength(1)
  empty.unmount()
})
