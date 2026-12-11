export const DEFAULT_TEMPLATE = 'classic'
export const TEMPLATE_REGIONS = ['storefront', 'account'] as const
export type TemplateRegion = typeof TEMPLATE_REGIONS[number]

export type TemplateText = string | { 'zh-CN': string; 'zh-TW': string; 'en-US': string }

export interface TemplateManifest {
    name: TemplateText
    version: string
    author: string
    defaultTheme?: 'light' | 'dark'
    layoutForFallback?: boolean
    preview: {
        description: TemplateText
        image?: string
    }
    regions: {
        storefront?: { layout?: string; productListView?: string }
        account?: { layout?: string; resellerLayout?: string }
    }
    adminConfig?: string
}

export interface TemplateEntry extends TemplateManifest {
    id: string
}

const classic: TemplateEntry = {
    id: DEFAULT_TEMPLATE,
    name: { 'zh-CN': '默认模板', 'zh-TW': '預設模板', 'en-US': 'Default Template' },
    version: '1.0.0',
    author: 'MistCraft',
    preview: {
        description: {
            'zh-CN': '沿用系统原有界面，覆盖店铺、个人中心和分销工作台。',
            'zh-TW': '沿用系統原有介面，涵蓋店鋪、個人中心和分銷工作台。',
            'en-US': 'The original interface for the storefront, account center, and reseller workspace.',
        },
    },
    regions: { storefront: {}, account: {} },
}

export function discoverTemplates(manifests: Readonly<Record<string, TemplateManifest>>) {
    const catalog = new Map<string, TemplateEntry>([[classic.id, classic]])
    for (const [path, manifest] of Object.entries(manifests).sort(([a], [b]) => a.localeCompare(b))) {
        // Keep the accepted directory IDs in sync with the site settings normalizer.
        const id = /^\.\/([a-z0-9][a-z0-9-]{0,62})\/manifest\.json$/.exec(path)?.[1]
        if (id && !catalog.has(id)) catalog.set(id, { ...manifest, id })
    }
    return catalog
}

export function normalizeTemplateId(catalog: ReadonlyMap<string, TemplateEntry>, value: unknown): string {
    const id = typeof value === 'string' ? value.trim() : ''
    return catalog.has(id) ? id : DEFAULT_TEMPLATE
}

export function hasTemplateConfiguration(entry: TemplateEntry): boolean {
    return typeof entry.adminConfig === 'string' && entry.adminConfig.endsWith('.vue')
}

export function templateAsset<T>(entry: TemplateEntry, path: string | undefined, assets: Readonly<Record<string, T>>): T | undefined {
    return path ? assets[`./${entry.id}/${path}`] : undefined
}
