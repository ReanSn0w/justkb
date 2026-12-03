import { mount, flushPromises } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { expect, it, vi } from 'vitest'
import ProjectCreateView from './ProjectCreateView.vue'
import { epicsApi } from '../api'
const push = vi.hoisted(() => vi.fn())
vi.mock('vue-router', () => ({ useRouter: () => ({ push }) }))
it('uploads selected files and retries only the remaining queue without recreating the project', async () => {
  const create = vi
    .spyOn(epicsApi, 'create')
    .mockResolvedValue({ id: 'project-1' } as Awaited<ReturnType<typeof epicsApi.create>>)
  const upload = vi
    .spyOn(epicsApi, 'upload')
    .mockResolvedValueOnce({ id: 'file-1' } as Awaited<ReturnType<typeof epicsApi.upload>>)
    .mockRejectedValueOnce(new Error('offline'))
    .mockResolvedValueOnce({ id: 'file-2' } as Awaited<ReturnType<typeof epicsApi.upload>>)
  const w = mount(ProjectCreateView, { global: { plugins: [createPinia()] } })
  const first = new File(['first'], 'first.txt'),
    second = new File(['second'], 'second.txt')
  await w.get('#project-name').setValue('Project')
  Object.defineProperty(w.get('input[type=file]').element, 'files', {
    value: [first, second],
    configurable: true,
  })
  await w.get('input[type=file]').trigger('change')
  expect(upload).not.toHaveBeenCalled()
  await w.get('form').trigger('submit')
  await flushPromises()
  expect(w.text()).toContain('Проект создан, но не все файлы загружены')
  expect(w.findAll('.project-pending-files li')).toHaveLength(1)
  expect(push).not.toHaveBeenCalled()
  await w.get('form').trigger('submit')
  await flushPromises()
  expect(create).toHaveBeenCalledTimes(1)
  expect(upload.mock.calls.map((call) => call[1].name)).toEqual([
    'first.txt',
    'second.txt',
    'second.txt',
  ])
  expect(push).toHaveBeenCalledWith('/projects/project-1')
  w.unmount()
  vi.restoreAllMocks()
})
