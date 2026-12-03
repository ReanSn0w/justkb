import { mount, flushPromises } from '@vue/test-utils'
import { afterEach, expect, it, vi } from 'vitest'
import axe from 'axe-core'
import UserDialog from './UserDialog.vue'
import { directoryApi, type User } from '../../api'
const user: User = {
  id: 'u1',
  username: 'alex',
  display_name: 'Alex',
  email: '',
  role: 'member',
  is_active: true,
  account_type: 'human',
  group_ids: [],
  created_at: '',
  updated_at: '',
}
afterEach(() => {
  vi.restoreAllMocks()
  document.body.replaceChildren()
})
async function setup(edit: User | null = null) {
  const w = mount(UserDialog, {
    attachTo: document.body,
    props: { open: false, user: edit, groups: [] },
  })
  await w.setProps({ open: true })
  return w
}
it('retains the created user after a partial failure and does not create duplicates', async () => {
  const create = vi.spyOn(directoryApi, 'createUser').mockResolvedValue(user)
  vi.spyOn(directoryApi, 'updateUser').mockResolvedValue(user)
  const groups = vi
    .spyOn(directoryApi, 'setUserGroups')
    .mockRejectedValueOnce(new Error('offline'))
    .mockResolvedValue(user)
  const w = await setup()
  await w.get('#user-login').setValue('alex')
  await w.get('#user-display-name').setValue('Alex')
  await w.get('#user-password-value').setValue('synthetic-password')
  await w.get('#user-password-confirm').setValue('synthetic-password')
  expect(
    (await axe.run(w.element, { rules: { 'color-contrast': { enabled: false } } })).violations,
  ).toEqual([])
  await w.get('#user-details').trigger('submit')
  await flushPromises()
  expect(w.get('[role="alert"]').text()).toContain('Часть изменений сохранена')
  expect(w.get<HTMLInputElement>('#user-password-value').element.value).toBe('')
  await w.get('#user-details').trigger('submit')
  await flushPromises()
  expect(create).toHaveBeenCalledTimes(1)
  expect(groups).toHaveBeenCalledTimes(2)
  expect(w.emitted('close')).toHaveLength(1)
  w.unmount()
})
it('saves role and active status without resetting a password, validates a separate password change', async () => {
  const update = vi.spyOn(directoryApi, 'updateUser').mockResolvedValue(user)
  vi.spyOn(directoryApi, 'setUserGroups').mockResolvedValue(user)
  const password = vi.spyOn(directoryApi, 'setUserPassword').mockResolvedValue(undefined)
  const w = await setup(user)
  await w.get('#user-role').setValue('admin')
  await w.get('input[type=checkbox]').setValue(false)
  await w.get('#user-details').trigger('submit')
  await flushPromises()
  expect(update).toHaveBeenCalledWith(
    'u1',
    expect.objectContaining({ role: 'admin', is_active: false }),
  )
  expect(password).not.toHaveBeenCalled()
  await w.get('#user-password-value').setValue('synthetic-password')
  await w.get('#user-password-confirm').setValue('different-password')
  await w.get('#user-password').trigger('submit')
  expect(password).not.toHaveBeenCalled()
  expect(w.text()).toContain('Пароли не совпадают')
  await w.get('#user-password-confirm').setValue('synthetic-password')
  await w.get('#user-password').trigger('submit')
  await flushPromises()
  expect(password).toHaveBeenCalledWith('u1', 'synthetic-password')
  expect(w.get<HTMLInputElement>('#user-password-value').element.value).toBe('')
  w.unmount()
})
