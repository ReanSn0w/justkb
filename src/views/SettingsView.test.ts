import { createRouter, createMemoryHistory } from 'vue-router'
import { useBoardStore } from '../stores/board'
import axe from 'axe-core'
import { createPinia } from 'pinia'
import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { directoryApi, type BoardColumn, type Group, type Tag } from '../api'
import SettingsView from './SettingsView.vue'

const column: BoardColumn = {
  id: 'backlog',
  name: 'Backlog',
  position: 100,
  allow_card_creation: true,
  created_at: '',
  updated_at: '',
}
const group: Group = {
  id: 'backend',
  name: 'Backend',
  color: '#3366FF',
  description: 'API team',
  created_at: '',
  updated_at: '',
}
const tag: Tag = {
  id: 'bug',
  name: 'Bug',
  color: '#CC0000',
  created_at: '',
  updated_at: '',
}

describe('settings directories', () => {
  let router: ReturnType<typeof createRouter>
  beforeEach(async () => {
    router = createRouter({
      history: createMemoryHistory(),
      routes: [{ path: '/settings', component: SettingsView }],
    })
    await router.push('/settings')
    vi.spyOn(directoryApi, 'users').mockResolvedValue({ items: [], next_cursor: null })
    vi.spyOn(directoryApi, 'groups').mockResolvedValue({ items: [group], next_cursor: null })
    vi.spyOn(directoryApi, 'columns').mockResolvedValue({ items: [column], next_cursor: null })
    vi.spyOn(directoryApi, 'tags').mockResolvedValue({ items: [tag], next_cursor: null })
    vi.spyOn(directoryApi, 'updateColumn').mockResolvedValue({ ...column, name: 'Очередь' })
    vi.spyOn(directoryApi, 'createGroup').mockResolvedValue(group)
    vi.spyOn(directoryApi, 'createTag').mockResolvedValue(tag)
    vi.spyOn(directoryApi, 'updateGroup').mockResolvedValue(group)
    vi.spyOn(directoryApi, 'updateTag').mockResolvedValue(tag)
  })

  afterEach(() => vi.restoreAllMocks())

  it('renames a column through the visible form', async () => {
    const wrapper = mount(SettingsView, { global: { plugins: [createPinia(), router] } })
    await flushPromises()

    const columnsTab = wrapper
      .findAll('.settings-navigation button')
      .find((item) => item.text() === 'Колонки')
    expect(columnsTab).toBeDefined()
    await columnsTab!.trigger('click')
    await flushPromises()

    const renameButton = wrapper.findAll('button').find((item) => item.text() === 'Редактировать')
    expect(renameButton).toBeDefined()
    await renameButton!.trigger('click')
    await flushPromises()

    const input = wrapper.get<HTMLInputElement>('.modal input')
    expect(input.element.value).toBe('Backlog')
    expect(wrapper.get('.modal-card-foot > .buttons').findAll('button')).toHaveLength(2)
    await input.setValue('Очередь')
    await wrapper.get('.modal form').trigger('submit')
    await flushPromises()

    expect(directoryApi.updateColumn).toHaveBeenCalledWith('backlog', {
      name: 'Очередь',
      wip_limit: undefined,
      allow_card_creation: true,
    })
    expect(wrapper.find('.modal').exists()).toBe(false)
  })

  it('saves disabled creation and refreshes the shared board', async () => {
    const pinia = createPinia()
    vi.mocked(directoryApi.columns)
      .mockResolvedValueOnce({ items: [column], next_cursor: null })
      .mockResolvedValueOnce({
        items: [{ ...column, allow_card_creation: false }],
        next_cursor: null,
      })
    const wrapper = mount(SettingsView, {
      attachTo: document.body,
      global: { plugins: [pinia, router] },
    })
    await flushPromises()
    await wrapper
      .findAll('.settings-navigation button')
      .find((x) => x.text() === 'Колонки')!
      .trigger('click')
    await flushPromises()
    await wrapper
      .findAll('button')
      .find((x) => x.text() === 'Редактировать')!
      .trigger('click')
    await flushPromises()
    await wrapper.get('.modal input[role="switch"]').setValue(false)
    expect(
      (
        await axe.run(wrapper.get('.modal').element, {
          rules: { 'color-contrast': { enabled: false } },
        })
      ).violations,
    ).toEqual([])
    await wrapper.get('.modal form').trigger('submit')
    await flushPromises()
    expect(directoryApi.updateColumn).toHaveBeenCalledWith(
      'backlog',
      expect.objectContaining({ allow_card_creation: false }),
    )
    expect(useBoardStore(pinia).columns[0]!.allow_card_creation).toBe(false)
    wrapper.unmount()
  })

  it('keeps a failed creation in the dialog and resets it after cancellation', async () => {
    await router.push('/settings?tab=groups')
    vi.mocked(directoryApi.createGroup).mockRejectedValueOnce(new Error('offline'))
    const wrapper = mount(SettingsView, {
      attachTo: document.body,
      global: { plugins: [createPinia(), router] },
    })
    await flushPromises()
    await wrapper.get('.settings-block-header button').trigger('click')
    await wrapper.get('#directory-create input').setValue('Команда')
    expect(
      (
        await axe.run(wrapper.get('.modal').element, {
          rules: { 'color-contrast': { enabled: false } },
        })
      ).violations,
    ).toEqual([])
    await wrapper.get('#directory-create').trigger('submit')
    await flushPromises()
    expect(wrapper.get('.modal [role="alert"]').text()).toContain('Не удалось создать')
    expect(wrapper.get<HTMLInputElement>('#directory-create input').element.value).toBe('Команда')
    await wrapper.get('.modal').trigger('keydown', { key: 'Escape' })
    expect(wrapper.find('.modal').exists()).toBe(false)
    await wrapper.get('.settings-block-header button').trigger('click')
    expect(wrapper.get<HTMLInputElement>('#directory-create input').element.value).toBe('')
    expect(wrapper.find('.modal [role="alert"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it.each([
    ['Команды', 'createGroup'],
    ['Теги', 'createTag'],
  ] as const)('передаёт выбранный цвет при создании: %s', async (tabName, methodName) => {
    const wrapper = mount(SettingsView, { global: { plugins: [createPinia(), router] } })
    await flushPromises()

    await wrapper
      .findAll('.settings-navigation button')
      .find((item) => item.text() === tabName)!
      .trigger('click')
    await flushPromises()
    expect(wrapper.find('#directory-create').exists()).toBe(false)
    await wrapper.get('.settings-block-header button').trigger('click')
    await wrapper.get('#directory-create input:not([type="color"])').setValue('Новая запись')
    await wrapper.get('#directory-create .color-picker-trigger').trigger('click')
    await wrapper.get('[aria-label="Изумруд"]').trigger('click')
    await wrapper.get('#directory-create').trigger('submit')
    await flushPromises()

    expect(directoryApi[methodName]).toHaveBeenCalledWith({
      name: 'Новая запись',
      color: '#267047',
    })
  })

  it.each([
    ['Команды', 'updateGroup', 'backend'],
    ['Теги', 'updateTag', 'bug'],
  ] as const)('изменяет цвет через форму редактирования: %s', async (tabName, methodName, id) => {
    const wrapper = mount(SettingsView, { global: { plugins: [createPinia(), router] } })
    await flushPromises()

    await wrapper
      .findAll('.settings-navigation button')
      .find((item) => item.text() === tabName)!
      .trigger('click')
    await flushPromises()
    await wrapper
      .findAll('button')
      .find((item) => item.text() === 'Редактировать')!
      .trigger('click')
    await flushPromises()
    await wrapper.get('.modal .color-picker-trigger').trigger('click')
    await wrapper.get('[aria-label="Изумруд"]').trigger('click')
    await wrapper.get('.modal form').trigger('submit')
    await flushPromises()

    const updateMethod = vi.mocked(directoryApi[methodName])
    expect(updateMethod).toHaveBeenCalled()
    expect(updateMethod.mock.calls[0]?.[0]).toBe(id)
    expect(updateMethod.mock.calls[0]?.[1]).toMatchObject({ color: '#267047' })
  })
})
