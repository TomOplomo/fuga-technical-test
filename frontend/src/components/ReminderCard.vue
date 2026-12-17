<script setup lang="ts">
import { ChevronRight } from '@lucide/vue'
import type { Reminder } from '@/composables/useReminders'

// One row of a list: the whole row opens the candidate, no inner card.
defineProps<{ reminder: Reminder }>()

const when = (d: Date) =>
  d.toLocaleString('fr-FR', { weekday: 'short', day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' })
</script>

<template>
  <RouterLink
    :to="`/candidates/${reminder.candidate.id}`"
    class="flex items-start gap-3 px-4 py-4 transition-colors hover:bg-muted"
    :aria-label="`Ouvrir la fiche de ${reminder.candidate.first_name} ${reminder.candidate.last_name}`"
  >
    <div class="min-w-0 flex-1 space-y-2">
      <div class="flex flex-wrap items-center gap-x-3 gap-y-1">
        <span
          class="rounded-xs px-2 py-0.5 text-xs font-medium"
          :class="reminder.due ? 'bg-success text-success-foreground' : 'bg-neutral text-neutral-foreground'"
        >
          {{ reminder.due ? 'Envoyé' : 'Programmé' }}
        </span>
        <span class="text-sm text-muted-foreground">
          {{ reminder.due ? 'Parti' : 'Partira' }} {{ when(reminder.sendAt) }}
        </span>
      </div>
      <!-- The Slack message as it would be posted, quoted with a thin rule -->
      <p class="whitespace-pre-line border-l-2 border-primary/40 pl-3">{{ reminder.message }}</p>
    </div>
    <ChevronRight class="mt-1 size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
  </RouterLink>
</template>
