<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import Sortable, { type SortableEvent } from 'sortablejs'
import { useSessionStore } from '../stores/session'
import { usePanelStore } from '../stores/panels'
import { useBoardStore } from '../stores/board'
import CardTile from '../components/board/CardTile.vue'
import BoardFilters from '../components/board/BoardFilters.vue'
import StatusState from '../components/ui/StatusState.vue'
import BaseButton from '../components/ui/BaseButton.vue'
import { useToastStore } from '../stores/toasts'
import { ApiError, type Card } from '../api'
import { filtersFromQuery, queryFromFilters, mergeFilterQuery } from '../features/filters'
import { cardMoveReference } from '../features/card-order'
const board = useBoardStore(),
  toasts = useToastStore(),
  initialized = ref(false),
  draft = ref<Record<string, string>>({}),
  route = useRoute(),
  router = useRouter()
const session = useSessionStore()
const panels = usePanelStore()
const activeFilters = computed(() =>
  Object.values(board.filters).some((v) => (Array.isArray(v) ? v.length > 0 : Boolean(v))),
)
watch(
  activeFilters,
  (value) => {
    panels.activeFilters = value
  },
  { immediate: true },
)
let sortables: Sortable[] = []
let timer: ReturnType<typeof setTimeout> | undefined
let alive = true
let syncing = false
const signature = () => JSON.stringify(queryFromFilters(board.filters))
function scheduleLoad() {
  clearTimeout(timer)
  timer = setTimeout(async () => {
    if (!alive) return
    if (!(await board.loadCards())) toasts.show('Не удалось обновить задачи', 'error')
  }, 250)
}

onMounted(async () => {
  const explicit = filtersFromQuery(route.query)
  if (
    !route.query.unfiltered &&
    !Object.keys(queryFromFilters(explicit)).length &&
    Object.keys(session.defaults).length
  ) {
    board.filters = { ...session.defaults, tag_ids: session.defaults.tag_ids?.slice() }
    void router.replace({ query: mergeFilterQuery(route.query, board.filters) })
  } else board.filters = explicit
  if (board.columns.length) {
    initialized.value = true
    await nextTick()
    initializeSorting()
  }
  await board.initialize()
  if (!alive) return
  initialized.value = true
  await nextTick()
  initializeSorting()
})
onUnmounted(() => {
  alive = false
  clearTimeout(timer)
  sortables.forEach((sortable) => sortable.destroy())
  sortables = []
})
watch(
  () => board.filters,
  () => {
    if (!initialized.value || syncing || !alive) return
    const query = mergeFilterQuery(route.query, board.filters)
    if (!activeFilters.value && Object.keys(session.defaults).length) query.unfiltered = '1'
    else delete query.unfiltered
    void router.replace({ query })
    scheduleLoad()
  },
  { deep: true, flush: 'sync' },
)
watch(
  () => route.query,
  (query) => {
    const filters = filtersFromQuery(query)
    if (JSON.stringify(queryFromFilters(filters)) === signature()) return
    syncing = true
    board.filters = filters
    syncing = false
    if (initialized.value) scheduleLoad()
  },
)
async function add(column: string) {
  const title = draft.value[column]?.trim()
  if (!title) return
  try {
    await board.create(column, title)
    draft.value[column] = ''
  } catch (cause) {
    if (cause instanceof ApiError && cause.code === 'card_creation_not_allowed') {
      toasts.show(
        'Создание в этом столбце запрещено. Текст сохранён; выберите разрешённый столбец.',
        'error',
      )
      await board.loadDirectories().catch(() => undefined)
    } else toasts.show('Не удалось создать карточку', 'error')
  }
}
async function reordered(event: SortableEvent) {
  const cardID = (event.item as HTMLElement).dataset.cardId
  const columnID = (event.to as HTMLElement).dataset.columnId
  if (!cardID || !columnID || (event.from === event.to && event.oldIndex === event.newIndex)) return
  const card = board.cards.find((item) => item.id === cardID)
  if (!card) return
  try {
    await board.move(card, columnID, cardMoveReference(event.item as HTMLElement))
  } catch {
    board.cards = []
    await nextTick()
    await board.loadCards()
    toasts.show('Карточка изменилась. Доска обновлена.', 'error')
  }
}
function initializeSorting() {
  sortables.forEach((sortable) => sortable.destroy())
  sortables = Array.from(document.querySelectorAll<HTMLElement>('[data-card-list]')).map(
    (element) =>
      new Sortable(element, {
        group: 'board-cards',
        animation: 150,
        draggable: '[data-card-id]',
        filter: (event) =>
          event.type.startsWith('touch') ||
          ('pointerType' in event && event.pointerType === 'touch') ||
          (event.target instanceof Element &&
            Boolean(event.target.closest('a,button,select,input,[data-edit-card]'))),
        preventOnFilter: false,
        fallbackOnBody: true,
        swapThreshold: 0.65,
        onEnd: (event) => void reordered(event),
      }),
  )
}
async function keyboard(card: Card, target: string) {
  try {
    await board.move(card, target)
  } catch {
    toasts.show('Не удалось переместить карточку. Данные обновлены.', 'error')
    await board.loadCards()
  }
}
</script>
<template>
  <Teleport defer to="#inspector-content"><BoardFilters /></Teleport>
  <section v-if="board.loading" class="section pt-0">
    <StatusState title="Загружаем доску…" tone="loading" />
  </section>
  <section v-else-if="board.error" class="section pt-0">
    <StatusState :title="board.error" tone="error">
      <BaseButton @click="board.initialize">Повторить</BaseButton>
    </StatusState>
  </section>
  <section v-else-if="!board.columns.length" class="section pt-0">
    <StatusState title="Нет колонок" detail="Администратор должен создать хотя бы одну колонку." />
  </section>
  <div v-else data-board-scroll class="board-scroll" aria-label="Kanban-доска">
    <section class="section pt-0">
      <p
        v-if="!board.columns.some((column) => column.allow_card_creation)"
        class="notification"
        role="status"
      >
        Создание карточек запрещено во всех столбцах. Администратор может разрешить его в настройках
        колонок.
      </p>
      <div class="board-columns">
        <div v-for="column in board.columns" :key="column.id" class="board-column">
          <section class="board-column-surface">
            <header class="level is-mobile mb-4">
              <div class="level-left">
                <h2 class="title is-5 mb-0">{{ column.name }}</h2>
              </div>
              <div class="level-right">
                <span class="tag"
                  >{{ board.byColumn[column.id]?.length || 0
                  }}<template v-if="column.wip_limit"> / {{ column.wip_limit }}</template></span
                >
              </div>
            </header>
            <form
              v-if="column.allow_card_creation"
              class="field has-addons mb-4"
              @submit.prevent="add(column.id)"
            >
              <div class="control is-expanded">
                <input
                  v-model="draft[column.id]"
                  class="input"
                  :aria-label="`Новая карточка в ${column.name}`"
                  placeholder="Новая карточка…"
                />
              </div>
              <div class="control">
                <BaseButton
                  type="submit"
                  :disabled="!draft[column.id]?.trim()"
                  :tone="draft[column.id]?.trim() ? 'primary' : 'quiet'"
                  aria-label="Создать карточку"
                  >+</BaseButton
                >
              </div>
            </form>
            <div v-if="!column.allow_card_creation && draft[column.id]" class="notification">
              <label :for="`saved-draft-${column.id}`">Сохранённый текст карточки</label>
              <textarea
                :id="`saved-draft-${column.id}`"
                v-model="draft[column.id]"
                class="textarea"
              />
            </div>
            <div data-card-list :data-column-id="column.id">
              <div v-for="card in board.byColumn[column.id]" :key="card.id" :data-card-id="card.id">
                <CardTile :card="card" @move="keyboard(card, $event)" />
              </div>
            </div>
          </section>
        </div>
      </div>
    </section>
  </div>
</template>
