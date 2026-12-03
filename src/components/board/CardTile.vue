<script setup lang="ts">
import { useMediaQuery } from '@vueuse/core'
import ActionMenu from '../ui/ActionMenu.vue'
import { useRoute, useRouter } from 'vue-router'
import { useBoardStore } from '../../stores/board'
import { mergeFilterQuery } from '../../features/filters'
import type { Card } from '../../api'
import UserAvatar from '../user/UserAvatar.vue'
import ColorTag from '../ui/ColorTag.vue'
defineProps<{ card: Card }>()
const desktop = useMediaQuery('(min-width: 769px)')
const route = useRoute()
const router = useRouter()
const board = useBoardStore()
function cardURL(id: string, edit = false) {
  const returnTo = router.resolve({
    path: '/',
    query: mergeFilterQuery(route.query, board.filters),
  }).fullPath
  return {
    path: `/cards/${id}${edit ? '/edit' : ''}`,
    query: { return_to: returnTo, ...(edit ? { edit_return: 'board' } : {}) },
  }
}
const emit = defineEmits<{ move: [column: string] }>()
function move(event: Event, close: () => void) {
  emit('move', (event.target as HTMLSelectElement).value)
  close()
}
</script>
<template>
  <article class="card mb-4" tabindex="0" :aria-label="`JKB-${card.number}: ${card.title}`">
    <div class="card-content p-4">
      <div class="card-heading-row">
        <RouterLink class="card-number is-size-7 has-text-grey" :to="cardURL(card.id)"
          >JKB-{{ card.number }}</RouterLink
        >
        <RouterLink
          :to="cardURL(card.id, true)"
          class="button is-small is-flex-shrink-0 ml-2 is-hidden-mobile"
          data-edit-card
          :aria-label="`Редактировать карточку JKB-${card.number}`"
          title="Редактировать карточку"
        >
          <svg
            viewBox="0 0 24 24"
            width="16"
            height="16"
            aria-hidden="true"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
            stroke-linecap="round"
            stroke-linejoin="round"
          >
            <path d="m14 6 4 4M4 20l4.5-1 11-11a2.8 2.8 0 0 0-4-4l-11 11z" />
          </svg>
        </RouterLink>
        <ActionMenu
          :label="`${desktop ? 'Переместить карточку' : 'Действия карточки'} JKB-${card.number}`"
        >
          <template #trigger>
            <svg
              class="is-hidden-mobile"
              viewBox="0 0 24 24"
              width="18"
              height="18"
              aria-hidden="true"
              fill="none"
              stroke="currentColor"
              stroke-width="2"
              stroke-linecap="round"
              stroke-linejoin="round"
            >
              <title>Переместить карточку</title>
              <path d="M4 8h16m-4-4 4 4-4 4M20 16H4m4-4-4 4 4 4" />
            </svg>
            <svg
              class="is-hidden-tablet"
              viewBox="0 0 24 24"
              width="18"
              height="18"
              aria-hidden="true"
              fill="currentColor"
            >
              <circle cx="5" cy="12" r="2" />
              <circle cx="12" cy="12" r="2" />
              <circle cx="19" cy="12" r="2" />
            </svg>
          </template>
          <template #default="{ close }">
            <RouterLink
              class="button is-primary is-hidden-tablet card-menu-edit"
              :to="cardURL(card.id, true)"
              @click="close"
            >
              <svg
                viewBox="0 0 24 24"
                width="18"
                height="18"
                aria-hidden="true"
                fill="none"
                stroke="currentColor"
                stroke-width="2"
                stroke-linecap="round"
                stroke-linejoin="round"
              >
                <path d="m14 6 4 4M4 20l4.5-1 11-11a2.8 2.8 0 0 0-4-4l-11 11z" />
              </svg>
              Редактировать
            </RouterLink>
            <label class="label" :for="`move-${card.id}`">Переместить в…</label>
            <div class="select">
              <select :id="`move-${card.id}`" :value="card.column_id" @change="move($event, close)">
                <option v-for="column in board.columns" :key="column.id" :value="column.id">
                  {{ column.name }}
                </option>
              </select>
            </div>
          </template>
        </ActionMenu>
      </div>
      <RouterLink
        class="card-title-link has-text-weight-semibold"
        :to="cardURL(card.id)"
        :data-transition-key="`card-${card.id}`"
        >{{ card.title }}</RouterLink
      >
      <p v-if="card.epic" class="card-project mt-3">
        <ColorTag :color="card.epic.color">{{ card.epic.name }}</ColorTag>
      </p>
      <div class="tags mt-3 mb-2">
        <ColorTag v-if="card.group" :color="card.group.color">{{ card.group.name }}</ColorTag>
      </div>
      <div class="tags mb-2">
        <span
          v-for="assignee in card.assignees ?? (card.assignee ? [card.assignee] : [])"
          :key="assignee.id"
          class="tag is-info"
        >
          <UserAvatar :user="assignee" :size="24" />
          <span class="ml-1">{{ assignee.display_name }}</span>
        </span>
      </div>
      <div v-if="card.tags.length" class="tags mb-3">
        <ColorTag v-for="tag in card.tags" :key="tag.id" :color="tag.color">
          {{ tag.name }}
        </ColorTag>
      </div>
    </div>
  </article>
</template>

<style scoped>
.card-heading-row {
  display: flex;
  align-items: center;
  margin-bottom: 12px;
}
.card-number {
  margin-right: auto;
  min-width: 0;
}
.card-title-link {
  display: block;
  min-width: 0;
  overflow-wrap: anywhere;
}
.card-menu-edit {
  width: 100%;
  margin-bottom: 16px;
}
.card-menu-edit svg {
  display: block;
  flex-shrink: 0;
}
.action-menu {
  margin-left: 8px;
}
</style>
