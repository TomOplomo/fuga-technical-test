<script setup lang="ts">
import { Users } from '@lucide/vue'
import { useAuth } from '@/composables/useAuth'

const { user } = useAuth()
</script>

<template>
  <div class="flex flex-1 flex-col gap-8">
    <h1 class="text-3xl break-words md:text-4xl">
      Bonjour {{ user?.name }}
    </h1>

    <section class="grid flex-1 place-items-center rounded-3xl border-2 border-dashed p-8 text-center">
      <div class="space-y-3">
        <Users class="mx-auto size-10 text-primary" aria-hidden="true" />
        <h2 class="text-2xl">Les candidats arrivent bientôt</h2>
        <p>Cet espace affichera bientôt le suivi de vos candidats.</p>
      </div>
    </section>
  </div>
</template>
