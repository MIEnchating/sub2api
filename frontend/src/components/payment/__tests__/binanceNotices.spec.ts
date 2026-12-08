import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import RateSettings from '../BinanceUIDRateSettings.vue'
import { bepusdtAPI } from '@/api/admin/bepusdt'
import { flushPromises } from '@vue/test-utils'
import { getDefaultSupportedTypes, getProviderConfigFields } from '../providerConfig'

vi.mock('@/api/admin/bepusdt', () => ({ bepusdtAPI: { get: vi.fn(), saveSettings: vi.fn(), saveRatePolicy: vi.fn(), syncRates: vi.fn() } }))

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

enableAutoUnmount(afterEach)
beforeEach(() => localStorage.clear())

describe('Binance UID provider form', () => {
  it('offers only the UID method and marks both API credentials as sensitive', () => {
    expect(getDefaultSupportedTypes('binance_pay')).toEqual(['binance_pay'])
    const fields = getProviderConfigFields('binance_pay', {})
    expect(fields.filter(f => f.sensitive).map(f => f.key)).toEqual(['apiKey', 'secretKey'])
    expect(fields.map(f => f.key)).toEqual(['orderTimeoutMinutes', 'currency', 'apiKey', 'secretKey', 'receiverId', 'receiveLink'])
  })
})

describe('Binance UID shared rate configuration', () => {
  it('loads the existing chain settings and saves the same API and policy endpoints', async () => {
    vi.mocked(bepusdtAPI.get).mockResolvedValue({ data: {
      settings: { rate_sync_coingecko_api_url: 'https://rates.example.invalid', rate_sync_interval: '600' },
      secret_configured: { rate_sync_coingecko_api_key: true }, rate_policies: [], wallets: [], rates: [], stats: {},
    } } as Awaited<ReturnType<typeof bepusdtAPI.get>>)
    const view = mount(RateSettings, { props: { userId: 41 }, global: {
      plugins: [createPinia()], stubs: { CryptoRateSettings: { template: '<button data-testid="rate-save" @click="$emit(\'save\', {crypto: \'USDT\', fiat: \'CNY\', source: \'manual\', fixed_rate: \'6.6\', adjustment: \'0\', trade_type: \'\'})">save</button>' } },
    } })
    const details = view.get('details')
    ;(details.element as HTMLDetailsElement).open = true
    await details.trigger('toggle'); await flushPromises()
    expect(view.get('#binance-rate-api').element).toHaveProperty('value', 'https://rates.example.invalid')
    await view.get('#binance-rate-api').setValue('https://new-rates.example.invalid')
    await view.get('button.btn-primary').trigger('click'); await flushPromises()
    expect(bepusdtAPI.saveSettings).toHaveBeenCalledWith(expect.objectContaining({ rate_sync_coingecko_api_url: 'https://new-rates.example.invalid', rate_sync_coingecko_api_key: '' }))
    await view.get('[data-testid="rate-save"]').trigger('click'); await flushPromises()
    expect(bepusdtAPI.saveRatePolicy).toHaveBeenCalledWith(expect.objectContaining({ crypto: 'USDT', fiat: 'CNY', source: 'manual', fixed_rate: '6.6' }))
  })
})
