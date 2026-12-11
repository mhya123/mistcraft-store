import { DEFAULT_TEMPLATE, normalizeTemplateId } from './catalog'
import { templateCatalog } from './directory'

const OVERRIDE_KEY = 'dj-storefront-template'
const REMEMBER_KEY = 'dj-storefront-template-last'

function isTemplate(value: unknown): value is string {
    return typeof value === 'string' && templateCatalog.has(value)
}

function readTemplate(key: string): string | null {
    try {
        const value = localStorage.getItem(key)
        return isTemplate(value) ? value : null
    } catch {
        return null
    }
}

let rememberedTemplate = readTemplate(REMEMBER_KEY)

export function rememberTemplate(value: unknown) {
    const id = normalizeTemplateId(templateCatalog, value)
    if (id === rememberedTemplate) return
    rememberedTemplate = id
    try {
        localStorage.setItem(REMEMBER_KEY, id)
    } catch {
        // Storage is optional.
    }
}

export function hasTemplateHint() {
    return readTemplate(OVERRIDE_KEY) !== null || rememberedTemplate !== null
}

// Local preview only. Production selection comes from the site config.
export function initTemplateOverride() {
    if (typeof window === 'undefined') return
    try {
        const param = new URLSearchParams(window.location.search).get('template')
        if (param === 'reset') localStorage.removeItem(OVERRIDE_KEY)
        else if (isTemplate(param)) localStorage.setItem(OVERRIDE_KEY, param)
    } catch {
        // Storage is optional.
    }
}

export function getActiveTemplate(config?: { storefront_template?: unknown } | null) {
    const override = readTemplate(OVERRIDE_KEY)
    if (override) return override
    return config
        ? normalizeTemplateId(templateCatalog, config.storefront_template)
        : rememberedTemplate ?? DEFAULT_TEMPLATE
}
