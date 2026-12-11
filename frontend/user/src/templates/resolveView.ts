import type { TemplateEntry, TemplateRegion } from './catalog'

export interface TemplatePage {
    region: TemplateRegion
    views: readonly string[]
    resellerConsole?: boolean
    productList?: boolean
}

export function resolveTemplateView<T>(
    entry: TemplateEntry | undefined,
    page: TemplatePage,
    modules: Readonly<Record<string, T>>,
): { view?: T; layout?: T } {
    if (!entry || entry.id === 'classic') return {}
    const region = entry.regions[page.region]
    if (!region) return {}

    const listView = page.productList ? entry.regions.storefront?.productListView : undefined
    const views = listView ? [listView, ...page.views] : page.views
    const layoutPath = page.resellerConsole ? entry.regions.account?.resellerLayout : region.layout
    const layout = layoutPath ? modules[`./${entry.id}/${layoutPath}`] : undefined
    for (const name of views) {
        const view = modules[`./${entry.id}/${name}.vue`]
        if (view) return { view, layout }
    }
    return entry.layoutForFallback && layout ? { layout } : {}
}
