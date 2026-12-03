import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import { expect, it } from 'vitest'
import SidePanel from './SidePanel.vue'
it('focuses the inspector and restores its trigger after Escape', async () => {
  const trigger = document.createElement('button')
  document.body.append(trigger)
  trigger.focus()
  const w = mount(SidePanel, { attachTo: document.body, props: { open: false, title: 'Фильтры' } })
  await w.setProps({ open: true })
  await nextTick()
  expect(document.activeElement).toBe(w.get('aside').element)
  await w.get('aside').trigger('keydown', { key: 'Escape' })
  expect(w.emitted('close')).toHaveLength(1)
  await w.setProps({ open: false })
  expect(document.activeElement).toBe(trigger)
  w.unmount()
  trigger.remove()
})
