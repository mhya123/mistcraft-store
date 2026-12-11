import { defineAsyncComponent, type Component } from 'vue'
import type { RouteMeta } from 'vue-router'
import { useAppStore } from '../stores/app'
import type { TemplateRegion } from './catalog'
import { templateCatalog } from './directory'
import { resolveTemplateView, type TemplatePage } from './resolveView'
import { getActiveTemplate } from './selection'

declare module 'vue-router' {
    interface RouteMeta {
        templatePage?: () => TemplatePage
    }
}

const modules = import.meta.glob<Component>(['./*/**/*.vue', '!./*/admin/**'], { import: 'default' })
type ViewLoader = () => Promise<unknown>
type LayoutLoader = () => Promise<Component>
const layouts = new Map<LayoutLoader, Component>()

function resolvePage(page: TemplatePage) {
    return resolveTemplateView(templateCatalog.get(getActiveTemplate(useAppStore().config)), page, modules)
}

export function getTemplateLayout(meta: RouteMeta): Component | undefined {
    if (!meta.templatePage) return undefined
    const loader = resolvePage(meta.templatePage()).layout
    if (!loader) return undefined
    let component = layouts.get(loader)
    if (!component) {
        component = defineAsyncComponent(loader)
        layouts.set(loader, component)
    }
    return component
}

interface TemplateRouteOptions {
    region?: TemplateRegion
    meta?: RouteMeta
    listFallback?: ViewLoader
}

export function templateRoute(
    view: string | readonly string[],
    classicLoader: ViewLoader,
    { region = 'storefront', meta, listFallback }: TemplateRouteOptions = {},
) {
    const templatePage = (): TemplatePage => ({
        region,
        views: listFallback && useAppStore().config?.template_mode === 'list'
            ? ['Home']
            : typeof view === 'string' ? [view] : view,
        resellerConsole: meta?.resellerConsole === true,
        productList: !!listFallback && useAppStore().config?.template_mode === 'list',
    })
    return {
        meta: { ...meta, templatePage },
        component: () => {
            const page = templatePage()
            const loader = resolvePage(page).view ?? (page.productList ? listFallback : undefined) ?? classicLoader
            return loader()
        },
    }
}
