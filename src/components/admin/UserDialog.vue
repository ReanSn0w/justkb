<script setup lang="ts">
import { ref, watch } from 'vue'
import { directoryApi, type User, type Group } from '../../api'
import BaseDialog from '../ui/BaseDialog.vue'
import BaseButton from '../ui/BaseButton.vue'
const props = defineProps<{ open: boolean; user: User | null; groups: Group[] }>()
const emit = defineEmits<{ close: []; saved: [] }>()
const current = ref<User | null>(null)
const username = ref(''),
  displayName = ref(''),
  email = ref('')
const role = ref('member'),
  active = ref(true),
  groupIds = ref<string[]>([])
const password = ref(''),
  confirmation = ref(''),
  error = ref(''),
  passwordMessage = ref('')
const busy = ref(false)
watch(
  () => props.open,
  (open) => {
    password.value = confirmation.value = ''
    if (!open) return
    current.value = props.user
    username.value = props.user?.username || ''
    displayName.value = props.user?.display_name || ''
    email.value = props.user?.email || ''
    role.value = props.user?.role || 'member'
    active.value = props.user?.is_active ?? true
    groupIds.value = [...(props.user?.group_ids || [])]
    error.value = passwordMessage.value = ''
  },
)
function close() {
  if (!busy.value) emit('close')
}
function validPassword() {
  if (password.value.length < 12) {
    error.value = 'Пароль должен содержать не менее 12 символов'
    return false
  }
  if (password.value !== confirmation.value) {
    error.value = 'Пароли не совпадают'
    return false
  }
  return true
}
async function save() {
  if (busy.value || !displayName.value.trim() || (!current.value && !username.value.trim())) return
  error.value = ''
  if (!current.value && !validPassword()) return
  busy.value = true
  let changed = false
  try {
    if (!current.value) {
      current.value = await directoryApi.createUser({
        username: username.value.trim(),
        display_name: displayName.value.trim(),
        email: email.value.trim(),
        role: role.value,
        password: password.value,
      })
      changed = true
      password.value = confirmation.value = ''
    }
    await directoryApi.updateUser(current.value.id, {
      display_name: displayName.value.trim(),
      email: email.value.trim(),
      role: current.value.account_type === 'bot' ? 'member' : role.value,
      is_active: active.value,
    })
    changed = true
    await directoryApi.setUserGroups(current.value.id, groupIds.value)
    emit('close')
  } catch {
    error.value = changed
      ? 'Часть изменений сохранена. Проверьте данные и повторите сохранение; новый пользователь повторно создан не будет.'
      : 'Не удалось сохранить пользователя. Проверьте данные и повторите попытку.'
  } finally {
    if (changed) emit('saved')
    busy.value = false
  }
}
async function changePassword() {
  if (busy.value || !current.value || current.value.account_type === 'bot') return
  error.value = passwordMessage.value = ''
  if (!validPassword()) return
  busy.value = true
  try {
    await directoryApi.setUserPassword(current.value.id, password.value)
    password.value = confirmation.value = ''
    passwordMessage.value = 'Пароль изменён'
  } catch {
    error.value = 'Не удалось изменить пароль'
  } finally {
    busy.value = false
  }
}
</script>
<template>
  <BaseDialog
    :open="open"
    :title="current ? 'Редактировать пользователя' : 'Новый пользователь'"
    @close="close"
  >
    <div v-if="error" class="notification is-danger" role="alert">{{ error }}</div>
    <form id="user-details" class="user-form" @submit.prevent="save">
      <fieldset :disabled="busy">
        <div class="field">
          <label class="label" for="user-login">Логин</label
          ><input
            id="user-login"
            v-model="username"
            class="input"
            required
            :disabled="!!current"
            autocomplete="off"
          />
        </div>
        <div class="field">
          <label class="label" for="user-display-name">Отображаемое имя</label
          ><input id="user-display-name" v-model="displayName" class="input" required />
        </div>
        <div class="field">
          <label class="label" for="user-email">Электронная почта</label
          ><input id="user-email" v-model="email" class="input" type="email" />
        </div>
        <div v-if="current?.account_type !== 'bot'" class="field">
          <label class="label" for="user-role">Роль</label>
          <div class="select is-fullwidth">
            <select id="user-role" v-model="role">
              <option value="member">Участник</option>
              <option value="admin">Администратор</option>
            </select>
          </div>
        </div>
        <fieldset class="field">
          <legend class="label">Статус аккаунта</legend>
          <label class="checkbox"><input v-model="active" type="checkbox" /> Аккаунт активен</label>
        </fieldset>
        <fieldset class="field">
          <legend class="label">Команды</legend>
          <p v-if="!groups.length" class="help">Команд пока нет.</p>
          <label v-for="group in groups" :key="group.id" class="checkbox user-group-option"
            ><input v-model="groupIds" type="checkbox" :value="group.id" /> {{ group.name }}</label
          >
        </fieldset>
      </fieldset>
    </form>
    <form
      v-if="current?.account_type !== 'bot'"
      id="user-password"
      class="user-form user-password-section"
      aria-labelledby="user-password-heading"
      @submit.prevent="current ? changePassword() : save()"
    >
      <h3 id="user-password-heading" class="user-section-title">
        {{ current ? 'Смена пароля' : 'Пароль для входа' }}
      </h3>
      <fieldset :disabled="busy">
        <p v-if="current" class="help mb-3">Пароль меняется отдельно от остальных настроек.</p>
        <div class="field">
          <label class="label" for="user-password-value">{{
            current ? 'Новый пароль' : 'Пароль'
          }}</label
          ><input
            id="user-password-value"
            v-model="password"
            class="input"
            type="password"
            autocomplete="new-password"
            minlength="12"
            required
            :form="current ? 'user-password' : 'user-details'"
          />
          <p class="help">Не менее 12 символов.</p>
        </div>
        <div class="field">
          <label class="label" for="user-password-confirm">Повторите пароль</label
          ><input
            id="user-password-confirm"
            v-model="confirmation"
            class="input"
            type="password"
            autocomplete="new-password"
            required
            :form="current ? 'user-password' : 'user-details'"
          />
        </div>
        <BaseButton v-if="current" type="submit" tone="quiet" :disabled="busy || !password"
          >Изменить пароль</BaseButton
        >
        <p v-if="passwordMessage" role="status">{{ passwordMessage }}</p>
      </fieldset>
    </form>
    <template #actions>
      <BaseButton type="submit" form="user-details" :disabled="busy">{{
        current ? 'Сохранить' : 'Создать пользователя'
      }}</BaseButton>
      <BaseButton tone="quiet" :disabled="busy" @click="close">Отмена</BaseButton>
    </template>
  </BaseDialog>
</template>
<style scoped>
.user-form legend {
  padding: 0;
}
.user-form .checkbox {
  display: flex;
  align-items: flex-start;
  line-height: 1.5;
}
.user-form .checkbox input {
  flex-shrink: 0;
  margin: 0.25em 0 0;
}
.user-group-option + .user-group-option {
  margin-top: 8px;
}
.user-form > fieldset > .field:last-child {
  margin-bottom: 0;
}
.user-password-section {
  margin-top: 24px;
  padding-top: 24px;
  border-top: 1px solid var(--j-border);
}
.user-section-title {
  margin: 0 0 16px;
  font-size: 1.2rem;
  font-weight: 600;
}
</style>
