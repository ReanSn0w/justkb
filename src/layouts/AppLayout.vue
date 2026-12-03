<script setup lang="ts">
import { computed, ref, watch, onBeforeUnmount } from 'vue'
import { onClickOutside } from '@vueuse/core'
import { useSessionStore } from '../stores/session'
import { useRoute, useRouter } from 'vue-router'
import UserAvatar from '../components/user/UserAvatar.vue'
import SidePanel from '../components/ui/SidePanel.vue'
import { usePanelStore } from '../stores/panels'
import { systemName } from '../system'
const session = useSessionStore()
const router = useRouter()
const route = useRoute()
const panels = usePanelStore()
const menuOpen = computed({
  get: () => panels.side === 'navigation',
  set: (value) => {
    if (value !== menuOpen.value) panels.toggle('navigation')
  },
})
watch(
  () => route.name,
  (value) => {
    panels.page = String(value || '')
  },
  { immediate: true },
)
const oldOverflow = document.documentElement.style.overflow
watch(
  () => panels.blocked,
  (blocked) => {
    document.documentElement.style.overflow = blocked ? 'hidden' : oldOverflow
  },
)
onBeforeUnmount(() => {
  document.documentElement.style.overflow = oldOverflow
})
const userMenuOpen = ref(false)
const userMenu = ref<HTMLElement | null>(null)
const routeName = computed(() => String(route.name || ''))
const archiveActive = computed(
  () =>
    routeName.value === 'archive' ||
    (typeof route.query.return_to === 'string' &&
      /^\/archive(?:[?#]|$)/.test(route.query.return_to)),
)
const boardActive = computed(
  () => !archiveActive.value && ['board', 'card', 'card-edit'].includes(routeName.value),
)
const projectsActive = computed(
  () =>
    !archiveActive.value &&
    ['projects', 'project', 'project-edit', 'project-create'].includes(routeName.value),
)
onClickOutside(userMenu, () => (userMenuOpen.value = false))
function closeMenus() {
  menuOpen.value = false
  userMenuOpen.value = false
}
function toggleMobileMenu() {
  menuOpen.value = !menuOpen.value
  userMenuOpen.value = false
}
function toggleInspector() {
  panels.toggle('inspector')
  userMenuOpen.value = false
}
async function logout() {
  closeMenus()
  await session.logout()
  await router.push('/login')
}
</script>
<template>
  <a class="is-sr-only" href="#main-content">К основному содержимому</a>
  <nav class="navbar" aria-label="Основная навигация">
    <div class="navbar-brand">
      <button
        class="button mobile-nav-toggle"
        aria-label="Открыть меню"
        :aria-expanded="menuOpen"
        @click="toggleMobileMenu"
      >
        <svg
          class="button-icon"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
          stroke-linecap="round"
          aria-hidden="true"
          focusable="false"
        >
          <path d="M4 6h16M4 12h16M4 18h16" />
        </svg>
      </button>
      <RouterLink class="navbar-item title is-4 mb-0 has-text-primary" to="/" @click="closeMenus">
        {{ systemName }}
      </RouterLink>
    </div>
    <div class="navbar-menu">
      <div class="navbar-start">
        <RouterLink
          :class="['navbar-item', 'is-tab', { 'is-active': boardActive }]"
          :aria-current="boardActive ? 'page' : undefined"
          to="/"
          @click="closeMenus"
          >Доска</RouterLink
        >
        <RouterLink
          :class="['navbar-item', 'is-tab', { 'is-active': projectsActive }]"
          :aria-current="projectsActive ? 'page' : undefined"
          to="/projects"
          @click="closeMenus"
          >Проекты</RouterLink
        >
        <RouterLink
          :class="['navbar-item', 'is-tab', { 'is-active': archiveActive }]"
          :aria-current="archiveActive ? 'page' : undefined"
          to="/archive"
          @click="closeMenus"
          >Архив</RouterLink
        >
      </div>
      <div class="navbar-end">
        <div
          ref="userMenu"
          :class="['navbar-item', 'has-dropdown', { 'is-active': userMenuOpen }]"
          @keydown.esc="userMenuOpen = false"
        >
          <a
            class="navbar-link"
            role="button"
            tabindex="0"
            aria-haspopup="true"
            :aria-expanded="userMenuOpen"
            @click="userMenuOpen = !userMenuOpen"
            @keydown.enter.prevent="userMenuOpen = !userMenuOpen"
            @keydown.space.prevent="userMenuOpen = !userMenuOpen"
          >
            <UserAvatar :user="session.user" :size="32" />
            <span class="ml-2">{{ session.user?.display_name }}</span>
          </a>
          <div class="navbar-dropdown is-right">
            <RouterLink class="navbar-item" to="/profile" @click="closeMenus">
              Настройки профиля
            </RouterLink>
            <RouterLink
              v-if="session.user?.role === 'admin'"
              class="navbar-item"
              to="/settings"
              @click="closeMenus"
            >
              Настройки системы
            </RouterLink>
            <hr class="navbar-divider" />
            <div class="navbar-item">
              <button class="button is-fullwidth" @click="logout">Выйти</button>
            </div>
          </div>
        </div>
      </div>
    </div>
    <button
      v-if="panels.available"
      class="button inspector-toggle"
      :aria-label="panels.activeFilters ? 'Фильтры — включены' : 'Фильтры'"
      :aria-expanded="panels.side === 'inspector'"
      @click="toggleInspector"
    >
      Фильтры<span v-if="panels.activeFilters" class="filter-dot" aria-hidden="true">●</span>
    </button>
  </nav>
  <div
    class="app-workspace"
    :class="{
      'inspector-open': panels.side === 'inspector',
      'navigation-open': menuOpen,
      'mobile-blocked': panels.blocked,
    }"
  >
    <SidePanel
      v-if="panels.mobile"
      class="navigation-panel"
      :open="menuOpen"
      title="Навигация"
      @close="panels.close"
    >
      <nav class="mobile-navigation" aria-label="Разделы приложения">
        <RouterLink to="/" @click="panels.close">Доска</RouterLink>
        <RouterLink to="/projects" @click="panels.close">Проекты</RouterLink>
        <RouterLink to="/archive" @click="panels.close">Архив</RouterLink>
        <RouterLink to="/profile" @click="panels.close">Настройки профиля</RouterLink>
        <RouterLink v-if="session.user?.role === 'admin'" to="/settings" @click="panels.close"
          >Настройки системы</RouterLink
        >
        <button class="button" @click="logout">Выйти</button>
      </nav>
    </SidePanel>
    <main
      id="main-content"
      tabindex="-1"
      :inert="panels.blocked"
      :aria-hidden="panels.blocked || undefined"
    >
      <RouterView v-slot="{ Component, route: pageRoute }"
        ><component
          :is="Component"
          :key="`${String(pageRoute.name).replace(/-edit$/, '')}:${pageRoute.params.id || ''}`"
      /></RouterView>
    </main>
    <div
      v-if="panels.blocked"
      class="interaction-shield"
      aria-hidden="true"
      @touchmove.prevent
      @wheel.prevent
    ></div>
    <SidePanel
      class="inspector-panel"
      :open="panels.available && panels.side === 'inspector'"
      title="Фильтры"
      @close="panels.close"
      ><div id="inspector-content"></div
    ></SidePanel>
  </div>
</template>
