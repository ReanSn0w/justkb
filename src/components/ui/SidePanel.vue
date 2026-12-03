<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref, watch } from 'vue'
const props = defineProps<{ open: boolean; title: string }>()
const emit = defineEmits<{ close: [] }>()
const panel = ref<HTMLElement>()
let previous: HTMLElement | null = null
watch(
  () => props.open,
  async (open) => {
    if (open) {
      previous = document.activeElement as HTMLElement
      await nextTick()
      panel.value?.focus({ preventScroll: true })
    } else if (previous?.isConnected) previous.focus({ preventScroll: true })
  },
)
onBeforeUnmount(() => {
  if (previous?.isConnected) previous.focus({ preventScroll: true })
})
</script>
<template>
  <aside
    v-show="open"
    ref="panel"
    class="side-panel"
    :aria-label="title"
    tabindex="-1"
    @keydown.esc.stop="emit('close')"
  >
    <header class="level is-mobile">
      <h2 class="title is-5 mb-0">{{ title }}</h2>
      <button
        class="delete"
        type="button"
        :aria-label="`Закрыть: ${title}`"
        @click="emit('close')"
      ></button>
    </header>
    <slot />
  </aside>
</template>
