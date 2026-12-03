import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ApiError, cardsApi, directoryApi, epicsApi, type Card } from '../api'
import BoardView from './BoardView.vue'

const sortableState = vi.hoisted(() => ({
  options: [] as Array<{
    onEnd: (event: Record<string, unknown>) => void
    filter: (event: Event) => boolean
    preventOnFilter: boolean
  }>,
  destroy: vi.fn(),
}))

vi.mock('sortablejs', () => ({
  default: class {
    constructor(_element: HTMLElement, options: (typeof sortableState.options)[number]) {
      sortableState.options.push(options)
    }
    destroy() {
      sortableState.destroy()
    }
  },
}))
vi.mock('vue-router', () => ({
  useRoute: () => ({ query: {} }),
  useRouter: () => ({
    replace: vi.fn().mockResolvedValue(true),
    resolve: () => ({ fullPath: '/' }),
  }),
}))
vi.mock('../api', async () => {
  const actual = await vi.importActual<typeof import('../api')>('../api')
  return {
    ...actual,
    cardsApi: { ...actual.cardsApi, list: vi.fn(), move: vi.fn(), create: vi.fn() },
    epicsApi: { ...actual.epicsApi, list: vi.fn() },
    directoryApi: {
      columns: vi.fn(),
      groups: vi.fn(),
      users: vi.fn(),
      tags: vi.fn(),
    },
  }
})

const card = (id: string, column_id: string, position: string): Card => ({
  id,
  number: Number(id),
  title: `Card ${id}`,
  description: '',
  column_id,
  position,
  version: 1,
  is_archived: false,
  tags: [],
  created_at: '',
  updated_at: '',
})
const initialCards = [card('1', 'a', '1000'), card('2', 'a', '2000'), card('3', 'b', '1000')]
const empty = { items: [], next_cursor: null }

describe('board', () => {
  beforeEach(() => {
    sortableState.options.length = 0
    vi.clearAllMocks()
    vi.mocked(directoryApi.columns).mockResolvedValue({
      items: [
        {
          id: 'a',
          name: 'Todo',
          position: 1,
          allow_card_creation: true,
          created_at: '',
          updated_at: '',
        },
        {
          id: 'b',
          name: 'Done',
          position: 2,
          allow_card_creation: true,
          created_at: '',
          updated_at: '',
        },
      ],
      next_cursor: null,
    })
    vi.mocked(directoryApi.groups).mockResolvedValue(empty)
    vi.mocked(directoryApi.users).mockResolvedValue(empty)
    vi.mocked(directoryApi.tags).mockResolvedValue(empty)
    vi.mocked(epicsApi.list).mockResolvedValue(empty)
    vi.mocked(cardsApi.list).mockResolvedValue({
      items: initialCards.map((item) => ({ ...item })),
      next_cursor: null,
    })
    vi.mocked(cardsApi.move).mockImplementation(async (id, input) => ({
      ...initialCards.find((item) => item.id === id)!,
      column_id: input.target_column_id,
      position: id === '2' ? '0' : '2000',
      version: 2,
    }))
  })

  it('keeps drop zones when all creation is disabled', async () => {
    vi.mocked(directoryApi.columns).mockResolvedValue({
      items: [
        {
          id: 'a',
          name: 'Todo',
          position: 1,
          allow_card_creation: false,
          created_at: '',
          updated_at: '',
        },
      ],
      next_cursor: null,
    })
    const wrapper = await mountedBoard()
    expect(wrapper.find('input[placeholder="Новая карточка…"]').exists()).toBe(false)
    expect(wrapper.find('[data-card-list]').exists()).toBe(true)
    expect(wrapper.text()).toContain('Администратор может разрешить')
  })

  it('preserves the draft when the server disables creation', async () => {
    const wrapper = await mountedBoard()
    await wrapper.get('input[placeholder="Новая карточка…"]').setValue('Keep this draft')
    vi.mocked(cardsApi.create).mockRejectedValueOnce(
      new ApiError(409, 'card_creation_not_allowed', 'Forbidden', {}),
    )
    vi.mocked(directoryApi.columns).mockResolvedValue({
      items: [
        {
          id: 'a',
          name: 'Todo',
          position: 1,
          allow_card_creation: false,
          created_at: '',
          updated_at: '',
        },
      ],
      next_cursor: null,
    })
    await wrapper.get('form.field').trigger('submit')
    await flushPromises()
    expect(wrapper.get<HTMLTextAreaElement>('textarea').element.value).toBe('Keep this draft')
  })

  afterEach(() => document.body.replaceChildren())

  async function mountedBoard() {
    const wrapper = mount(BoardView, {
      attachTo: document.body,
      global: {
        plugins: [createPinia()],
        stubs: { RouterLink: { template: '<a><slot /></a>' } },
      },
    })
    await flushPromises()
    return wrapper
  }

  it('enables and highlights the create button only when its column has a title', async () => {
    vi.mocked(cardsApi.create).mockResolvedValueOnce({ ...card('4', 'a', '0'), title: 'New card' })
    const wrapper = await mountedBoard()
    const forms = wrapper.findAll('[data-board-scroll] form')
    const input = forms[0]!.get<HTMLInputElement>('[aria-label="Новая карточка в Todo"]')
    const button = forms[0]!.get<HTMLButtonElement>('[aria-label="Создать карточку"]')
    const otherButton = forms[1]!.get<HTMLButtonElement>('[aria-label="Создать карточку"]')

    expect(button.element.disabled).toBe(true)
    expect(button.classes()).not.toContain('is-primary')

    await input.setValue('   ')
    expect(button.element.disabled).toBe(true)
    expect(button.classes()).not.toContain('is-primary')

    await input.setValue('  New card  ')
    expect(button.element.disabled).toBe(false)
    expect(button.classes()).toContain('is-primary')
    expect(button.element.type).toBe('submit')
    expect(otherButton.element.disabled).toBe(true)

    await input.setValue('')
    expect(button.element.disabled).toBe(true)
    expect(button.classes()).not.toContain('is-primary')

    await input.setValue('  New card  ')
    await button.trigger('click')
    await flushPromises()

    expect(cardsApi.create).toHaveBeenCalledWith({ title: 'New card', column_id: 'a' })
    expect(input.element.value).toBe('')
    expect(button.element.disabled).toBe(true)
    expect(button.classes()).not.toContain('is-primary')
    wrapper.unmount()
  })

  it('rejects finger dragging without cancelling scrolling and preserves mouse controls', async () => {
    const wrapper = await mountedBoard()
    const options = sortableState.options[0]!
    const tile = wrapper.get('[data-card-id="1"]').element
    const touch = new Event('touchstart', { bubbles: true, cancelable: true })
    tile.dispatchEvent(touch)
    expect(options.filter(touch)).toBe(true)
    expect(options.preventOnFilter).toBe(false)
    expect(touch.defaultPrevented).toBe(false)

    const pointer = new Event('pointerdown', { bubbles: true, cancelable: true })
    Object.defineProperty(pointer, 'pointerType', { value: 'touch' })
    tile.dispatchEvent(pointer)
    expect(options.filter(pointer)).toBe(true)

    const mouse = new MouseEvent('mousedown', { bubbles: true })
    tile.dispatchEvent(mouse)
    expect(options.filter(mouse)).toBe(false)
    const mousePointer = new Event('pointerdown', { bubbles: true })
    Object.defineProperty(mousePointer, 'pointerType', { value: 'mouse' })
    tile.dispatchEvent(mousePointer)
    expect(options.filter(mousePointer)).toBe(false)

    const link = wrapper.get('[data-card-id="1"] a').element
    link.dispatchEvent(mouse)
    expect(options.filter(mouse)).toBe(true)
    expect(cardsApi.move).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('moves a card before its next sibling in the same column', async () => {
    const wrapper = await mountedBoard()
    const list = wrapper.get<HTMLElement>('[data-column-id="a"]').element
    const moved = list.querySelector<HTMLElement>('[data-card-id="2"]')!
    const first = list.querySelector<HTMLElement>('[data-card-id="1"]')!
    list.insertBefore(moved, first)

    sortableState.options[0]!.onEnd({ item: moved, from: list, to: list, oldIndex: 1, newIndex: 0 })
    await flushPromises()

    expect(cardsApi.move).toHaveBeenCalledWith('2', {
      expected_version: 1,
      target_column_id: 'a',
      before_card_id: '1',
    })
    wrapper.unmount()
  })

  it('moves a card after the last card in another column', async () => {
    const wrapper = await mountedBoard()
    const from = wrapper.get<HTMLElement>('[data-column-id="a"]').element
    const to = wrapper.get<HTMLElement>('[data-column-id="b"]').element
    const moved = from.querySelector<HTMLElement>('[data-card-id="1"]')!
    to.append(moved)

    sortableState.options[0]!.onEnd({ item: moved, from, to, oldIndex: 0, newIndex: 1 })
    await flushPromises()

    expect(cardsApi.move).toHaveBeenCalledWith('1', {
      expected_version: 1,
      target_column_id: 'b',
      after_card_id: '3',
    })
    wrapper.unmount()
  })

  it('reloads server order when moving fails', async () => {
    vi.mocked(cardsApi.move).mockRejectedValueOnce(new Error('conflict'))
    const wrapper = await mountedBoard()
    const from = wrapper.get<HTMLElement>('[data-column-id="a"]').element
    const to = wrapper.get<HTMLElement>('[data-column-id="b"]').element
    const moved = from.querySelector<HTMLElement>('[data-card-id="1"]')!
    to.append(moved)

    sortableState.options[0]!.onEnd({ item: moved, from, to, oldIndex: 0, newIndex: 1 })
    await flushPromises()

    expect(cardsApi.list).toHaveBeenCalledTimes(2)
    expect(wrapper.find('[data-column-id="a"] [data-card-id="1"]').exists()).toBe(true)
    wrapper.unmount()
  })
})
