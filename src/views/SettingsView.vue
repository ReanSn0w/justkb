<script setup lang="ts">
import UserDialog from '../components/admin/UserDialog.vue'
import SettingsLayout from '../components/ui/SettingsLayout.vue'
import { useRoute } from 'vue-router'
import { computed, watch } from 'vue'
import { nextTick, onMounted, ref } from 'vue'
import { ApiError, directoryApi, type BoardColumn, type Group, type Tag, type User } from '../api'
import BaseDialog from '../components/ui/BaseDialog.vue'
import { useBoardStore } from '../stores/board'
import BaseButton from '../components/ui/BaseButton.vue'
import BaseField from '../components/ui/BaseField.vue'
import UserAvatar from '../components/user/UserAvatar.vue'
import BotSettings from '../components/admin/BotSettings.vue'
import ArchiveSettings from '../components/admin/ArchiveSettings.vue'
import BackupSettings from '../components/admin/BackupSettings.vue'
import ColorTag from '../components/ui/ColorTag.vue'
import { useToastStore } from '../stores/toasts'
type DirectoryTab = 'users' | 'groups' | 'columns' | 'tags'
type Tab = DirectoryTab | 'backup' | 'archive' | 'bots'
type RenameKind = Exclude<DirectoryTab, 'users'>
type RenameItem = Group | BoardColumn | Tag
const labels: Record<Tab, string> = {
  users: 'Пользователи',
  columns: 'Колонки',
  groups: 'Команды',
  tags: 'Теги',
  bots: 'Боты',
  archive: 'Архивация',
  backup: 'Резервные копии',
}
const route = useRoute()
const tab = computed<Tab>(() =>
  typeof route.query.tab === 'string' && route.query.tab in labels
    ? (route.query.tab as Tab)
    : 'users',
)
const directoryTitles: Record<DirectoryTab, { create: string; list: string }> = {
  users: { create: 'Новый пользователь', list: 'Список пользователей' },
  groups: { create: 'Новая команда', list: 'Список команд' },
  columns: { create: 'Новая колонка', list: 'Порядок колонок' },
  tags: { create: 'Новый тег', list: 'Список тегов' },
}
const directoryTitle = computed(() => directoryTitles[tab.value as DirectoryTab])
const board = useBoardStore()
const allowCreation = ref(false),
  renameAllowCreation = ref(false)
const users = ref<User[]>([]),
  groups = ref<Group[]>([]),
  columns = ref<BoardColumn[]>([]),
  tags = ref<Tag[]>([]),
  name = ref(''),
  color = ref('#00d1b2'),
  error = ref(''),
  renaming = ref<{ kind: RenameKind; item: RenameItem } | null>(null),
  renameName = ref(''),
  renameColor = ref('#00d1b2'),
  renameError = ref(''),
  renameBusy = ref(false),
  renameInput = ref<HTMLInputElement | null>(null),
  toasts = useToastStore()
const creating = ref(false)
const createBusy = ref(false)
const createError = ref('')
const userDialogOpen = ref(false)
const editingUser = ref<User | null>(null)
function editUser(user: User | null) {
  editingUser.value = user
  userDialogOpen.value = true
}
function startCreate() {
  if (tab.value === 'users') {
    editUser(null)
    return
  }
  name.value = ''
  color.value = '#00d1b2'
  allowCreation.value = false
  createError.value = ''
  creating.value = true
}
function closeCreate() {
  if (!createBusy.value) creating.value = false
}
watch(tab, () => {
  creating.value = false
  userDialogOpen.value = false
})
async function load() {
  try {
    const [u, g, c, t] = await Promise.all([
      directoryApi.users(true),
      directoryApi.groups(),
      directoryApi.columns(),
      directoryApi.tags(),
    ])
    users.value = u.items
    groups.value = g.items
    columns.value = c.items.sort((a, b) => a.position - b.position)
    board.columns = columns.value
    tags.value = t.items
  } catch (cause) {
    error.value =
      cause instanceof ApiError && cause.status === 403
        ? 'Недостаточно прав администратора'
        : 'Не удалось загрузить настройки'
  }
}
onMounted(load)
async function create() {
  if (createBusy.value || !name.value.trim()) return
  createBusy.value = true
  createError.value = ''
  const kind = tab.value
  const data = { name: name.value.trim(), color: color.value }
  try {
    if (kind === 'groups') await directoryApi.createGroup(data)
    else if (kind === 'columns')
      await directoryApi.createColumn({ name: data.name, allow_card_creation: allowCreation.value })
    else await directoryApi.createTag(data)
    creating.value = false
    name.value = ''
    allowCreation.value = false
    await load()
    toasts.show('Справочник обновлён')
  } catch {
    createError.value = 'Не удалось создать запись'
  } finally {
    createBusy.value = false
  }
}
async function moveColumn(index: number, delta: number) {
  const next = [...columns.value],
    target = index + delta
  if (target < 0 || target >= next.length) return
  ;[next[index], next[target]] = [next[target]!, next[index]!]
  await directoryApi.reorderColumns(next.map((x) => x.id))
  await load()
}
function startRename(kind: RenameKind, item: RenameItem) {
  renaming.value = { kind, item }
  renameName.value = item.name
  if (kind === 'columns') renameAllowCreation.value = (item as BoardColumn).allow_card_creation
  if ('color' in item) renameColor.value = item.color
  renameError.value = ''
  void nextTick(() => renameInput.value?.focus())
}
function cancelRename() {
  if (renameBusy.value) return
  renaming.value = null
}
async function saveRename() {
  const current = renaming.value,
    value = renameName.value.trim()
  if (!current || !value) return
  renameBusy.value = true
  renameError.value = ''
  try {
    if (current.kind === 'groups') {
      const group = current.item as Group
      await directoryApi.updateGroup(group.id, {
        name: value,
        color: renameColor.value,
        description: group.description,
      })
    } else if (current.kind === 'columns') {
      const column = current.item as BoardColumn
      await directoryApi.updateColumn(column.id, {
        name: value,
        wip_limit: column.wip_limit,
        allow_card_creation: renameAllowCreation.value,
      })
    } else {
      const tag = current.item as Tag
      await directoryApi.updateTag(tag.id, { name: value, color: renameColor.value })
    }
    await load()
    renaming.value = null
    toasts.show('Запись обновлена')
  } catch {
    renameError.value = 'Не удалось изменить запись'
  } finally {
    renameBusy.value = false
  }
}
</script>
<template>
  <section class="section">
    <div class="container">
      <div v-if="error" class="notification is-danger" role="alert">{{ error }}</div>
      <SettingsLayout :labels="labels" :selected="tab" title="Настройки системы">
        <div v-if="directoryTitle" class="settings-block-header">
          <h3 id="directory-list-heading" class="title is-5">{{ directoryTitle.list }}</h3>
          <BaseButton @click="startCreate">{{ directoryTitle.create }}</BaseButton>
        </div>
        <BaseDialog
          v-if="directoryTitle"
          :open="creating"
          :title="directoryTitle.create"
          @close="closeCreate"
        >
          <form id="directory-create" @submit.prevent="create">
            <div v-if="createError" class="notification is-danger" role="alert">
              {{ createError }}
            </div>
            <BaseField :label="tab === 'users' ? 'Имя/логин' : 'Название'">
              <input
                v-model.trim="name"
                :aria-label="tab === 'users' ? 'Имя/логин' : 'Название'"
                class="input"
                required
                :disabled="createBusy"
              />
            </BaseField>
            <BaseField v-if="['groups', 'tags'].includes(tab)" label="Цвет">
              <input
                v-model="color"
                aria-label="Цвет"
                class="input"
                type="color"
                :disabled="createBusy"
              />
            </BaseField>
            <template v-if="tab === 'columns'">
              <label class="checkbox"
                ><input
                  v-model="allowCreation"
                  type="checkbox"
                  role="switch"
                  :aria-checked="allowCreation"
                  :disabled="createBusy"
                />
                Разрешать создание карточек</label
              >
              <p class="help">Перемещение существующих карточек остаётся доступным.</p>
            </template>
          </form>
          <template #actions>
            <BaseButton type="submit" form="directory-create" :disabled="createBusy || !name.trim()"
              >Добавить</BaseButton
            >
            <BaseButton tone="quiet" :disabled="createBusy" @click="closeCreate">Отмена</BaseButton>
          </template>
        </BaseDialog>
        <div
          v-if="tab !== 'backup' && tab !== 'archive' && tab !== 'bots'"
          class="box"
          aria-labelledby="directory-list-heading"
        >
          <template v-if="tab === 'users'">
            <article v-for="user in users" :key="user.id" class="media">
              <div class="media-left"><UserAvatar :user="user" :size="48" /></div>
              <div class="media-content">
                <div class="content">
                  <p>
                    <strong>{{ user.display_name }}</strong>
                    <span v-if="user.account_type === 'bot'" class="tag">Бот</span>
                    <br />
                    <small>
                      @{{ user.username }} ·
                      {{ user.role === 'admin' ? 'Администратор' : 'Участник' }} ·
                      {{ user.is_active ? 'активен' : 'отключён' }}
                    </small>
                  </p>
                </div>
              </div>
              <div class="media-right">
                <button class="button is-small" @click="editUser(user)">Редактировать</button>
              </div>
            </article>
          </template>
          <template v-else-if="tab === 'groups'">
            <article v-for="item in groups" :key="item.id" class="media settings-label-row">
              <div class="media-content">
                <ColorTag :color="item.color">{{ item.name }}</ColorTag>
              </div>
              <div class="media-right">
                <button class="button is-small" type="button" @click="startRename('groups', item)">
                  Редактировать
                </button>
              </div>
            </article>
          </template>
          <template v-else-if="tab === 'columns'">
            <article
              v-for="(item, index) in columns"
              :key="item.id"
              class="media settings-column-row"
            >
              <div class="media-content">
                <strong>{{ item.name }}</strong>
                <p class="help">
                  Создание карточек: {{ item.allow_card_creation ? 'разрешено' : 'запрещено' }}
                </p>
              </div>
              <div class="media-right">
                <div class="buttons are-small">
                  <button
                    class="button"
                    :disabled="index === 0"
                    :aria-label="`Поднять колонку ${item.name}`"
                    @click="moveColumn(index, -1)"
                  >
                    ↑
                  </button>
                  <button
                    class="button"
                    :disabled="index === columns.length - 1"
                    :aria-label="`Опустить колонку ${item.name}`"
                    @click="moveColumn(index, 1)"
                  >
                    ↓
                  </button>
                  <button class="button" type="button" @click="startRename('columns', item)">
                    Редактировать
                  </button>
                  <button
                    class="button is-danger"
                    @click="directoryApi.deleteColumn(item.id).then(load)"
                  >
                    Удалить
                  </button>
                </div>
              </div>
            </article>
          </template>
          <template v-else-if="tab === 'tags'">
            <article v-for="item in tags" :key="item.id" class="media settings-label-row">
              <div class="media-content">
                <ColorTag :color="item.color">{{ item.name }}</ColorTag>
              </div>
              <div class="media-right">
                <button class="button is-small" type="button" @click="startRename('tags', item)">
                  Редактировать
                </button>
              </div>
            </article>
          </template>
          <p
            v-if="
              (tab === 'users' && !users.length) ||
              (tab === 'groups' && !groups.length) ||
              (tab === 'columns' && !columns.length) ||
              (tab === 'tags' && !tags.length)
            "
            class="has-text-grey"
          >
            Записей пока нет.
          </p>
        </div>
        <BotSettings v-else-if="tab === 'bots'" />
        <ArchiveSettings v-else-if="tab === 'archive'" />
        <BackupSettings v-else />
        <UserDialog
          :open="userDialogOpen"
          :user="editingUser"
          :groups="groups"
          @close="userDialogOpen = false"
          @saved="load"
        />
        <BaseDialog :open="!!renaming" title="Редактировать" @close="cancelRename">
          <form v-if="renaming" id="directory-edit" @submit.prevent="saveRename">
            <div v-if="renameError" class="notification is-danger" role="alert">
              {{ renameError }}
            </div>
            <BaseField label="Новое название">
              <input
                ref="renameInput"
                v-model="renameName"
                aria-label="Новое название"
                class="input"
                required
                :disabled="renameBusy"
              />
            </BaseField>
            <BaseField v-if="renaming.kind !== 'columns'" label="Цвет">
              <input
                v-model="renameColor"
                aria-label="Цвет"
                class="input"
                type="color"
                :disabled="renameBusy"
              />
            </BaseField>
            <template v-else>
              <label class="checkbox"
                ><input
                  v-model="renameAllowCreation"
                  type="checkbox"
                  role="switch"
                  :aria-checked="renameAllowCreation"
                  :disabled="renameBusy"
                />
                Разрешать создание карточек</label
              >
              <p class="help">
                Действует для людей и MCP-агентов. Перемещение и восстановление существующих
                карточек разрешены.
              </p>
            </template>
          </form>
          <template #actions>
            <button
              class="button is-primary"
              type="submit"
              form="directory-edit"
              :disabled="renameBusy"
              :class="{ 'is-loading': renameBusy }"
            >
              Сохранить
            </button>
            <button class="button" type="button" :disabled="renameBusy" @click="cancelRename">
              Отмена
            </button>
          </template>
        </BaseDialog>
      </SettingsLayout>
    </div>
  </section>
</template>
