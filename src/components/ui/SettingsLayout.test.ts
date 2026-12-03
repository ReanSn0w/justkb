import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import { ref } from 'vue'
import { expect, it, vi } from 'vitest'
import axe from 'axe-core'
import SettingsLayout from './SettingsLayout.vue'
vi.mock('@vueuse/core', () => ({ useMediaQuery: () => ref(true) }))
it('opens a mobile section through URL and returns to the section list', async () => {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/settings', component: { template: '<div />' } }],
  })
  await router.push('/settings?custom=keep')
  const w = mount(SettingsLayout, {
    attachTo: document.body,
    props: {
      labels: { users: 'Пользователи', columns: 'Колонки' },
      selected: 'users',
      title: 'Настройки системы',
    },
    slots: { default: '<p>Содержимое</p>' },
    global: { plugins: [router] },
  })
  expect(w.text()).not.toContain('Содержимое')
  await w
    .findAll('button')
    .find((b) => b.text().includes('Колонки'))!
    .trigger('click')
  await flushPromises()
  expect(router.currentRoute.value.query).toEqual({ custom: 'keep', tab: 'columns' })
  await w.setProps({ selected: 'columns' })
  expect(w.text()).toContain('Содержимое')
  expect(w.get('.settings-section-bar h2').text()).toBe('Колонки')
  expect(w.get('.settings-section-bar button').text()).toContain('Все разделы')
  expect(
    (await axe.run(w.element, { rules: { 'color-contrast': { enabled: false } } })).violations,
  ).toEqual([])
  await w.get('button').trigger('click')
  await flushPromises()
  expect(router.currentRoute.value.query).toEqual({ custom: 'keep' })
  expect(w.text()).not.toContain('Содержимое')
  w.unmount()
})
