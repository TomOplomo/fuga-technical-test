<script setup lang="ts">
import type { Tone } from '@/composables/useCandidates'

// Small status label: pale fill, dark text of the same hue.
withDefaults(defineProps<{ tone?: Tone }>(), { tone: 'info' })
const tones: Record<Tone, string> = {
  info: 'bg-info text-info-foreground',
  warning: 'bg-warning text-warning-foreground',
  success: 'bg-success text-success-foreground',
  neutral: 'bg-neutral text-neutral-foreground',
}
</script>

<template>
  <span class="inline-flex shrink-0 items-center rounded-xs px-2 py-0.5 text-xs font-medium whitespace-nowrap" :class="tones[tone]">
    <slot />
  </span>
</template>
