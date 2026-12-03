<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { tokensApi, type ApiToken, type IssuedToken } from '../../api'
import { useToastStore } from '../../stores/toasts'
import BaseButton from '../ui/BaseButton.vue'
import BaseDialog from '../ui/BaseDialog.vue'
import BaseField from '../ui/BaseField.vue'

const items = ref<ApiToken[]>([])
const showInactive = ref(false)
const visibleItems = computed(() =>
  items.value.filter((item) => showInactive.value || status(item) === 'активен'),
)
const name = ref('')
const read = ref(true)
const write = ref(false)
const expires = ref('')
const issued = ref<IssuedToken | null>(null)
const toasts = useToastStore()
const mcpUrl = computed(() => `${location.origin}/mcp`)

async function load() {
  items.value = (await tokensApi.list()).items
}
onMounted(load)

async function create() {
  const scopes = []
  if (read.value) scopes.push('cards:read')
  if (write.value) scopes.push('cards:write')
  issued.value = await tokensApi.create({
    name: name.value,
    scopes,
    expires_at: expires.value ? new Date(expires.value).toISOString() : null,
  })
  name.value = ''
  await load()
}
function closeSecret() {
  issued.value = null
}
async function copy() {
  if (!issued.value) return
  await navigator.clipboard.writeText(issued.value.token)
  toasts.show('Токен скопирован')
}
async function revoke(item: ApiToken) {
  if (!confirm(`Отозвать токен «${item.name}»?`)) return
  await tokensApi.revoke(item.id)
  await load()
}
function status(item: ApiToken) {
  if (item.revoked_at) return 'отозван'
  if (item.expires_at && new Date(item.expires_at) < new Date()) return 'истёк'
  return 'активен'
}
</script>

<template>
  <div class="token-settings-layout">
    <section class="token-list" aria-label="Выданные токены">
      <h3 id="issued-tokens-heading" class="title is-5">Выданные токены</h3>
      <label class="checkbox mb-4">
        <input v-model="showInactive" type="checkbox" role="switch" :aria-checked="showInactive" />
        Показывать отозванные и истёкшие
      </label>
      <div class="box" aria-labelledby="issued-tokens-heading">
        <article v-for="item in visibleItems" :key="item.id" class="media">
          <div class="media-content">
            <div class="content">
              <p>
                <strong>{{ item.name }}</strong>
                <br />
                <code>{{ item.token_prefix }}…</code>
                <br />
                <small>
                  {{ item.scopes.join(', ') }} · {{ status(item) }}
                  <template v-if="item.last_used_at">
                    · использован {{ new Date(item.last_used_at).toLocaleString() }}</template
                  >
                  <template v-if="item.expires_at">
                    · до {{ new Date(item.expires_at).toLocaleString() }}</template
                  >
                </small>
              </p>
            </div>
          </div>
          <div class="media-right">
            <BaseButton v-if="!item.revoked_at" tone="danger" @click="revoke(item)">
              Отозвать
            </BaseButton>
          </div>
        </article>
        <p v-if="!visibleItems.length" class="has-text-grey">
          {{ showInactive ? 'Токенов пока нет.' : 'Активных токенов пока нет.' }}
        </p>
      </div>
    </section>
    <div class="token-settings-sidebar">
      <h3 id="new-token-heading" class="title is-5">Новый токен</h3>
      <form class="box" aria-labelledby="new-token-heading" @submit.prevent="create">
        <BaseField label="Название">
          <input v-model.trim="name" class="input" required placeholder="Codex" />
        </BaseField>
        <fieldset class="field">
          <legend class="label">Права</legend>
          <label class="checkbox mr-4">
            <input v-model="read" type="checkbox" /> Чтение карточек
          </label>
          <label class="checkbox">
            <input v-model="write" type="checkbox" /> Изменение карточек
          </label>
        </fieldset>
        <BaseField label="Срок действия" hint="Необязательно">
          <input v-model="expires" class="input" type="datetime-local" />
        </BaseField>
        <BaseButton type="submit" :disabled="!read && !write">Выпустить токен</BaseButton>
      </form>
      <h3 id="mcp-settings-heading" class="title is-5">Remote MCP</h3>
      <aside class="box" aria-labelledby="mcp-settings-heading">
        <div class="content">
          <p>Endpoint:</p>
          <pre><code>{{ mcpUrl }}</code></pre>
          <p>Передайте токен заголовком:</p>
          <pre><code>Authorization: Bearer jkb_pat_…</code></pre>
          <p class="has-text-grey">Не добавляйте токен в URL или репозиторий.</p>
        </div>
      </aside>
    </div>
  </div>
  <BaseDialog :open="Boolean(issued)" title="Токен выпущен" @close="closeSecret">
    <div class="content">
      <p><strong>Скопируйте токен сейчас.</strong> После закрытия он больше не будет показан.</p>
      <pre><code>{{ issued?.token }}</code></pre>
    </div>
    <template #actions>
      <BaseButton tone="quiet" @click="copy">Копировать</BaseButton>
      <BaseButton @click="closeSecret">Готово</BaseButton>
    </template>
  </BaseDialog>
</template>

<style scoped>
.token-settings-layout {
  display: grid;
  grid-template-columns: minmax(0, 1.2fr) minmax(300px, 1fr);
  gap: 24px;
  align-items: start;
}
.token-list,
.token-settings-sidebar {
  min-width: 0;
}
.token-list .media + .media {
  margin-top: 18px;
  padding-top: 18px;
  border-top: 1px solid var(--j-border);
}
.token-list small {
  overflow-wrap: anywhere;
}
@media (max-width: 900px) {
  .token-settings-layout {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
