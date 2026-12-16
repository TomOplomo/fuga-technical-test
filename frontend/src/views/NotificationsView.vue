<script setup lang="ts">
import { Bell } from '@lucide/vue'
import { computed } from 'vue'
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

const when = (d: Date) =>
  d.toLocaleString('fr-FR', { weekday: 'long', day: 'numeric', month: 'long', hour: '2-digit', minute: '2-digit' })
</script>

<template>
  <div class="flex flex-1 flex-col gap-6">
    <div class="space-y-2">
      <h1 class="text-3xl md:text-4xl">Notifications</h1>
      <p class="text-sm text-foreground/60">
        Rappel Slack à l'équipe, 2 heures avant chaque essai. Envoi simulé : voici les messages.
      </p>
    </div>

    <p v-if="!loaded && !error" role="status">Chargement des rappels…</p>

    <div v-else-if="!loaded" class="space-y-4 rounded-3xl border-2 p-6" role="alert">
      <p>{{ error }}</p>
      <Button class="h-11 px-5 text-base" @click="refresh">Réessayer</Button>
    </div>

    <section v-else-if="!groups.length" class="grid flex-1 place-items-center rounded-3xl border-2 border-dashed p-8 text-center">
      <div class="space-y-3">
        <Bell class="mx-auto size-10 text-primary" aria-hidden="true" />
        <h2 class="text-2xl">Aucune notification</h2>
        <p>Les rappels apparaîtront ici dès qu'une date d'essai est fixée.</p>
      </div>
    </section>

    <section v-for="g in groups" v-else :key="g.title" class="space-y-3">
      <h2 class="text-xl">{{ g.title }}</h2>
      <article v-for="r in g.items" :key="r.candidate.id" class="space-y-3 rounded-3xl border-2 bg-card p-5">
        <p class="text-sm font-medium text-primary">
          {{ r.due ? 'Envoyé (simulé)' : `Partira ${when(r.sendAt)}` }}
        </p>
        <p class="whitespace-pre-line rounded-2xl bg-muted px-4 py-3">{{ r.message }}</p>
        <RouterLink :to="`/candidates/${r.candidate.id}`" class="inline-block text-sm font-medium text-primary underline underline-offset-4">
          Voir la fiche
        </RouterLink>
      </article>
    </section>
  </div>
</template>
