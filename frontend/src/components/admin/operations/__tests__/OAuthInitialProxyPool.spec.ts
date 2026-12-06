import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { ref } from 'vue'
import Pool from '../OAuthInitialProxyPool.vue'
import { useNewFeatureNoticeStore } from '@/stores/newFeatureNotices'
import { NEW_FEATURE_NOTICES } from '@/constants/newFeatureNotices'
const { getAllWithCount } = vi.hoisted(() => ({ getAllWithCount: vi.fn() }))
vi.mock('@/api/admin/proxies', () => ({ getAllWithCount }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key, locale: ref('zh') }) }))
beforeEach(() => { localStorage.clear(); setActivePinia(createPinia()); getAllWithCount.mockResolvedValue([
 { id: 1, initial_static_eligible: true, name: 'static', protocol: 'http', host: '203.0.113.10', port: 8080, status: 'active', fallback_mode: 'none', expires_at: null, account_count: 2, oauth_usage_today: 7 },
 { id: 2, name: 'direct fallback', protocol: 'http', status: 'active', fallback_mode: 'direct' },
 { id: 3, name: 'managed', protocol: 'http', status: 'active', fallback_mode: 'none', mihomo_node_id: 'node' },
 { id: 4, name: 'expired', protocol: 'http', status: 'active', fallback_mode: 'none', expires_at: '2000-01-01T00:00:00Z' }
]) })
afterEach(() => vi.clearAllMocks())
it('keeps saved unavailable IDs and emits selected pool changes without rewriting other config', async () => {
 const w = mount(Pool, { props: { enabled: true, modelValue: [9], userId: 41 } }); await flushPromises()
 expect(w.find('[data-testid="static-proxy-1"]').exists()).toBe(true)
 for (const id of [2, 3, 4]) expect(w.find(`[data-testid="static-proxy-${id}"]`).exists()).toBe(false)
 expect(w.text()).toContain('#9')
 await w.get('[data-testid="static-proxy-1"]').setValue(true)
 expect(w.emitted('update:modelValue')?.[0]).toEqual([[9, 1]])
 w.unmount()
})
it('preserves selections on load failure and retries without restoring retired notices', async () => {
 getAllWithCount.mockRejectedValueOnce(new Error('offline'))
 const store = useNewFeatureNoticeStore(), old = NEW_FEATURE_NOTICES.oauthInitialRPM, id = NEW_FEATURE_NOTICES.oauthInitialStaticProxy
 store.dismiss(41, old)
 const w = mount(Pool, { props: { enabled: true, modelValue: [9], userId: 41 } }); await flushPromises()
 expect(w.find('[role="alert"]').exists()).toBe(true); expect(w.emitted('update:modelValue')).toBeUndefined()
 expect(w.find('[data-testid="new-feature-badge"]').exists()).toBe(false)
 expect(w.text()).toContain('#9')
 await w.get('[role="alert"] button').trigger('click'); await flushPromises()
 expect(getAllWithCount).toHaveBeenCalledTimes(2)
 expect(w.find('[role="alert"]').exists()).toBe(false)
 expect(w.text()).toContain('#9')
 expect(w.emitted('update:modelValue')).toBeUndefined()
 await w.get('[data-testid="static-proxy-1"]').setValue(true)
 expect(w.emitted('update:modelValue')?.[0]).toEqual([[9, 1]])
 w.unmount(); setActivePinia(createPinia())
 expect(useNewFeatureNoticeStore().isDismissed(41, id)).toBe(false); expect(useNewFeatureNoticeStore().isDismissed(41, old)).toBe(true)
 expect(useNewFeatureNoticeStore().isDismissed(41, 'future-static-proxy-C')).toBe(false)
 expect(localStorage.getItem('sub2api:new-feature-notices:v1:41')).toBe(JSON.stringify([old]))
})

it('shows daily OAuth selections separately from account bindings, including zero and unavailable counts', async () => {
 getAllWithCount.mockResolvedValue([1, 2, 3].map(id => ({ id, name: `IP ${id}`, initial_static_eligible: true, protocol: 'http', status: 'active', fallback_mode: 'none', account_count: 9, oauth_usage_today: id === 1 ? 7 : id === 2 ? 0 : undefined })))
 const w = mount(Pool, { props: { enabled: true, modelValue: [], userId: 41 } }); await flushPromises()
 expect(w.findAll('th').map(th => th.text())).toContain('autoConfig.staticProxy.todayCount')
 expect(w.get('[data-testid="oauth-usage-1"]').text()).toBe('7')
 expect(w.get('[data-testid="oauth-usage-2"]').text()).toBe('0')
 expect(w.get('[data-testid="oauth-usage-3"]').text()).toBe('—')
 const store = useNewFeatureNoticeStore()
 store.dismiss(41, NEW_FEATURE_NOTICES.oauthInitialStaticProxy)
 await flushPromises()
 expect(w.find('[data-testid="new-feature-badge"]').exists()).toBe(false)
 expect(w.get('[data-testid="oauth-usage-1"]').element.previousElementSibling?.textContent).toBe('9')
 expect(w.get('[data-testid="oauth-usage-1"]').text()).toBe('7')
 expect(store.isDismissed(41, NEW_FEATURE_NOTICES.oauthDailyProxyUsage)).toBe(false)
 w.unmount()
})

it('keeps retired notices hidden across entries and remounts without changing per-user preferences', async () => {
 const store = useNewFeatureNoticeStore(), id = NEW_FEATURE_NOTICES.oauthDailyProxyUsage
 store.dismiss(41, NEW_FEATURE_NOTICES.oauthInitialStaticProxy)
 store.dismiss(41, id)
 const storageKey = 'sub2api:new-feature-notices:v1:41', saved = localStorage.getItem(storageKey)
 const a = mount(Pool, { props: { enabled: false, userId: 41 } })
 const b = mount(Pool, { props: { enabled: false, userId: 42 } })
 await flushPromises()
 expect(a.find('[data-testid="new-feature-badge"]').exists()).toBe(false)
 expect(b.find('[data-testid="new-feature-badge"]').exists()).toBe(false)
 expect(getAllWithCount).not.toHaveBeenCalled()
 await b.get('[data-testid="auto-proxy-enabled"]').setValue(true)
 expect(b.emitted('update:enabled')?.[0]).toEqual([true])
 await b.setProps({ enabled: true }); await flushPromises()
 expect(b.find('[data-testid="static-proxy-1"]').exists()).toBe(true)
 a.unmount(); b.unmount(); setActivePinia(createPinia())
 expect(useNewFeatureNoticeStore().isDismissed(41, id)).toBe(true)
 expect(useNewFeatureNoticeStore().isDismissed(41, NEW_FEATURE_NOTICES.oauthInitialStaticProxy)).toBe(true)
 expect(useNewFeatureNoticeStore().isDismissed(41, 'future-daily-proxy-C')).toBe(false)
 expect(useNewFeatureNoticeStore().isDismissed(42, id)).toBe(false)
 const reopened = mount(Pool, { props: { enabled: false, userId: 41 } })
 expect(reopened.find('[data-testid="new-feature-badge"]').exists()).toBe(false)
 expect(localStorage.getItem(storageKey)).toBe(saved)
 expect(localStorage.getItem('sub2api:new-feature-notices:v1:42')).toBeNull()
 reopened.unmount()
})
