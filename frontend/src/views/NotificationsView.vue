<script setup lang="ts">
import { Bell } from '@lucide/vue'
import { computed } from 'vue'
import ReminderCard from '@/components/ReminderCard.vue'
import { Button } from '@/components/ui/button'
import { useReminders } from '@/composables/useReminders'

const { reminders, loaded, error, refresh } = useReminders()

// Latest sent first, then the next ones to come.
const groups = computed(() =>
  [
    { title: 'Envoyés', items: reminders.value.filter((r) => r.due).reverse() },
    { title: 'Programmés', items: reminders.value.filter((r) => !r.due) },
  ].filter((g) => g.items.length),
)

</script>

<template>
  <div class="flex flex-1 flex-col gap-6">
    <div class="space-y-2">
      <h1 class="text-2xl md:text-3xl">Notifications</h1>
      <p class="text-sm text-foreground/60">
        Rappel Slack à l'équipe, 2 heures avant chaque essai. Envoi simulé : voici les messages.
      </p>
    </div>

    <p v-if="!loaded && !error" role="status">Chargement des rappels…</p>

    <div v-else-if="!loaded" class="space-y-4 rounded-md border p-6" role="alert">
      <p>{{ error }}</p>
      <Button class="h-11 px-5 text-base" @click="refresh">Réessayer</Button>
    </div>

    <section v-else-if="!groups.length" class="grid flex-1 place-items-center rounded-md border border-dashed p-8 text-center">
      <div class="space-y-3">
        <Bell class="mx-auto size-10 text-primary" aria-hidden="true" />
        <h2 class="text-2xl">Aucune notification</h2>
        <p>Les rappels apparaîtront ici dès qu'une date d'essai est fixée.</p>
      </div>
    </section>

    <section v-for="g in groups" v-else :key="g.title" class="space-y-2">
      <h2 class="font-heading text-base font-bold text-foreground">{{ g.title }} ({{ g.items.length }})</h2>
      <ul class="divide-y overflow-hidden rounded-md border bg-card">
        <li v-for="r in g.items" :key="r.candidate.id"><ReminderCard :reminder="r" /></li>
      </ul>
    </section>
  </div>
</template>
