<script setup lang="ts">
import { ChevronLeft } from '@lucide/vue'
import { Button } from '@/components/ui/button'

defineProps<{ to: string }>()
</script>

<template>
  <!-- Icon only on mobile, with the label on desktop -->
  <Button as-child class="size-11 w-11 self-start px-0 text-base md:w-auto md:pr-5 md:pl-4">
    <RouterLink :to="to" aria-label="Retour">
      <ChevronLeft class="size-6 md:size-4" aria-hidden="true" />
      <span class="hidden md:inline">Retour</span>
    </RouterLink>
  </Button>
</template>
