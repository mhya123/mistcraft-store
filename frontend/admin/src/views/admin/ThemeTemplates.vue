<script setup lang="ts">
import { computed, defineAsyncComponent, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { Component } from 'vue'
import { Check, Settings2, Sparkles } from 'lucide-vue-next'
import { adminAPI } from '@/api/admin'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { normalizeTemplateId, hasTemplateConfiguration, type TemplateEntry, type TemplateText } from '../../../../user/src/templates/catalog'
import { templateCatalog } from '../../../../user/src/templates/directory'

const { t, locale } = useI18n()
const templates = [...templateCatalog.values()]
const selection = ref('classic')
const activeId = ref('classic')
const saving = ref(false)
const loading = ref(true)
const error = ref('')
const notice = ref('')
const siteSettings = ref<Record<string, unknown>>({})
const configOpen = ref(false)
const currentTemplate = computed(() => normalizeTemplateId(templateCatalog, selection.value))
const entries = computed(() => templates.map((template) => ({
  template,
  isActive: template.id === activeId.value,
  isSelected: template.id === currentTemplate.value,
  hasConfiguration: hasTemplateConfiguration(template) && !!configurationComponent(template),
  preview: template.preview.image ? previewImages[previewPath(template)] : undefined,
})))

const configModules = import.meta.glob<Component>('../../../../user/src/templates/*/admin/**/*.vue', { import: 'default' })
const configComponents = new Map<string, Component>()
const previewImages = import.meta.glob<string>('../../../../user/src/templates/*/preview/*', {
  eager: true,
  import: 'default',
  query: '?url',
})

function previewPath(template: TemplateEntry) {
  return `../../../../user/src/templates/${template.id}/${template.preview.image}`
}

function localized(value: TemplateText) {
  if (typeof value === 'string') return value
  return value[locale.value as keyof typeof value] || value['zh-CN']
}

function configurationComponent(template: TemplateEntry) {
  if (!hasTemplateConfiguration(template)) return undefined
  const existing = configComponents.get(template.id)
  if (existing) return existing
  const path = `../../../../user/src/templates/${template.id}/${template.adminConfig}`
  const loader = configModules[path]
  if (!loader) return undefined
  const component = defineAsyncComponent(loader)
  configComponents.set(template.id, component)
  return component
}

const selectedConfigComponent = computed(() => {
  const entry = templateCatalog.get(currentTemplate.value)
  return entry ? configurationComponent(entry) : undefined
})

async function loadSettings() {
  loading.value = true
  error.value = ''
  try {
    const response = await adminAPI.getSettings({ key: 'site_config' })
    siteSettings.value = response.data?.data && typeof response.data.data === 'object'
      ? { ...response.data.data }
      : {}
    selection.value = normalizeTemplateId(templateCatalog, siteSettings.value.storefront_template)
    activeId.value = selection.value
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : t('admin.themes.loadFailed')
  } finally {
    loading.value = false
  }
}

async function saveSelection() {
  if (saving.value) return
  saving.value = true
  error.value = ''
  notice.value = ''
  try {
    const response = await adminAPI.updateSettings({
      key: 'site_config',
      value: { ...siteSettings.value, storefront_template: currentTemplate.value },
    })
    siteSettings.value = response.data?.data && typeof response.data.data === 'object'
      ? { ...response.data.data }
      : { ...siteSettings.value, storefront_template: currentTemplate.value }
    selection.value = normalizeTemplateId(templateCatalog, siteSettings.value.storefront_template)
    activeId.value = selection.value
    notice.value = t('admin.themes.saveSuccess')
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : t('admin.themes.saveFailed')
  } finally {
    saving.value = false
  }
}

function openConfiguration(template: TemplateEntry) {
  if (!hasTemplateConfiguration(template)) return
  selection.value = template.id
  configOpen.value = true
}

onMounted(loadSettings)
</script>

<template>
  <div class="mx-auto w-full max-w-7xl space-y-6">
    <header class="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
      <div>
        <h1 class="text-2xl font-semibold tracking-tight">{{ t('admin.themes.title') }}</h1>
        <p class="mt-2 max-w-2xl text-sm text-muted-foreground">{{ t('admin.themes.subtitle') }}</p>
      </div>
      <Button :disabled="loading || saving" @click="saveSelection">
        <Check class="h-4 w-4" />
        {{ saving ? t('admin.themes.saving') : t('admin.themes.save') }}
      </Button>
    </header>

    <div v-if="error" role="alert" class="rounded-lg border border-destructive/30 bg-destructive/5 px-4 py-3 text-sm text-destructive">
      {{ error }}
    </div>
    <div v-else-if="notice" role="status" class="rounded-lg border border-primary/30 bg-primary/5 px-4 py-3 text-sm text-primary">
      {{ notice }}
    </div>

    <div v-if="loading" class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
      <div v-for="index in 3" :key="index" class="h-64 animate-pulse rounded-xl bg-muted" />
    </div>
    <div v-else class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
      <Card
        v-for="entry in entries"
        :key="entry.template.id"
        class="overflow-hidden transition-colors"
        :class="entry.isSelected ? 'border-primary ring-1 ring-primary/20' : ''"
      >
        <button
          type="button"
          class="block w-full text-left focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-primary"
          :aria-pressed="entry.isSelected"
          @click="selection = entry.template.id"
        >
          <div class="relative flex h-36 items-center justify-center overflow-hidden bg-muted/60">
            <img v-if="entry.preview" :src="entry.preview" :alt="localized(entry.template.name)" class="h-full w-full object-cover" />
            <Sparkles v-else class="h-10 w-10 text-muted-foreground/45" />
            <span
              v-if="entry.isActive"
              class="absolute right-3 top-3 inline-flex items-center gap-1 rounded-full bg-primary px-2.5 py-1 text-xs font-medium text-primary-foreground"
            >
              <Check class="h-3.5 w-3.5" />
              {{ t('admin.themes.active') }}
            </span>
          </div>
          <div class="space-y-2 p-4">
            <div class="flex items-start justify-between gap-3">
              <div>
                <h2 class="font-semibold">{{ localized(entry.template.name) }}</h2>
                <p class="mt-1 text-xs text-muted-foreground">
                  {{ t('admin.themes.version', { version: entry.template.version }) }}
                  <span class="mx-1">·</span>
                  {{ t('admin.themes.author', { author: entry.template.author }) }}
                </p>
              </div>
              <span class="rounded-md bg-muted px-2 py-1 font-mono text-[11px] text-muted-foreground">{{ entry.template.id }}</span>
            </div>
            <p class="min-h-10 text-sm leading-5 text-muted-foreground">{{ localized(entry.template.preview.description) }}</p>
          </div>
        </button>
        <div v-if="entry.hasConfiguration" class="border-t border-border px-4 py-3">
          <Button
            variant="outline"
            size="sm"
            :disabled="!configurationComponent(entry.template)"
            @click="openConfiguration(entry.template)"
          >
            <Settings2 class="h-4 w-4" />
            {{ t('admin.themes.configure') }}
          </Button>
        </div>
      </Card>
    </div>

    <Dialog v-model:open="configOpen">
      <DialogContent class="max-h-[85vh] overflow-y-auto sm:max-w-3xl">
        <DialogHeader>
          <DialogTitle>{{ t('admin.themes.configure') }} · {{ templateCatalog.get(currentTemplate) ? localized(templateCatalog.get(currentTemplate)!.name) : currentTemplate }}</DialogTitle>
          <DialogDescription>{{ t('admin.themes.configDescription') }}</DialogDescription>
        </DialogHeader>
        <component :is="selectedConfigComponent" v-if="selectedConfigComponent" :template-id="currentTemplate" />
        <div v-else class="rounded-lg border border-dashed border-border p-6 text-center text-sm text-muted-foreground">
          {{ t('admin.themes.configUnavailable') }}
        </div>
        <DialogFooter>
          <Button variant="outline" @click="configOpen = false">{{ t('admin.themes.close') }}</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>
