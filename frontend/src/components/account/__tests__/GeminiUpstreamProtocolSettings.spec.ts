import { mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { createI18n } from 'vue-i18n'
import { describe, expect, it } from 'vitest'
import Settings from '../GeminiUpstreamProtocolSettings.vue'
import { emptyGeminiProtocolURLs } from '@/utils/geminiUpstreamProtocol'
import en from '@/i18n/locales/en'

const i18n = () => createI18n({ legacy: false, locale: 'en', messages: { en } })
const render = (pinia = createPinia()) => mount(Settings, { props: { modelValue: 'gemini', urls: emptyGeminiProtocolURLs(), userId: 41 }, global: { plugins: [pinia, i18n()] } })
describe('Gemini upstream protocol controls', () => {
  it('offers native, three compatible protocols and adaptive endpoints', async () => {
    const w = render()
    expect(w.findAll('option').map(option => option.attributes('value'))).toEqual(['gemini', 'chat_completions', 'responses', 'anthropic', 'adaptive'])
    await w.get('select').setValue('adaptive')
    expect(w.emitted('update:modelValue')?.[0]).toEqual(['adaptive'])
    await w.setProps({ modelValue: 'adaptive' })
    expect(w.findAll('input')).toHaveLength(4)
    await w.findAll('input')[2].setValue('https://responses.example')
    expect(w.emitted('update:urls')?.[0]).toEqual([{ ...emptyGeminiProtocolURLs(), responses: 'https://responses.example' }])
    w.unmount()
  })
  it('keeps protocol controls available without announcement markup', () => {
    const page = render()
    expect(page.find('[data-testid="new-feature-badge"]').exists()).toBe(false)
    expect(page.findAll('option')).toHaveLength(5)
    page.unmount()
  })
})
