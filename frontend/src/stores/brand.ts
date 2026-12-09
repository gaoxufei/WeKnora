import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { getBranding } from '@/api/system'
import { DEFAULT_APP_NAME, setI18nAppName } from '@/i18n/appName'
import builtinLogo from '@/assets/img/weknora.png'

/** Fallback shown when the deployment has not configured brand.app_name. */
export { DEFAULT_APP_NAME }

/**
 * Deployment display name, loaded once at bootstrap from the public
 * /system/branding endpoint. Admins change it under Settings → System
 * settings → Branding; saving re-runs load(true) so the new name applies
 * without a reload.
 */
export const useBrandStore = defineStore('brand', () => {
  const appName = ref(DEFAULT_APP_NAME)
  const loaded = ref(false)
  const hasLogo = ref(false)
  const logoVersion = ref('')

  // Cache-busting query so a replaced logo shows immediately even though
  // the endpoint is public-cacheable.
  const logoUrl = computed(() =>
    hasLogo.value
      ? `/api/v1/system/branding/logo?v=${logoVersion.value || '0'}`
      : builtinLogo,
  )

  let inflight: Promise<void> | null = null

  function applyBranding(): void {
    const name = appName.value || DEFAULT_APP_NAME
    document.title = name
    setI18nAppName(name)
  }

  async function load(force = false): Promise<void> {
    if (loaded.value && !force) return
    if (inflight) return inflight
    inflight = (async () => {
      try {
        const response = await getBranding()
        const data = response?.data
        const name = data?.app_name?.trim()
        if (name) appName.value = name
        hasLogo.value = data?.has_logo === true
        logoVersion.value = data?.logo_version ?? ''
      } catch {
        // Bootstrap-time call (maybe offline): keep the previous/default name.
      } finally {
        loaded.value = true
        inflight = null
        applyBranding()
      }
    })()
    return inflight
  }

  return { appName, loaded, hasLogo, logoVersion, logoUrl, load, applyBranding }
})
