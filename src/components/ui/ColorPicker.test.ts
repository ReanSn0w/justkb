import { mount } from '@vue/test-utils'
import { expect, it } from 'vitest'
import axe from 'axe-core'
import ColorPicker from './ColorPicker.vue'

it('keeps legacy HEX until explicit choice; Escape restores focus without a change', async () => {
  const w = mount(ColorPicker, { props: { modelValue: '#123456' }, attachTo: document.body })
  await w.get('button').trigger('click')
  expect(w.findAll('[role=option]')).toHaveLength(15)
  expect(w.emitted('update:modelValue')).toBeUndefined()
  await w.get('[role=listbox]').trigger('keydown', { key: 'ArrowRight' })
  expect(document.activeElement?.getAttribute('aria-label')).toBe('Сапфир')
  await w.get('[role=listbox]').trigger('keydown', { key: 'Escape' })
  expect(w.emitted('update:modelValue')).toBeUndefined()
  expect(document.activeElement).toBe(w.get('button').element)
  await w.get('button').trigger('click')
  await w.get('[aria-label="Изумруд"]').trigger('click')
  expect(w.emitted('update:modelValue')).toEqual([['#267047']])
  expect(w.find('[role=listbox]').exists()).toBe(false)
  w.unmount()
})
it('exposes named, selected, keyboard accessible choices', async () => {
  const w = mount(ColorPicker, { props: { modelValue: '#275da8' }, attachTo: document.body })
  await w.get('button').trigger('click')
  expect(w.findAll('[role=option]')).toHaveLength(14)
  expect(w.get('[aria-selected=true]').attributes('aria-label')).toBe('Сапфир')
  const result = await axe.run(w.element, { rules: { 'color-contrast': { enabled: false } } })
  expect(result.violations.filter((v) => ['serious', 'critical'].includes(v.impact || ''))).toEqual(
    [],
  )
  w.unmount()
})
