<script setup lang="ts">
import { ChevronLeft } from '@lucide/vue'

// Breadcrumb-style way back to the parent page.
withDefaults(defineProps<{ to: string; label?: string }>(), { label: 'Retour' })
</script>

<template>
  <RouterLink
    :to="to"
    class="-ml-1 inline-flex h-8 items-center gap-1 self-start rounded-md pr-2 pl-1 text-sm font-medium text-muted-foreground hover:bg-muted hover:text-foreground"
  >
    <ChevronLeft class="size-4" aria-hidden="true" />
    {{ label }}
  </RouterLink>
</template>
