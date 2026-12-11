import test from 'node:test'
import assert from 'node:assert/strict'

import {
  DEFAULT_TEMPLATE,
  discoverTemplates,
  hasTemplateConfiguration,
  normalizeTemplateId,
  type TemplateManifest,
} from '../src/templates/catalog.ts'
import { resolveTemplateView } from '../src/templates/resolveView.ts'

const manifest = (regions: TemplateManifest['regions']): TemplateManifest => ({
  name: 'Fixture',
  version: '1.2.3',
  author: 'Tests',
  preview: { description: 'Fixture template' },
  regions,
})

test('template discovery always includes classic and discovers manifest IDs from directories', () => {
  const catalog = discoverTemplates({
    './partial-shop/manifest.json': manifest({ storefront: {} }),
  })

  assert.equal(catalog.get(DEFAULT_TEMPLATE)?.id, DEFAULT_TEMPLATE)
  assert.equal(catalog.get('partial-shop')?.version, '1.2.3')
  assert.deepEqual([...catalog.keys()], ['classic', 'partial-shop'])
})

test('invalid IDs and templates absent from the catalog fall back to classic', () => {
  const catalog = discoverTemplates({})
  assert.equal(normalizeTemplateId(catalog, 'not-installed'), DEFAULT_TEMPLATE)
  assert.equal(normalizeTemplateId(catalog, undefined), DEFAULT_TEMPLATE)
})

test('missing regions and pages use classic while available pages and layouts are resolved', () => {
  const partial = discoverTemplates({
    './shop/manifest.json': manifest({ storefront: { layout: 'layout/Shop.vue' } }),
  }).get('shop')
  assert.ok(partial)

  const modules = {
    './shop/Home.vue': 'shop-home',
    './shop/layout/Shop.vue': 'shop-layout',
  }
  assert.deepEqual(resolveTemplateView(partial, { region: 'storefront', views: ['Home'] }, modules), {
    view: 'shop-home',
    layout: 'shop-layout',
  })
  assert.deepEqual(resolveTemplateView(partial, { region: 'account', views: ['personal/Wallet'] }, modules), {})
  assert.deepEqual(resolveTemplateView(partial, { region: 'storefront', views: ['About'] }, modules), {})
})

test('templates may provide their region layout around classic pages that they do not replace', () => {
  const shell = discoverTemplates({
    './adwin/manifest.json': {
      ...manifest({ storefront: { layout: 'layout/AdwinLayout.vue' } }),
      layoutForFallback: true,
    },
  }).get('adwin')
  assert.ok(shell)

  const modules = { './adwin/layout/AdwinLayout.vue': 'adwin-layout' }
  assert.deepEqual(resolveTemplateView(shell, { region: 'storefront', views: ['BlogDetail'] }, modules), {
    layout: 'adwin-layout',
  })
  assert.deepEqual(resolveTemplateView(
    shell,
    { region: 'storefront', views: ['Home'] },
    { ...modules, './adwin/Home.vue': 'adwin-home' },
  ), {
    view: 'adwin-home',
    layout: 'adwin-layout',
  })
})

test('configuration entry exists only when the manifest declares a Vue panel', () => {
  const withoutConfig = discoverTemplates({
    './plain/manifest.json': manifest({ storefront: {} }),
  }).get('plain')
  const withConfig = discoverTemplates({
    './configurable/manifest.json': { ...manifest({}), adminConfig: 'admin/Config.vue' },
  }).get('configurable')

  assert.ok(withoutConfig)
  assert.ok(withConfig)
  assert.equal(hasTemplateConfiguration(withoutConfig), false)
  assert.equal(hasTemplateConfiguration(withConfig), true)
  assert.equal(hasTemplateConfiguration(discoverTemplates({}).get(DEFAULT_TEMPLATE)!), false)
})
