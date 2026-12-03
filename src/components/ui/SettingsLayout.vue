<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useMediaQuery } from '@vueuse/core'
const props = defineProps<{ labels: Record<string, string>; selected: string; title: string }>()
const route = useRoute(),
  router = useRouter()
const mobile = useMediaQuery('(max-width: 768px)')
const hasSelection = computed(
  () => typeof route.query.tab === 'string' && route.query.tab in props.labels,
)
function select(key: string) {
  void router.push({ query: { ...route.query, tab: key } })
}
function back() {
  const query = { ...route.query }
  delete query.tab
  void router.push({ query })
}
</script>
<template>
  <div class="settings-layout">
    <nav v-if="!mobile || !hasSelection" class="settings-navigation" :aria-label="title">
      <h1 class="title is-5">{{ title }}</h1>
      <button
        v-for="(label, key) in labels"
        :key="key"
        class="settings-link"
        :aria-current="selected === key ? 'page' : undefined"
        @click="select(key)"
      >
        {{ label }}<span v-if="mobile" aria-hidden="true">›</span>
      </button>
    </nav>
    <div v-if="!mobile || hasSelection" class="settings-content">
      <button v-if="mobile" class="button mb-4" @click="back">← Все разделы</button>
      <h2 class="title is-5">{{ labels[selected] }}</h2>
      <slot />
    </div>
  </div>
</template>
