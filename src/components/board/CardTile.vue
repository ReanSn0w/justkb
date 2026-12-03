<script setup lang="ts">
import ActionMenu from '../ui/ActionMenu.vue'
import { useRoute, useRouter } from 'vue-router'
import { useBoardStore } from '../../stores/board'
import { mergeFilterQuery } from '../../features/filters'
import type { Card } from '../../api'
import UserAvatar from '../user/UserAvatar.vue'
import ColorTag from '../ui/ColorTag.vue'
defineProps<{ card: Card }>()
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
      <div class="is-flex is-justify-content-space-between is-align-items-flex-start">
        <RouterLink class="card-title-link" :to="cardURL(card.id)">
          <p class="is-size-7 has-text-grey mb-2">JKB-{{ card.number }}</p>
          <p :data-transition-key="`card-${card.id}`" class="has-text-weight-semibold">
            {{ card.title }}
          </p>
        </RouterLink>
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
        <ActionMenu :label="`Действия карточки JKB-${card.number}`">
          <template #default="{ close }">
            <RouterLink class="is-hidden-tablet" :to="cardURL(card.id, true)" @click="close"
              >Редактировать</RouterLink
            >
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
      <p v-if="card.epic" class="card-project mt-3">{{ card.epic.name }}</p>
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
.card-title-link {
  min-width: 0;
  overflow-wrap: anywhere;
}
</style>
