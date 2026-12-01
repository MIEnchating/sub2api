import { mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { createI18n } from 'vue-i18n'
import { describe, expect, it } from 'vitest'
import NewFeatureBadge from '@/components/common/NewFeatureBadge.vue'
import { NEW_FEATURE_NOTICES } from '@/constants/newFeatureNotices'
import type { ChannelModelPricing } from '@/api/admin/channels'
import en from '@/i18n/locales/en/admin/overview'
import zh from '@/i18n/locales/zh/admin/overview'
import DeepseekToolPricingFields from '../DeepseekToolPricingFields.vue'
import { deepseekTools, setDeepseekToolPrice, splitDeepseekToolPrices } from '../deepseekToolPricing'

describe('DeepseekToolPricingFields', () => {
  it.each(deepseekTools)('converts list units, preserves free pricing and clears $id', tool => {
    const price = (amount: number | null) => setDeepseekToolPrice({}, tool, amount)[tool.id]
    expect(price(tool.usd)?.per_request_price).toBe(tool.usd / tool.units)
    expect(price(0)?.per_request_price).toBe(0)
    expect(setDeepseekToolPrice({ [tool.id]: price(0) }, tool, null)).toEqual({})
  })

  it.each([null, 41, 42])('keeps pricing editable without retired notices (user=%s)', async noticeUserId => {
    const key = 'sub2api:new-feature-notices:v1:41'
    const mountPricing = (pinia = createPinia()) => mount(DeepseekToolPricingFields, {
      props: { modelValue: {}, genericPricing: [], noticeUserId },
      global: { plugins: [pinia, createI18n({ legacy: false, locale: 'en', messages: { en: { admin: en } } })] },
    })
    const saved = JSON.stringify([NEW_FEATURE_NOTICES.deepSeekSearch])
    localStorage.setItem(key, saved)
    const pinia = createPinia()
    const create = mountPricing(pinia)
    const edit = mountPricing(pinia)
    const reloaded = mountPricing()
    try {
      // This fork retired announcement badges; upstream pricing stays usable.
      for (const wrapper of [create, edit, reloaded]) {
        expect(wrapper.find('button').exists()).toBe(false)
        expect(wrapper.findAll('input')).toHaveLength(deepseekTools.length)
        expect(wrapper.get('h4').text()).toBe('DeepSeek tool prices')
        if (noticeUserId != null) {
          expect(wrapper.getComponent(NewFeatureBadge).props('noticeId')).toBe(NEW_FEATURE_NOTICES.deepSeekToolPricing)
        }
      }
      const search = create.get('input[name="deepseek-tools-search"]')
      await search.setValue('0.75')
      const priced = create.emitted('update:modelValue')?.at(-1)?.[0]
      expect(priced).toEqual({ search: expect.objectContaining({
        platform: 'deepseek', models: ['deepseek-tools-search'], billing_mode: 'per_request', per_request_price: 0.00075,
      }) })
      await create.setProps({ modelValue: priced })
      await search.setValue('0')
      const free = create.emitted('update:modelValue')?.at(-1)?.[0]
      expect(free).toEqual({ search: expect.objectContaining({ per_request_price: 0 }) })
      await create.setProps({ modelValue: free })
      await search.setValue('')
      expect(create.emitted('update:modelValue')?.at(-1)).toEqual([{}])
      expect(edit.emitted('update:modelValue')).toBeUndefined()
      expect(reloaded.emitted('update:modelValue')).toBeUndefined()
      expect(localStorage.getItem(key)).toBe(saved)
    } finally {
      for (const wrapper of [create, edit, reloaded]) wrapper.unmount()
      localStorage.removeItem(key)
    }
  })

  it.each(['en', 'zh'] as const)('shows both official price lists and identifies existing pricing rules (%s)', locale => {
    const wildcard: ChannelModelPricing = {
      platform: 'deepseek', models: ['DEEPSEEK-TOOLS-T*'], billing_mode: 'per_request', per_request_price: 0.25,
      input_price: null, output_price: null, image_input_price: null, image_output_price: null,
      cache_write_price: null, cache_read_price: null, intervals: [], time_pricing: null,
    }
    const tokenWildcard: ChannelModelPricing = { ...wildcard, models: ['deepseek-*'], billing_mode: 'token', per_request_price: null }
    const { tools, generic } = splitDeepseekToolPrices('deepseek', [wildcard, tokenWildcard])
    expect(tools).toEqual({})
    expect(generic).toEqual([wildcard, tokenWildcard])
    const wrapper = mount(DeepseekToolPricingFields, {
      props: { modelValue: tools, genericPricing: generic },
      global: { plugins: [createI18n({ legacy: false, locale, messages: { en: { admin: en }, zh: { admin: zh } } })] },
    })
    const refs = ['USD 0.75 / CNY 5', 'USD 0.75 / CNY 5', 'USD 0.225 / CNY 1.5', 'USD 0.45 / CNY 3', 'USD 0.116 / CNY 0.78']
    const inputs = wrapper.findAll<HTMLInputElement>('input')
    expect(inputs).toHaveLength(5)
    for (const [i, input] of inputs.entries()) {
      const hint = wrapper.get(`[id="${input.attributes('aria-describedby')}"]`).text()
      expect(hint).toContain(refs[i])
      expect(input.element.disabled).toBe(i === 3)
      if (i === 3) expect(hint).toContain(wildcard.models[0])
    }
    expect(wrapper.get('h4').text()).toBe(locale === 'en' ? 'DeepSeek tool prices' : 'DeepSeek 工具价格')
    wrapper.unmount()
  })
})
