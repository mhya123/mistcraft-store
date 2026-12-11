import { discoverTemplates, type TemplateManifest } from './catalog'

// Both frontends build from the same directory; adding a manifest needs no registry edits.
export const templateCatalog = discoverTemplates(import.meta.glob<TemplateManifest>('./*/manifest.json', {
    eager: true,
    import: 'default',
}))
