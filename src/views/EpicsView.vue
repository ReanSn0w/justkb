<script setup lang="ts">
import { labelStyle, progressColor } from '../features/palette'
import { prepared } from '../features/view-transitions'
import { onMounted, ref } from 'vue'
import { epicsApi, type Epic } from '../api'
import StatusState from '../components/ui/StatusState.vue'
import { useSessionStore } from '../stores/session'

const session = useSessionStore()
const items = ref<Epic[]>(prepared.projects ? structuredClone(prepared.projects) : [])
const loading = ref(!prepared.projects)
const error = ref('')

function completionPercent(epic: Epic) {
  if (!epic.card_count) return 0
  return Math.min(100, Math.round((epic.completed_card_count / epic.card_count) * 100))
}

function taskLabel(count: number) {
  const mod100 = count % 100
  const mod10 = count % 10
  if (mod100 >= 11 && mod100 <= 14) return `${count} задач`
  if (mod10 === 1) return `${count} задача`
  if (mod10 >= 2 && mod10 <= 4) return `${count} задачи`
  return `${count} задач`
}

async function load() {
  loading.value = !items.value.length
  error.value = ''
  try {
    items.value = (await epicsApi.list()).items
  } catch {
    error.value = 'Не удалось загрузить проекты'
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <section class="section">
    <div class="container">
      <div v-if="error" class="notification is-danger" role="alert">{{ error }}</div>
      <div v-if="session.user" class="is-flex is-justify-content-flex-end mb-5">
        <RouterLink class="button is-primary" to="/projects/new">Создать проект</RouterLink>
      </div>

      <StatusState v-if="loading" title="Загружаем проекты…" tone="loading" />
      <StatusState v-else-if="!items.length" title="Проектов пока нет" />
      <nav v-else class="panel" aria-label="Проекты">
        <RouterLink
          v-for="epic in items"
          :key="epic.id"
          :to="`/projects/${epic.id}`"
          class="panel-block is-block py-5"
        >
          <div class="level mb-3">
            <div class="level-left">
              <h2
                :data-transition-key="`project-${epic.id}`"
                class="title is-5 mb-0"
                :style="{
                  borderLeft: '4px solid',
                  borderColor: labelStyle(epic.color).backgroundColor,
                  paddingLeft: '12px',
                }"
              >
                {{ epic.name }}
              </h2>
            </div>
            <div class="level-right">
              <div class="tags">
                <span v-if="epic.is_archived" class="tag">В архиве</span>
                <span class="tag is-primary">{{ taskLabel(epic.card_count) }}</span>
              </div>
            </div>
          </div>
          <div class="level is-mobile mb-2">
            <div class="level-left">
              <span class="is-size-7 has-text-grey">
                {{ epic.completed_card_count }} из {{ epic.card_count }} в последней колонке
              </span>
            </div>
            <div class="level-right">
              <strong class="is-size-7">{{ completionPercent(epic) }}%</strong>
            </div>
          </div>
          <progress
            :style="{ '--progress-color': progressColor(epic.color) }"
            class="progress is-primary is-small"
            :value="completionPercent(epic)"
            max="100"
          >
            {{ completionPercent(epic) }}%
          </progress>
        </RouterLink>
      </nav>
    </div>
  </section>
</template>
