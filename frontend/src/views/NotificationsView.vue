<script setup lang="ts">
import { Bell } from '@lucide/vue'
</script>

<template>
  <div class="flex flex-1 flex-col gap-8">
    <h1 class="text-3xl md:text-4xl">Notifications</h1>
    <section class="grid flex-1 place-items-center rounded-3xl border-2 border-dashed p-8 text-center">
      <div class="space-y-3">
        <Bell class="mx-auto size-10 text-primary" aria-hidden="true" />
        <h2 class="text-2xl">Aucune notification</h2>
        <p>Les rappels d'essai apparaîtront ici, 2 heures avant.</p>
      </div>
    </section>
  </div>
</template>
