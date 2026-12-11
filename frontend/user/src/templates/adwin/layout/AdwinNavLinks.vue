<template>
  <template v-for="item in items" :key="item.key">
    <RouterLink v-if="item.type === 'route'" :to="item.path" class="adwin-nav-link"
      active-class="adwin-nav-link-active" @click="emit('select')">
      <component :is="item.icon" aria-hidden="true" />
      {{ item.label }}
    </RouterLink>
    <a v-else :href="item.path" :target="item.target" rel="noopener noreferrer" class="adwin-nav-link"
      @click="emit('select')">
      <component :is="item.icon" aria-hidden="true" />
      {{ item.label }}
    </a>
  </template>
</template>

<script setup lang="ts">
import type { NavItem } from '@/composables/useNavConfig'

defineProps<{ items: NavItem[] }>()
const emit = defineEmits<{ select: [] }>()
</script>
