import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { expect, it, vi } from 'vitest'
import ProfileView from './ProfileView.vue'
import { authApi } from '../api'

it('combines profile and security and preserves old security links', async () => {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/profile', component: ProfileView }],
  })
  await router.push('/profile?tab=security&custom=keep')
  const wrapper = mount(ProfileView, {
    global: { plugins: [createPinia(), router], stubs: { TokenSettings: true } },
  })
  await flushPromises()
  expect(router.currentRoute.value.query).toEqual({ tab: 'profile', custom: 'keep' })
  expect(wrapper.findAll('.settings-link').map((b) => b.text())).toEqual(['Профиль', 'API-токены'])
  expect(wrapper.find('#display-name').exists()).toBe(true)
  expect(wrapper.get('#profile-details-heading').text()).toBe('Имя и аватар')
  expect(wrapper.get('#profile-details-heading').element.closest('.box')).toBeNull()
  expect(
    wrapper.find('form[aria-labelledby="profile-details-heading"] #display-name').exists(),
  ).toBe(true)
  expect(wrapper.find('#current-password').exists()).toBe(true)
  expect(wrapper.find('.avatar-actions input[type=file]').exists()).toBe(true)
  expect(wrapper.findAll('.avatar-actions button').some((b) => b.text() === 'Загрузить')).toBe(true)
  const profile = vi.spyOn(authApi, 'profile')
  await wrapper.get('#new-password').setValue('short')
  await wrapper.get('form[aria-labelledby="password-heading"]').trigger('submit')
  expect(wrapper.text()).toContain('не менее 12 символов')
  expect(profile).not.toHaveBeenCalled()
  profile.mockRestore()
  wrapper.unmount()
})
