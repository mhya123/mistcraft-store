<template>
  <div class="adwin-shell flex min-h-screen min-w-0 flex-1 flex-col" :data-adwin-page="route.name">
    <AdwinHeader v-if="!standalone" />
    <component :is="standalone ? 'div' : 'main'" class="adwin-main min-w-0 flex-1" :class="{ 'pb-14 lg:pb-0': !standalone }">
      <slot />
    </component>
    <template v-if="!standalone">
      <Footer class="adwin-footer" />
      <BackToTop />
      <MobileBottomNav class="adwin-mobile-nav" />
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import BackToTop from '@/components/BackToTop.vue'
import Footer from '@/components/Footer.vue'
import MobileBottomNav from '@/components/MobileBottomNav.vue'
import AdwinHeader from './AdwinHeader.vue'
import '../styles/tokens.css'
import '../styles/surfaces.css'
import '../styles/catalog.css'

const route = useRoute()
const standalone = computed(() => route.meta.resellerConsole === true)
</script>
