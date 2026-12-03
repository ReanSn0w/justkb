<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { archiveApi, directoryApi, ApiError } from '../../api'
import type { ArchivePolicy, ArchivePreview, BoardColumn } from '../../api/types'
import BaseButton from '../ui/BaseButton.vue'
import BaseField from '../ui/BaseField.vue'

const policy = ref<ArchivePolicy | null>(null)
const columns = ref<BoardColumn[]>([])
const preview = ref<ArchivePreview | null>(null)
const busy = ref(false)
const error = ref('')
const message = ref('')
watch(
  policy,
  () => {
    preview.value = null
    message.value = ''
  },
  { deep: true },
)
async function load() {
  busy.value = true
  error.value = ''
  try {
    const [saved, directory] = await Promise.all([archiveApi.policy(), directoryApi.columns()])
    policy.value = saved
    columns.value = directory.items
  } catch {
    error.value = 'Не удалось загрузить настройки архивации'
  } finally {
    busy.value = false
  }
}
onMounted(load)
async function check() {
  if (!policy.value) return
  busy.value = true
  error.value = ''
  preview.value = null
  try {
    preview.value = await archiveApi.preview(policy.value)
  } catch {
    error.value = 'Не удалось проверить правила. Выберите столбец и срок от 1 до 3650 дней.'
  } finally {
    busy.value = false
  }
}
async function save() {
  if (!policy.value || !preview.value) return
  busy.value = true
  error.value = ''
  try {
    policy.value = await archiveApi.savePolicy(policy.value)
    // The watcher invalidates preview after the saved version changes.
    await Promise.resolve()
    message.value = 'Правила сохранены. Проверка выполняется каждые 5 минут.'
  } catch (cause) {
    error.value =
      cause instanceof ApiError && cause.status === 409
        ? 'Настройки изменены другим администратором. Ваши значения сохранены в форме; загрузите актуальные настройки перед повторной правкой.'
        : 'Не удалось сохранить правила. Проверьте столбец и сроки.'
  } finally {
    busy.value = false
  }
}
</script>
<template>
  <div class="archive-settings" :aria-busy="busy">
    <p v-if="error" class="notification is-danger" role="alert">{{ error }}</p>
    <p v-if="message" class="notification is-success" role="status">{{ message }}</p>
    <form v-if="policy" @submit.prevent="check">
      <fieldset :disabled="busy">
        <h3 id="archive-completion-heading" class="title is-5">Завершение работы</h3>
        <section class="box" aria-labelledby="archive-completion-heading">
          <BaseField label="Колонка «Готово»" for-id="archive-done-column">
            <div class="select is-fullwidth">
              <select id="archive-done-column" v-model="policy.done_column_id">
                <option :value="null">Не выбрана</option>
                <option v-for="column in columns" :key="column.id" :value="column.id">
                  {{ column.name }}
                </option>
              </select>
            </div>
          </BaseField>
          <p class="caption">
            Определяет завершённость карточек и прогресс всех проектов. При смене колонки отсчёт
            срока начинается заново.
          </p>
        </section>
        <div class="archive-rules-grid">
          <div>
            <h3 id="archive-cards-heading" class="title is-5">Архивация карточек</h3>
            <section class="box archive-rule" aria-labelledby="archive-cards-heading">
              <label class="checkbox archive-rule-toggle"
                ><input
                  v-model="policy.cards_enabled"
                  type="checkbox"
                  role="switch"
                  aria-label="Автоматически архивировать карточки"
                  :aria-checked="policy.cards_enabled"
                />
                Архивировать автоматически</label
              >
              <BaseField label="Срок ожидания, дней" for-id="archive-card-days">
                <input
                  id="archive-card-days"
                  v-model.number="policy.cards_days"
                  class="input archive-days"
                  type="number"
                  min="1"
                  max="3650"
                  step="1"
                  required
                  :disabled="!policy.cards_enabled"
                />
              </BaseField>
              <p class="caption">
                После непрерывного нахождения в колонке «{{
                  columns.find((c) => c.id === policy?.done_column_id)?.name || 'Готово'
                }}» в течение указанного срока. Правки текста отсчёт не меняют.
              </p>
            </section>
          </div>
          <div>
            <h3 id="archive-projects-heading" class="title is-5">Архивация проектов</h3>
            <section class="box archive-rule" aria-labelledby="archive-projects-heading">
              <label class="checkbox archive-rule-toggle"
                ><input
                  v-model="policy.projects_enabled"
                  type="checkbox"
                  role="switch"
                  aria-label="Автоматически архивировать проекты"
                  :aria-checked="policy.projects_enabled"
                />
                Архивировать автоматически</label
              >
              <BaseField label="Срок ожидания, дней" for-id="archive-project-days">
                <input
                  id="archive-project-days"
                  v-model.number="policy.projects_days"
                  class="input archive-days"
                  type="number"
                  min="1"
                  max="3650"
                  step="1"
                  required
                  :disabled="!policy.projects_enabled"
                />
              </BaseField>
              <p class="caption">
                После достижения 100% готовности в течение указанного срока. Проект архивируется
                вместе с оставшимися активными карточками. Пустые проекты не архивируются.
              </p>
            </section>
          </div>
        </div>
        <details class="archive-timing">
          <summary>Как считается срок</summary>
          <p class="caption">
            День — 24 часа. После восстановления из архива отсчёт начинается заново. Архивные
            карточки и проекты можно найти и восстановить. Проверка выполняется каждые 5 минут.
          </p>
        </details>
        <h3 id="archive-review-heading" class="title is-5">Проверка и сохранение</h3>
        <section class="box" aria-labelledby="archive-review-heading">
          <p class="caption mb-4">
            Уже прошедшее время учитывается: при включении правила или сокращении срока часть
            карточек и проектов может сразу подойти для архивации. Перед сохранением проверьте
            результат.
          </p>
          <div v-if="preview" class="notification is-info is-light" role="status">
            Сейчас подходят: карточек — {{ preview.cards }}, проектов — {{ preview.projects }}.
            <p class="caption">
              Карточки этих проектов могут входить в указанное число. Фоновый обработчик повторно
              проверит условия.
            </p>
          </div>
          <div class="buttons">
            <BaseButton type="submit" tone="quiet">Проверить правила</BaseButton>
            <BaseButton :disabled="!preview || busy" @click="save">Сохранить правила</BaseButton>
          </div>
        </section>
      </fieldset>
    </form>
    <BaseButton v-if="error" tone="quiet" :disabled="busy" @click="load"
      >Загрузить сохранённые настройки</BaseButton
    >
  </div>
</template>
<style scoped>
.archive-rules-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 24px;
}
.archive-rules-grid > div {
  display: flex;
  flex-direction: column;
  min-width: 0;
}
.archive-rule {
  flex: 1;
}
.archive-rule-toggle {
  display: flex;
  align-items: flex-start;
  margin-bottom: 20px;
}
.archive-rule-toggle input {
  margin: 0.25em 0 0;
  flex-shrink: 0;
}
.archive-days {
  max-width: 120px;
}
.archive-timing {
  margin-bottom: 24px;
}
.archive-timing summary {
  cursor: pointer;
  font-weight: 500;
}
.archive-timing p {
  margin-top: 12px;
}
@media (max-width: 768px) {
  .archive-rules-grid {
    grid-template-columns: 1fr;
    gap: 0;
  }
}
</style>
