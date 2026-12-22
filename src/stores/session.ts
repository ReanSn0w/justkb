import { defineStore } from 'pinia'
import { ref } from 'vue'
import { authApi, setCsrfToken, type CardFilters, type User } from '../api'

export const useSessionStore = defineStore('session', () => {
  const user = ref<User | null>(null)
  const defaults = ref<CardFilters>({})
  const csrf = ref('')
  const ready = ref(false)
  async function restore() {
    try {
      const result = await authApi.me()
      defaults.value = result.board_filters ?? {}
      user.value = result.user
      csrf.value = result.csrf_token
      setCsrfToken(csrf.value)
    } catch {
      defaults.value = {}
      user.value = null
    } finally {
      ready.value = true
    }
  }
  async function login(_username: string, _password: string) {
    const result = await authApi.login(_username, _password)
    defaults.value = result.board_filters ?? {}
    user.value = result.user
    csrf.value = result.csrf_token
    setCsrfToken(csrf.value)
    ready.value = true
  }
  async function logout() {
    try {
      await authApi.logout()
    } finally {
      defaults.value = {}
      user.value = null
      csrf.value = ''
      setCsrfToken('')
    }
  }
  function setUser(value: User) {
    user.value = value
  }
  return { defaults, user, csrf, ready, restore, login, logout, setUser }
})
