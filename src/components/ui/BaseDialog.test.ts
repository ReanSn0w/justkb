import { mount, flushPromises } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import BaseDialog from './BaseDialog.vue'

describe('BaseDialog', () => {
  it('renders outside ancestor stacking contexts and restores focus on close', async () => {
    const host = document.createElement('div')
    host.style.transform = 'translateX(0)'
    const trigger = document.createElement('button')
    document.body.append(trigger, host)
    trigger.focus()
    const wrapper = mount(BaseDialog, {
      attachTo: host,
      props: { open: false, title: 'Диалог' },
      global: { stubs: { Teleport: false } },
    })
    await wrapper.setProps({ open: true })
    await flushPromises()
    const modal = document.body.querySelector('.modal')!
    expect(modal.parentElement).toBe(document.body)
    expect(host.querySelector('.modal')).toBeNull()
    expect(modal.contains(document.activeElement)).toBe(true)
    await wrapper.setProps({ open: false })
    expect(document.activeElement).toBe(trigger)
    expect(document.body.querySelector('.modal')).toBeNull()
    wrapper.unmount()
    host.remove()
    trigger.remove()
  })

  it('groups action buttons with consistent spacing', () => {
    const wrapper = mount(BaseDialog, {
      props: { open: true, title: 'Диалог' },
      slots: {
        actions: '<button>Сохранить</button><button>Отмена</button>',
      },
    })

    const actions = wrapper.get('.modal-card-foot > .buttons')
    expect(actions.classes()).toContain('mb-0')
    expect(actions.findAll('button')).toHaveLength(2)
  })
})
