<script setup lang="ts">
import { ref } from 'vue'
import { onClickOutside } from '@vueuse/core'
withDefaults(defineProps<{ label?: string }>(), { label: 'Действия' })
const open = ref(false)
const root = ref<HTMLElement>()
const trigger = ref<HTMLButtonElement>()
function close() {
  open.value = false
  trigger.value?.focus({ preventScroll: true })
}
onClickOutside(root, () => {
  open.value = false
})
</script>
<template>
  <div ref="root" class="action-menu" @keydown.esc.stop="close">
    <button
      ref="trigger"
      class="button is-small"
      type="button"
      :aria-label="label"
      :aria-expanded="open"
      @click="open = !open"
    >
      <slot name="trigger">⋯</slot>
    </button>
    <div v-if="open" class="action-menu-popover" :aria-label="label"><slot :close="close" /></div>
  </div>
</template>
