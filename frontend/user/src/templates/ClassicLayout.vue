<template>
  <Navbar v-if="!standalone" />
  <main class="flex-1" :class="standalone ? '' : 'pb-14 lg:pb-0'">
    <slot />
  </main>
  <Footer v-if="!standalone" />
  <BackToTop v-if="!standalone" />
  <MobileBottomNav v-if="!standalone" />
</template>

<script setup lang="ts">
import Navbar from '../components/Navbar.vue'
import Footer from '../components/Footer.vue'
import BackToTop from '../components/BackToTop.vue'
import MobileBottomNav from '../components/MobileBottomNav.vue'

defineProps<{ standalone?: boolean }>()
</script>
