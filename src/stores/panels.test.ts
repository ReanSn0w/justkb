import { beforeEach, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { ref, nextTick } from 'vue'
import { usePanelStore } from './panels'
const media = vi.hoisted(() => ({ value: undefined as unknown }))
vi.mock('@vueuse/core', () => ({ useMediaQuery: () => media.value }))
beforeEach(() => {
  media.value = ref(false)
  setActivePinia(createPinia())
  vi.stubGlobal('localStorage', { getItem: vi.fn(() => null), setItem: vi.fn() })
})
it('keeps mobile panels exclusive and restores desktop preference', async () => {
  const p = usePanelStore()
  p.page = 'board'
  await nextTick()
  p.toggle('inspector')
  expect(p.side).toBe('inspector')
  ;(media.value as ReturnType<typeof ref>).value = true
  await nextTick()
  expect(p.side).toBe(null)
  p.toggle('navigation')
  expect(p.blocked).toBe(true)
  p.toggle('inspector')
  expect(p.side).toBe('inspector')
  p.close()
  expect(p.blocked).toBe(false)
  ;(media.value as ReturnType<typeof ref>).value = false
  await nextTick()
  expect(p.side).toBe('inspector')
  vi.unstubAllGlobals()
})
it('stores preferences separately per page and handles unavailable storage', async () => {
  vi.stubGlobal('localStorage', {
    getItem() {
      throw Error('denied')
    },
    setItem() {
      throw Error('denied')
    },
  })
  const p = usePanelStore()
  p.page = 'board'
  await nextTick()
  p.toggle('inspector')
  p.page = 'archive'
  await nextTick()
  expect(p.side).toBe(null)
  p.page = 'board'
  await nextTick()
  expect(p.side).toBe('inspector')
  vi.unstubAllGlobals()
})
