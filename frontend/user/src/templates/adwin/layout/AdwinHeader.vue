<template>
  <header class="adwin-header">
    <div class="adwin-frame adwin-header-inner">
      <RouterLink to="/" class="adwin-brand" :aria-label="brandSiteName">
        <img
          v-if="brandLogo && !logoLoadFailed"
          :src="brandLogo"
          alt=""
          @load="handleLogoLoad"
          @error="handleLogoError"
        />
        <span v-else class="adwin-brand-mark" aria-hidden="true">{{ brandInitial }}</span>
        <span v-if="showHeaderSiteName" class="adwin-brand-name truncate">{{ brandSiteName }}</span>
      </RouterLink>

      <nav class="adwin-header-links hidden lg:flex" :aria-label="t('adwin.siteNavigation')">
        <AdwinNavLinks :items="primaryNavItems" />
      </nav>

      <div class="adwin-header-actions">
        <RouterLink to="/cart" class="adwin-icon-link hidden lg:inline-flex" :aria-label="t('navbar.cart')" :title="t('navbar.cart')">
          <ShoppingCart :size="17" aria-hidden="true" />
          <span v-if="cart.totalItems" class="adwin-cart-count">{{ Math.min(99, cart.totalItems) }}<template v-if="cart.totalItems > 99">+</template></span>
        </RouterLink>
        <button type="button" class="adwin-icon-link" :aria-label="t('adwin.toggleTheme')"
          :title="t('adwin.toggleTheme')" :aria-pressed="theme === 'dark'" @click="toggleTheme">
          <Sun v-if="theme === 'dark'" :size="17" aria-hidden="true" />
          <Moon v-else :size="17" aria-hidden="true" />
        </button>
        <Popover v-model:open="languageOpen">
          <PopoverTrigger as-child>
            <button type="button" class="adwin-icon-link" :aria-label="t('navbar.selectLanguage')" :title="t('navbar.selectLanguage')">
              <Languages :size="17" aria-hidden="true" />
            </button>
          </PopoverTrigger>
          <PopoverContent align="end" :side-offset="12" class="grid w-44 gap-1 p-1.5">
            <button v-for="language in languages" :key="language.code" type="button" class="adwin-nav-link justify-between"
              :class="{ 'adwin-nav-link-active': app.locale === language.code }" :lang="language.code"
              :aria-pressed="app.locale === language.code" @click="changeLanguage(language.code)">
              {{ language.name }}
              <Check v-if="app.locale === language.code" aria-hidden="true" />
            </button>
          </PopoverContent>
        </Popover>
        <RouterLink v-if="!auth.isAuthenticated" to="/auth/login" class="adwin-login hidden lg:inline-flex">
          <LogIn :size="16" aria-hidden="true" />{{ t('navbar.login') }}
        </RouterLink>
        <RouterLink v-else to="/me" class="adwin-login hidden lg:inline-flex">
          <UserRound :size="16" aria-hidden="true" />{{ t('navbar.personalCenter') }}
        </RouterLink>
        <Popover v-model:open="menuOpen">
          <PopoverTrigger as-child>
            <button type="button" class="adwin-icon-link" :aria-label="t('navbar.more')" :title="t('navbar.more')">
              <Menu :size="18" aria-hidden="true" />
            </button>
          </PopoverTrigger>
          <PopoverContent align="end" :side-offset="12" class="max-h-[70dvh] w-60 overflow-y-auto p-1.5">
            <nav class="grid gap-1" :aria-label="t('adwin.siteNavigation')">
              <div class="grid gap-1 lg:hidden">
                <AdwinNavLinks :items="primaryNavItems" @select="menuOpen = false" />
              </div>
              <RouterLink v-if="auth.isAuthenticated" to="/me" class="adwin-nav-link lg:hidden" @click="menuOpen = false">
                <UserRound aria-hidden="true" />{{ t('navbar.personalCenter') }}
              </RouterLink>
              <button v-if="auth.isAuthenticated" type="button" class="adwin-nav-link" @click="logout">
                <LogOut aria-hidden="true" />{{ t('navbar.logout') }}
              </button>
              <template v-else>
                <RouterLink to="/auth/login" class="adwin-nav-link lg:hidden" @click="menuOpen = false">
                  <LogIn aria-hidden="true" />{{ t('navbar.login') }}
                </RouterLink>
                <RouterLink to="/guest/orders" class="adwin-nav-link" @click="menuOpen = false">
                  <ClipboardList aria-hidden="true" />{{ t('navbar.guestOrders') }}
                </RouterLink>
              </template>
            </nav>
          </PopoverContent>
        </Popover>
      </div>
    </div>
  </header>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Check, ClipboardList, Languages, LogIn, LogOut, Menu, Moon, ShoppingCart, Sun, UserRound } from 'lucide-vue-next'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { useFooterConfig } from '@/composables/useFooterConfig'
import { useNavConfig } from '@/composables/useNavConfig'
import { useAppStore } from '@/stores/app'
import { useCartStore } from '@/stores/cart'
import { useUserAuthStore } from '@/stores/userAuth'
import { useTheme } from '@/utils/theme'
import AdwinNavLinks from './AdwinNavLinks.vue'
import '../styles/header.css'

// 横版 Logo 通常已经包含品牌文字，避免再把站点名称重复显示在旁边。
const WORDMARK_LOGO_ASPECT_RATIO = 2.4

const { t } = useI18n()
const route = useRoute()
const app = useAppStore()
const cart = useCartStore()
const auth = useUserAuthStore()
const { theme, toggleTheme } = useTheme()
const { brandSiteName, brandLogo, brandInitial, showBrandSiteName } = useFooterConfig()
const { primaryNavItems } = useNavConfig()
const menuOpen = ref(false)
const languageOpen = ref(false)
const logoHasWordmark = ref(false)
const logoLayoutResolved = ref(false)
const logoLoadFailed = ref(false)
const showHeaderSiteName = computed(() => showBrandSiteName.value && (
  !brandLogo.value || logoLoadFailed.value || (logoLayoutResolved.value && !logoHasWordmark.value)
))
const languages = [
  { code: 'zh-CN', name: '简体中文' },
  { code: 'zh-TW', name: '繁體中文' },
  { code: 'en-US', name: 'English' },
] as const

watch(() => route.fullPath, () => { menuOpen.value = false })
watch(brandLogo, () => {
  logoHasWordmark.value = false
  logoLayoutResolved.value = false
  logoLoadFailed.value = false
})

function handleLogoLoad(event: Event) {
  const image = event.currentTarget
  if (image instanceof HTMLImageElement && image.naturalHeight > 0) {
    logoHasWordmark.value = image.naturalWidth / image.naturalHeight >= WORDMARK_LOGO_ASPECT_RATIO
  }
  logoLayoutResolved.value = true
}

function handleLogoError() {
  logoLoadFailed.value = true
  logoHasWordmark.value = false
  logoLayoutResolved.value = true
}

function changeLanguage(code: typeof languages[number]['code']) {
  app.setLocale(code)
  languageOpen.value = false
}

function logout() {
  menuOpen.value = false
  auth.logout()
}
</script>
