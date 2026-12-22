<script setup lang="ts">
import ProjectAssignee from '../components/ProjectAssignee.vue'
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { epicsApi } from '../api'
import { useToastStore } from '../stores/toasts'
import BaseButton from '../components/ui/BaseButton.vue'
import ColorPicker from '../components/ui/ColorPicker.vue'
import { defaultColor } from '../features/palette'
import BaseField from '../components/ui/BaseField.vue'
const router = useRouter(),
  toasts = useToastStore()
const name = ref(''),
  description = ref(''),
  creating = ref(false),
  createError = ref('')
const assignee = ref('')
const color = ref(defaultColor)
const files = ref<File[]>([])
const createdId = ref('')
const maxBytes = Number(import.meta.env.VITE_MAX_UPLOAD_BYTES || 25 * 1024 * 1024)
function selectFiles(event: Event) {
  const input = event.target as HTMLInputElement
  const selected = Array.from(input.files || [])
  if (selected.some((file) => file.size > maxBytes)) {
    createError.value = `Размер каждого файла должен быть не больше ${Math.round(maxBytes / 1024 / 1024)} МБ`
  } else {
    files.value.push(...selected)
    createError.value = ''
  }
  input.value = ''
}
async function create() {
  if (!name.value.trim() || creating.value) return
  creating.value = true
  createError.value = ''
  try {
    if (!createdId.value) {
      const epic = await epicsApi.create({
        name: name.value.trim(),
        description: description.value.trim() || null,
        default_assignee_id: assignee.value || undefined,
        color: color.value,
        is_archived: false,
      })
      createdId.value = epic.id
    }
    while (files.value.length) {
      await epicsApi.upload(createdId.value, files.value[0]!)
      files.value.shift()
    }
    toasts.show('Проект создан')
    await router.push(`/projects/${createdId.value}`)
  } catch {
    createError.value = createdId.value
      ? 'Проект создан, но не все файлы загружены. Повторите загрузку — уже загруженные файлы не будут отправлены снова.'
      : 'Не удалось создать проект'
  } finally {
    creating.value = false
  }
}
</script>
<template>
  <section class="section">
    <div class="container">
      <header class="level editor-toolbar detail-toolbar">
        <BaseButton
          tone="quiet"
          :disabled="creating"
          @click="router.push(createdId ? `/projects/${createdId}` : '/projects')"
          >{{ createdId ? 'К проекту' : 'Отмена' }}</BaseButton
        >
        <h1 class="title is-5 mb-0">Создать проект</h1>
        <BaseButton type="submit" form="create-project-form" :disabled="creating">{{
          createdId ? 'Повторить загрузку' : 'Создать'
        }}</BaseButton>
      </header>
      <form class="box" id="create-project-form" @submit.prevent="create">
        <div v-if="createError" class="notification is-danger" role="alert">
          {{ createError }}
        </div>
        <BaseField label="Название" for-id="project-name">
          <input
            id="project-name"
            autofocus
            v-model.trim="name"
            class="input"
            required
            :disabled="creating || !!createdId"
          />
        </BaseField>
        <BaseField label="Цвет"
          ><ColorPicker v-model="color" :disabled="creating || !!createdId"
        /></BaseField>
        <ProjectAssignee v-model="assignee" :disabled="creating || !!createdId" />
        <BaseField label="Описание" for-id="project-description">
          <textarea
            id="project-description"
            v-model.trim="description"
            class="textarea"
            rows="8"
            :disabled="creating || !!createdId"
          />
        </BaseField>
        <section aria-labelledby="project-files-heading">
          <h2 id="project-files-heading" class="title is-5">Вложения</h2>
          <div class="file has-name is-fullwidth">
            <label class="file-label">
              <input
                class="file-input"
                type="file"
                multiple
                aria-label="Выбрать файлы"
                :disabled="creating"
                @change="selectFiles"
              />
              <span class="file-cta">Выбрать файлы</span>
            </label>
          </div>
          <p class="caption mt-3">
            Выбранные файлы загрузятся при создании проекта. До
            {{ Math.round(maxBytes / 1024 / 1024) }} МБ на файл.
          </p>
          <ul v-if="files.length" class="project-pending-files">
            <li v-for="(file, index) in files" :key="index">
              <span>{{ file.name }}</span>
              <button
                class="button is-small"
                type="button"
                :disabled="creating"
                :aria-label="`Убрать файл ${file.name}`"
                @click="files.splice(index, 1)"
              >
                Убрать
              </button>
            </li>
          </ul>
        </section>
      </form>
    </div>
  </section>
</template>
