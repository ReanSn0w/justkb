import { computed, ref, watch } from 'vue'
import { defineStore } from 'pinia'
import { useMediaQuery } from '@vueuse/core'
import { useSessionStore } from './session'

export const usePanelStore = defineStore('panels', () => {
  const mobile = useMediaQuery('(max-width: 768px)')
  const page = ref('')
  const side = ref<'navigation' | 'inspector' | null>(null)
  const activeFilters = ref(false)
  const session = useSessionStore()
  const memory = new Map<string, boolean>()
  const key = () => `jkb:inspector:${session.user?.id || 'guest'}:${page.value}`
  const available = computed(() => ['board', 'archive'].includes(page.value))
  const blocked = computed(() => mobile.value && side.value !== null)
  function restore() {
    side.value = null
    if (mobile.value || !available.value) return
    let open = memory.get(key()) || false
    try {
      open = localStorage.getItem(key()) === 'true' || open
    } catch {
      /* Private storage. */
    }
    if (open) side.value = 'inspector'
  }
  function toggle(target: 'navigation' | 'inspector') {
    side.value = side.value === target ? null : target
    if (target === 'inspector' && !mobile.value) {
      const open = side.value === 'inspector'
      memory.set(key(), open)
      try {
        localStorage.setItem(key(), String(open))
      } catch {
        /* Memory fallback. */
      }
    }
  }
  function close() {
    if (side.value) toggle(side.value)
  }
  watch([page, mobile, () => session.user?.id], restore)
  return { mobile, page, side, available, blocked, activeFilters, toggle, close }
})
