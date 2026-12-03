<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, useId } from 'vue'
import { colorFamily, palette, swatchStyle } from '../../features/palette'
const props = withDefaults(
  defineProps<{ modelValue: string; disabled?: boolean; label?: string }>(),
  { label: 'Цвет' },
)
const emit = defineEmits<{ 'update:modelValue': [value: string] }>()
const id = useId()
const root = ref<HTMLElement>()
const trigger = ref<HTMLButtonElement>()
const panel = ref<HTMLElement>()
const open = ref(false)
const family = computed(() => colorFamily(props.modelValue))
const active = ref(0)
const position = ref({ left: '0px', top: '0px', width: '360px' })
const options = computed(() =>
  family.value
    ? palette.map((f) => ({ name: f.name, value: f.light.accent }))
    : [
        { name: 'Текущий цвет', value: props.modelValue },
        ...palette.map((f) => ({ name: f.name, value: f.light.accent })),
      ],
)
function close(focus = true) {
  panel.value?.hidePopover?.()
  open.value = false
  document.removeEventListener('pointerdown', outside)
  window.removeEventListener('resize', resized)
  if (focus) trigger.value?.focus()
}
function outside(event: PointerEvent) {
  if (!root.value?.contains(event.target as Node)) close(false)
}
function resized() {
  close(false)
}
function focusOption() {
  panel.value?.querySelectorAll<HTMLButtonElement>('[role="option"]')[active.value]?.focus()
}
async function show() {
  if (open.value) {
    close()
    return
  }
  const rect = trigger.value!.getBoundingClientRect()
  const width = Math.min(374, window.innerWidth - 24)
  position.value = {
    left: `${Math.max(12, Math.min(rect.left, window.innerWidth - width - 12))}px`,
    top: `${rect.bottom + 8}px`,
    width: `${width}px`,
  }
  open.value = true
  active.value = Math.max(
    0,
    options.value.findIndex((o) => o.value.toLowerCase() === props.modelValue.toLowerCase()),
  )
  await nextTick()
  panel.value?.showPopover?.()
  const height = panel.value!.getBoundingClientRect().height
  position.value.top = `${Math.max(12, Math.min(rect.bottom + 8, window.innerHeight - height - 12))}px`
  focusOption()
  document.addEventListener('pointerdown', outside)
  window.addEventListener('resize', resized)
}
function select(value: string) {
  emit('update:modelValue', value)
  close()
}
function keydown(event: KeyboardEvent) {
  if (event.key === 'Escape') {
    event.preventDefault()
    event.stopPropagation()
    close()
    return
  }
  if (event.key === 'Tab') {
    close()
    return
  }
  const columns = window.innerWidth < 378 ? 5 : 7
  const shifts: Record<string, number> = {
    ArrowRight: 1,
    ArrowLeft: -1,
    ArrowDown: columns,
    ArrowUp: -columns,
  }
  if (event.key in shifts) {
    event.preventDefault()
    active.value = (active.value + shifts[event.key]! + options.value.length) % options.value.length
    focusOption()
  } else if (event.key === 'Home' || event.key === 'End') {
    event.preventDefault()
    active.value = event.key === 'Home' ? 0 : options.value.length - 1
    focusOption()
  }
}
onBeforeUnmount(() => close(false))
</script>
<template>
  <div ref="root" class="color-picker">
    <button
      ref="trigger"
      type="button"
      class="color-picker-trigger input"
      :disabled="disabled"
      :aria-label="`${label}: ${family?.name || 'Текущий цвет'}`"
      aria-haspopup="listbox"
      :aria-expanded="open"
      :aria-controls="id"
      @click="show"
      @keydown.down.prevent="show"
    >
      <span class="color-picker-preview" :style="swatchStyle(modelValue)" aria-hidden="true" />
      <span>{{ family?.name || 'Текущий цвет' }}</span
      ><span class="color-picker-arrow" aria-hidden="true" />
    </button>
    <div
      v-if="open"
      :id="id"
      ref="panel"
      popover="manual"
      class="color-picker-panel"
      :style="position"
      role="listbox"
      :aria-label="label"
      @keydown="keydown"
    >
      <button
        v-for="(option, index) in options"
        :key="option.value"
        type="button"
        role="option"
        :aria-selected="option.value.toLowerCase() === modelValue.toLowerCase()"
        :aria-label="option.name"
        :title="option.name"
        :tabindex="index === active ? 0 : -1"
        :class="['color-picker-option', { 'color-picker-legacy': !family && index === 0 }]"
        @focus="active = index"
        @click="select(option.value)"
      >
        <span class="color-picker-swatch" :style="swatchStyle(option.value)" aria-hidden="true"
          ><svg
            v-if="option.value.toLowerCase() === modelValue.toLowerCase()"
            viewBox="0 0 24 24"
            width="20"
            height="20"
          >
            <path
              d="m5 12 4 4 10-10"
              fill="none"
              stroke="currentColor"
              stroke-width="2.5"
              stroke-linecap="round"
              stroke-linejoin="round"
            /></svg
        ></span>
        <span v-if="!family && index === 0">Текущий цвет</span>
        <span v-else class="color-picker-tooltip">{{ option.name }}</span>
      </button>
    </div>
  </div>
</template>
<style scoped>
.color-picker-trigger {
  display: flex;
  align-items: center;
  gap: 12px;
  text-align: left;
  cursor: pointer;
}
.color-picker-preview {
  width: 24px;
  height: 24px;
  border-radius: 6px;
  flex-shrink: 0;
}
.color-picker-arrow {
  margin-left: auto;
  width: 8px;
  height: 8px;
  border-right: 2px solid currentColor;
  border-bottom: 2px solid currentColor;
  transform: rotate(45deg) translateY(-3px);
}
.color-picker-panel {
  position: fixed;
  inset: auto;
  margin: 0;
  padding: 16px;
  border: 1px solid var(--j-border);
  border-radius: 16px;
  background: var(--j-surface);
  color: var(--j-ink);
  box-shadow: 0 12px 36px #0003;
  display: grid;
  grid-template-columns: repeat(7, minmax(0, 1fr));
  gap: 2px;
  z-index: 1000;
  max-height: calc(100dvh - 24px);
  overflow: auto;
}
.color-picker-option {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  min-width: 44px;
  min-height: 44px;
  padding: 5px;
  border: 0;
  background: transparent;
  color: inherit;
  cursor: pointer;
  border-radius: 9px;
}
.color-picker-swatch {
  display: grid;
  place-items: center;
  width: 32px;
  height: 32px;
  border-radius: 8px;
}
.color-picker-option[aria-selected='true'] .color-picker-swatch {
  outline: 2px solid var(--j-ink);
  outline-offset: 2px;
}
.color-picker-legacy {
  grid-column: 1 / -1;
  justify-content: flex-start;
  gap: 12px;
  margin-bottom: 10px;
}
.color-picker-tooltip {
  position: absolute;
  pointer-events: none;
  opacity: 0;
  bottom: 100%;
  background: var(--j-ink);
  color: var(--j-surface);
  padding: 3px 7px;
  border-radius: 6px;
  font-size: 12px;
  z-index: 1;
}
.color-picker-option:hover .color-picker-tooltip,
.color-picker-option:focus .color-picker-tooltip {
  opacity: 1;
  bottom: 0;
}
@media (max-width: 377px) {
  .color-picker-panel {
    grid-template-columns: repeat(5, minmax(0, 1fr));
  }
}
</style>
