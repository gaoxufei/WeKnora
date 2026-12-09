<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { MessagePlugin } from 'tdesign-vue-next'
import { deleteBrandingLogo, uploadBrandingLogo } from '@/api/system'
import { useBrandStore } from '@/stores/brand'

const MAX_LOGO_BYTES = 2 * 1024 * 1024
const ACCEPTED_TYPES = ['image/png', 'image/jpeg', 'image/webp', 'image/svg+xml']

const { t } = useI18n()
const brandStore = useBrandStore()

const inputRef = ref<HTMLInputElement | null>(null)
const uploading = ref(false)

function pick(): void {
  inputRef.value?.click()
}

async function onFileChange(event: Event): Promise<void> {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  // Reset so picking the same file twice still fires `change`.
  input.value = ''
  if (!file) return

  if (file.size > MAX_LOGO_BYTES) {
    MessagePlugin.error(t('system.globalSettings.branding.tooLarge'))
    return
  }
  // Some browsers report an empty type for SVG; let the server sniff those.
  if (file.type && !ACCEPTED_TYPES.includes(file.type)) {
    MessagePlugin.error(t('system.globalSettings.branding.invalidType'))
    return
  }

  uploading.value = true
  try {
    await uploadBrandingLogo(file)
    await brandStore.load(true)
    MessagePlugin.success(t('system.globalSettings.branding.uploadSuccess'))
  } catch (err: any) {
    MessagePlugin.error(err?.message || t('system.globalSettings.branding.uploadFailed'))
  } finally {
    uploading.value = false
  }
}

async function removeLogo(): Promise<void> {
  uploading.value = true
  try {
    await deleteBrandingLogo()
    await brandStore.load(true)
    MessagePlugin.success(t('system.globalSettings.branding.removeSuccess'))
  } catch (err: any) {
    MessagePlugin.error(err?.message || t('system.globalSettings.branding.removeFailed'))
  } finally {
    uploading.value = false
  }
}
</script>

<template>
  <div class="branding-logo-setting">
    <div class="branding-logo-info">
      <div class="branding-logo-label">
        <span>{{ t('system.globalSettings.branding.logoTitle') }}</span>
        <t-tag v-if="brandStore.hasLogo" theme="success" variant="light" size="small">
          {{ t('system.globalSettings.branding.customized') }}
        </t-tag>
      </div>
      <p class="desc">{{ t('system.globalSettings.branding.logoDescription') }}</p>
      <p class="branding-logo-hint">{{ t('system.globalSettings.branding.logoHint') }}</p>
    </div>

    <div class="branding-logo-control">
      <div class="branding-logo-preview">
        <img :src="brandStore.logoUrl" :alt="brandStore.appName">
      </div>
      <div class="branding-logo-actions">
        <input ref="inputRef" class="branding-logo-file" type="file"
          accept="image/png,image/jpeg,image/webp,image/svg+xml" @change="onFileChange">
        <t-button size="small" :loading="uploading" @click="pick">
          {{ brandStore.hasLogo
            ? t('system.globalSettings.branding.replace')
            : t('system.globalSettings.branding.upload') }}
        </t-button>
        <t-popconfirm v-if="brandStore.hasLogo" :content="t('system.globalSettings.branding.removeConfirm')"
          :confirm-btn="{ content: t('system.globalSettings.branding.remove'), theme: 'danger' }"
          :cancel-btn="t('system.globalSettings.confirm.cancelBtn')" placement="left" @confirm="removeLogo">
          <t-button size="small" variant="outline" theme="danger" :disabled="uploading">
            {{ t('system.globalSettings.branding.remove') }}
          </t-button>
        </t-popconfirm>
      </div>
    </div>
  </div>
</template>

<style scoped>
.branding-logo-setting {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 24px;
  padding: 16px 20px;
  border-top: 1px solid var(--td-component-stroke);
}

.branding-logo-info {
  min-width: 0;
  flex: 1;
}

.branding-logo-label {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 500;
  color: var(--td-text-color-primary);
}

.desc {
  margin: 4px 0 0;
  color: var(--td-text-color-secondary);
  font-size: 13px;
  line-height: 1.5;
}

.branding-logo-hint {
  margin: 4px 0 0;
  color: var(--td-text-color-placeholder);
  font-size: 12px;
  line-height: 1.5;
}

.branding-logo-control {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-shrink: 0;
}

.branding-logo-preview {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 120px;
  height: 44px;
  border: 1px dashed var(--td-component-stroke);
  border-radius: 6px;
  background: var(--td-bg-color-container);
  overflow: hidden;
}

.branding-logo-preview img {
  max-width: 100%;
  max-height: 100%;
  object-fit: contain;
}

.branding-logo-actions {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.branding-logo-file {
  display: none;
}
</style>
