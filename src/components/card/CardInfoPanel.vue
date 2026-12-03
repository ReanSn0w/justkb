<script setup lang="ts">
import type { Card } from '../../api'
import ColorTag from '../ui/ColorTag.vue'
import UserAvatar from '../user/UserAvatar.vue'

defineProps<{ card: Card; columnName: string }>()
</script>

<template>
  <aside class="box" aria-labelledby="card-information-title">
    <h2 id="card-information-title" class="title is-5">Информация</h2>
    <dl class="card-information">
      <div>
        <dt class="has-text-grey is-size-7">Столбец</dt>
        <dd>
          <span class="tag">{{ columnName }}</span>
        </dd>
      </div>
      <div>
        <dt class="has-text-grey is-size-7">Проект</dt>
        <dd>
          <RouterLink v-if="card.epic" :to="`/projects/${card.epic.id}`">
            <ColorTag :color="card.epic.color">{{ card.epic.name }}</ColorTag>
          </RouterLink>
          <span v-else>Не указан</span>
        </dd>
      </div>
      <div>
        <dt class="has-text-grey is-size-7">Команда</dt>
        <dd>
          <ColorTag v-if="card.group" :color="card.group.color">{{ card.group.name }}</ColorTag>
          <span v-else>Не указана</span>
        </dd>
      </div>
      <div>
        <dt class="has-text-grey is-size-7">Исполнители</dt>
        <dd>
          <span
            v-for="assignee in card.assignees ?? (card.assignee ? [card.assignee] : [])"
            :key="assignee.id"
            class="tag is-info"
          >
            <UserAvatar :user="assignee" :size="24" />
            <span class="ml-1">{{ assignee.display_name }}</span>
          </span>
          <span v-if="!card.assignees?.length && !card.assignee">Не назначены</span>
        </dd>
      </div>
      <div>
        <dt class="has-text-grey is-size-7">Срок выполнения</dt>
        <dd>
          <time v-if="card.due_at" class="tag is-warning" :datetime="card.due_at">
            {{ new Date(card.due_at).toLocaleString() }}
          </time>
          <span v-else>Не указан</span>
        </dd>
      </div>
      <div>
        <dt class="has-text-grey is-size-7">Теги</dt>
        <dd>
          <div v-if="card.tags.length" class="tags mb-0">
            <ColorTag v-for="tag in card.tags" :key="tag.id" :color="tag.color">
              {{ tag.name }}
            </ColorTag>
          </div>
          <span v-else>Нет тегов</span>
        </dd>
      </div>
    </dl>
  </aside>
</template>

<style scoped>
.card-information {
  display: grid;
  gap: 16px;
  margin: 0;
}
.card-information dt {
  margin-bottom: 6px;
}
.card-information dd {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin: 0;
  overflow-wrap: anywhere;
}
.card-information .tag {
  max-width: 100%;
  white-space: normal;
}
</style>
