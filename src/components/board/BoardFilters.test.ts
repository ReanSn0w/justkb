import { authApi } from '../../api'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { describe, expect, it, vi } from 'vitest'
import { useBoardStore } from '../../stores/board'
import BoardFilters from './BoardFilters.vue'

describe('board filters', () => {
  it('shows a stable refresh indicator without replacing the filters', () => {
    const pinia = createPinia()
    setActivePinia(pinia)
    useBoardStore().refreshing = true
    const wrapper = mount(BoardFilters, { global: { plugins: [pinia] } })

    expect(wrapper.get('[aria-live="polite"]').text()).toBe('Обновляем…')
    expect(wrapper.find('input[type="search"]').exists()).toBe(true)
    expect(wrapper.get('select[aria-label="Команда"]').text()).toContain('Все команды')
  })

  it('reserves space for the refresh indicator while idle', () => {
    const pinia = createPinia()
    setActivePinia(pinia)
    const wrapper = mount(BoardFilters, { global: { plugins: [pinia] } })

    expect(wrapper.get('[aria-live="polite"]').classes()).toContain('is-invisible')
  })
})

it('keeps saved preferences across a temporary reset and allows deleting them', async () => {
  const pinia = createPinia()
  const board = useBoardStore(pinia)
  board.filters = { assignee_id: 'me' }
  const save = vi
    .spyOn(authApi, 'saveFilters')
    .mockResolvedValueOnce({ assignee_id: 'me' })
    .mockResolvedValueOnce({})
  const w = mount(BoardFilters, { global: { plugins: [pinia] } })
  async function click(label: string) {
    await w
      .findAll('button')
      .find((b) => b.text() === label)!
      .trigger('click')
    await flushPromises()
  }
  await click('Сделать по умолчанию')
  expect(save).toHaveBeenCalledWith({ assignee_id: 'me' })
  await click('Сбросить')
  expect(board.filters.assignee_id).toBeUndefined()
  await click('Применить сохранённые')
  expect(board.filters.assignee_id).toBe('me')
  await click('Удалить сохранённые')
  expect(save).toHaveBeenLastCalledWith({})
  expect(w.text()).not.toContain('Применить сохранённые')
  save.mockRestore()
  w.unmount()
})
