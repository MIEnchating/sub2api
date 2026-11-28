import { afterEach, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import UsageDetailPopover from '../UsageDetailPopover.vue'

afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

it.each([{ left: 730, top: 8 }, { left: 10, top: 500 }])('positions the measured desktop panel at viewport edges ($left,$top)', async ({ left, top }) => {
  vi.stubGlobal('innerWidth', 768)
  vi.stubGlobal('innerHeight', 600)
  vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockReturnValue(new DOMRect(0, 0, 360, 460))
  const wrapper = mount(UsageDetailPopover, {
    props: { show: true, title: 'Details', anchor: new DOMRect(left, top, 20, 20) },
    slots: { default: '<p>Localized, long details</p>' },
    global: { stubs: { Teleport: true } },
  })
  try {
    await flushPromises()
    const panel = wrapper.get('[role="tooltip"]').element as HTMLElement
    const x = parseFloat(panel.style.left), y = parseFloat(panel.style.top)
    expect(x).toBeGreaterThanOrEqual(8)
    expect(x + 360).toBeLessThanOrEqual(760)
    expect(y).toBeGreaterThanOrEqual(8)
    expect(y + 460).toBeLessThanOrEqual(592)
    await wrapper.setProps({ anchor: new DOMRect(400, 290, 20, 20) })
    await flushPromises()
    expect(parseFloat((wrapper.get('[role="tooltip"]').element as HTMLElement).style.top)).toBe(70)
  } finally { wrapper.unmount() }
})
