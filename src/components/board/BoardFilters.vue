<script setup lang="ts">
import BaseButton from '../ui/BaseButton.vue'
import { authApi } from '../../api'
import { useSessionStore } from '../../stores/session'
import { useToastStore } from '../../stores/toasts'
import { computed, ref } from 'vue'
import { useBoardStore } from '../../stores/board'
import ColorTag from '../ui/ColorTag.vue'
const board = useBoardStore()
const session = useSessionStore()
const toast = useToastStore()
const saving = ref(false)
const saved = computed(() => Object.keys(session.defaults).length > 0)
async function save(clear = false) {
  saving.value = true
  try {
    session.defaults = await authApi.saveFilters(clear ? {} : board.filters)
    toast.show(clear ? 'Настройки фильтров удалены' : 'Фильтры сохранены для вашего аккаунта')
  } catch {
    toast.show('Не удалось сохранить фильтры', 'error')
  } finally {
    saving.value = false
  }
}
function apply() {
  board.filters = { ...session.defaults, tag_ids: session.defaults.tag_ids?.slice() }
}
const active = computed(() =>
  Object.values(board.filters).some((value) =>
    Array.isArray(value) ? value.length : Boolean(value),
  ),
)
function toggleTag(id: string) {
  const current = board.filters.tag_ids || []
  board.filters.tag_ids = current.includes(id) ? current.filter((x) => x !== id) : [...current, id]
}
</script>
<template>
  <aside class="box p-4" aria-label="Фильтры доски">
    <p :class="['mb-3', { 'is-invisible': !board.refreshing }]" aria-live="polite">Обновляем…</p>
    <div class="field is-grouped is-grouped-multiline">
      <div class="control is-expanded">
        <input
          v-model.trim="board.filters.q"
          class="input"
          type="search"
          placeholder="Поиск задач…"
          aria-label="Поиск задач"
        />
      </div>
      <div class="control is-expanded">
        <div class="select is-fullwidth">
          <select v-model="board.filters.epic_id" aria-label="Проект">
            <option :value="undefined" disabled>Выберите проект</option>
            <option value="">Все проекты</option>
            <option value="none">Без проекта</option>
            <option v-for="epic in board.epics" :key="epic.id" :value="epic.id">
              {{ epic.name }}
            </option>
          </select>
        </div>
      </div>
      <div class="control is-expanded">
        <div class="select is-fullwidth">
          <select v-model="board.filters.group_id" aria-label="Команда">
            <option :value="undefined" disabled>Выберите команду</option>
            <option value="">Все команды</option>
            <option value="none">Без команды</option>
            <option v-for="group in board.groups" :key="group.id" :value="group.id">
              {{ group.name }}
            </option>
          </select>
        </div>
      </div>
      <div class="control is-expanded">
        <div class="select is-fullwidth">
          <select v-model="board.filters.assignee_id" aria-label="Исполнитель">
            <option :value="undefined" disabled>Выберите исполнителя</option>
            <option value="">Все исполнители</option>
            <option value="me">Мои задачи</option>
            <option value="none">Без исполнителя</option>
            <option v-for="user in board.users" :key="user.id" :value="user.id">
              {{ user.display_name }}
            </option>
          </select>
        </div>
      </div>
      <div v-if="active" class="control">
        <button class="button" @click="board.filters = {}">Сбросить</button>
      </div>
    </div>
    <div v-if="board.tags.length" class="tags">
      <ColorTag
        v-for="tag in board.tags"
        :key="tag.id"
        as="button"
        class="is-medium"
        :color="tag.color"
        :selected="board.filters.tag_ids?.includes(tag.id)"
        :aria-pressed="board.filters.tag_ids?.includes(tag.id)"
        @click="toggleTag(tag.id)"
      >
        {{ tag.name }}
      </ColorTag>
    </div>
    <div class="buttons mt-3">
      <BaseButton :disabled="saving || !active" @click="save()">Сделать по умолчанию</BaseButton>
      <BaseButton v-if="saved" tone="quiet" @click="apply">Применить сохранённые</BaseButton>
      <BaseButton v-if="saved" tone="quiet" :disabled="saving" @click="save(true)"
        >Удалить сохранённые</BaseButton
      >
    </div>
  </aside>
</template>
