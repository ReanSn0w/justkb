<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { directoryApi, type User } from '../api'
import BaseField from './ui/BaseField.vue'
defineProps<{ disabled?: boolean }>()
const value = defineModel<string | null>()
const users = ref<User[]>([])
const failed = ref(false)
onMounted(async () => {
  try {
    users.value = (await directoryApi.users()).items.filter((u) => u.is_active)
  } catch {
    failed.value = true
  }
})
</script>
<template>
  <BaseField label="Исполнитель новых задач" for-id="project-assignee">
    <div class="select is-fullwidth">
      <select
        id="project-assignee"
        :value="value || ''"
        :disabled="disabled"
        @change="value = ($event.target as HTMLSelectElement).value"
      >
        <option value="">Без исполнителя</option>
        <option v-if="value && !users.some((u) => u.id === value)" :value="value">
          Недоступный пользователь
        </option>
        <option v-for="user in users" :key="user.id" :value="user.id">
          {{ user.display_name }}
        </option>
      </select>
    </div>
    <p v-if="failed" role="alert">Не удалось загрузить пользователей</p>
  </BaseField>
</template>
