import { computed, ref, watch, type Ref } from 'vue'

const WORDMARK_LOGO_ASPECT_RATIO = 2.4

export const useBrandPresentation = (
  brandLogo: Readonly<Ref<string>>,
  shouldShowBrandName: Readonly<Ref<boolean>>,
) => {
  const brandLogoHasWordmark = ref(false)
  const brandLogoLoaded = ref(false)
  const brandLogoFailed = ref(false)

  watch(brandLogo, () => {
    brandLogoHasWordmark.value = false
    brandLogoLoaded.value = false
    brandLogoFailed.value = false
  }, { immediate: true })

  const showBrandName = computed(() => shouldShowBrandName.value && (
    !brandLogo.value || brandLogoFailed.value || (brandLogoLoaded.value && !brandLogoHasWordmark.value)
  ))

  const handleBrandLogoLoad = (event: Event) => {
    const image = event.currentTarget
    if (image instanceof HTMLImageElement && image.naturalHeight > 0) {
      brandLogoHasWordmark.value = image.naturalWidth / image.naturalHeight >= WORDMARK_LOGO_ASPECT_RATIO
    }
    brandLogoLoaded.value = true
  }

  const handleBrandLogoError = () => {
    brandLogoFailed.value = true
    brandLogoHasWordmark.value = false
    brandLogoLoaded.value = true
  }

  return {
    brandLogoFailed,
    showBrandName,
    handleBrandLogoLoad,
    handleBrandLogoError,
  }
}
