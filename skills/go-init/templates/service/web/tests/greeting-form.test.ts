import { describe, it, expect } from 'vitest'
import { mountSuspended } from '@nuxt/test-utils/runtime'
import GreetingForm from '~/components/GreetingForm.vue'

describe('GreetingForm', () => {
  it('emits a trimmed, non-empty name on submit', async () => {
    const wrapper = await mountSuspended(GreetingForm)

    const input = wrapper.find('input')
    await input.setValue('  Ada  ')
    await wrapper.find('form').trigger('submit')

    expect(wrapper.emitted('submit')).toEqual([['Ada']])
  })

  it('does not emit for an empty name', async () => {
    const wrapper = await mountSuspended(GreetingForm)

    await wrapper.find('input').setValue('   ')
    await wrapper.find('form').trigger('submit')

    expect(wrapper.emitted('submit')).toBeUndefined()
  })
})
