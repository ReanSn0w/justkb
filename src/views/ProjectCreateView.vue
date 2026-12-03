<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { epicsApi } from '../api'
import { useToastStore } from '../stores/toasts'
import BaseButton from '../components/ui/BaseButton.vue'
import BaseField from '../components/ui/BaseField.vue'
const router = useRouter(),
  toasts = useToastStore()
const name = ref(''),
  description = ref(''),
  creating = ref(false),
  createError = ref('')
async function create() {
  if (!name.value.trim() || creating.value) return
  creating.value = true
  createError.value = ''
  try {
    const epic = await epicsApi.create({
      name: name.value.trim(),
      description: description.value.trim() || null,
      color: '#00d1b2',
      is_archived: false,
    })
    toasts.show('Проект создан')
    await router.push(`/projects/${epic.id}`)
  } catch {
    createError.value = 'Не удалось создать проект'
  } finally {
    creating.value = false
  }
}
</script>
<template>
  <section class="section">
    <div class="container project-create">
      <header class="level editor-toolbar">
        <BaseButton tone="quiet" :disabled="creating" @click="router.push('/projects')"
          >Отмена</BaseButton
        >
        <h1 class="title is-5 mb-0">Создать проект</h1>
        <BaseButton type="submit" form="create-project-form" :disabled="creating"
          >Создать</BaseButton
        >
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
            :disabled="creating"
          />
        </BaseField>
        <BaseField label="Описание" for-id="project-description">
          <textarea
            id="project-description"
            v-model.trim="description"
            class="textarea"
            rows="8"
            :disabled="creating"
          />
        </BaseField>
      </form>
      <p class="has-text-grey">Файлы можно добавить после создания проекта.</p>
    </div>
  </section>
</template>
