import { beforeEach, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { ref } from 'vue'
import Pool from '../OAuthInitialProxyPool.vue'
import { useNewFeatureNoticeStore } from '@/stores/newFeatureNotices'
import { NEW_FEATURE_NOTICES } from '@/constants/newFeatureNotices'
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string, args?: { count?: number }) => args?.count === undefined ? key : `${key}:${args.count}`, locale: ref('zh') }) }))
beforeEach(() => { localStorage.clear(); setActivePinia(createPinia()) })
it('summarizes a large pool and links to IP management without proxy selection controls', async () => {
 const ids = Array.from({ length: 1000 }, (_, i) => i + 1)
 const w = mount(Pool, { props: { enabled: true, modelValue: ids, userId: 41 } })
 expect(w.get('[data-testid="oauth-pool-count"]').text()).toContain('1000')
 expect(w.get('[data-testid="manage-oauth-pool"]').attributes('href')).toBe('/admin/proxies#oauth')
 expect(w.findAll('input[type="checkbox"]')).toHaveLength(1)
 await w.get('[data-testid="auto-proxy-enabled"]').setValue(false)
 expect(w.emitted('update:enabled')?.[0]).toEqual([false])
 expect(w.emitted('update:modelValue')).toBeUndefined()
 w.unmount()
})
it('preserves configured IDs and links to centralized management while disabled or empty', async () => {
 const w = mount(Pool, { props: { enabled: true, modelValue: [9], userId: 41 } })
 expect(w.get('[data-testid="oauth-pool-count"]').text()).toContain('1')
 expect(w.emitted('update:modelValue')).toBeUndefined()
 expect(w.find('[data-testid="static-proxy-1"]').exists()).toBe(false)
 expect(w.find('[data-testid="new-feature-badge"]').exists()).toBe(false)
 await w.setProps({ modelValue: [] })
 expect(w.get('[role="alert"]').text()).toBe('autoConfig.oauthPool.empty')
 await w.setProps({ enabled: false })
 expect(w.find('[role="alert"]').exists()).toBe(false)
 expect(w.get('[data-testid="manage-oauth-pool"]').attributes('href')).toBe('/admin/proxies#oauth')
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
 await b.get('[data-testid="auto-proxy-enabled"]').setValue(true)
 expect(b.emitted('update:enabled')?.[0]).toEqual([true])
 await b.setProps({ enabled: true }); await flushPromises()
 expect(b.find('[data-testid="static-proxy-1"]').exists()).toBe(false)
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
