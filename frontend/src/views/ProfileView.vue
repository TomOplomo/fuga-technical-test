<script setup lang="ts">
import { LogOut } from '@lucide/vue'
import { useRouter } from 'vue-router'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { useAuth } from '@/composables/useAuth'
import { type ThemeMode, useTheme } from '@/composables/useTheme'

const router = useRouter()
const { user, logout } = useAuth()
const { mode } = useTheme()
const modes: { value: ThemeMode; label: string }[] = [
  { value: 'system', label: 'Système' },
  { value: 'light', label: 'Clair' },
  { value: 'dark', label: 'Sombre' },
]

function leave() {
  logout()
  router.replace('/login')
}
</script>

<template>
  <div class="flex flex-col gap-8">
    <h1 class="text-3xl md:text-4xl">Profil</h1>
    <Card class="gap-2 border-2 p-5">
      <p class="font-heading text-2xl font-extrabold text-primary">{{ user?.name }}</p>
      <span class="w-fit rounded-full bg-primary px-3 py-1 text-sm font-medium text-primary-foreground">
        {{ user?.role === 'hr' ? 'RH' : 'Manager / Chef' }}
      </span>
    </Card>
    <fieldset class="flex flex-col gap-3">
      <legend class="mb-3 font-heading text-lg font-extrabold text-primary">Apparence</legend>
      <div class="grid grid-cols-3 rounded-full border-2 border-primary p-1">
        <label
          v-for="m in modes"
          :key="m.value"
          class="flex h-10 cursor-pointer items-center justify-center rounded-full text-base text-foreground/60 has-checked:bg-primary has-checked:text-primary-foreground has-focus-visible:outline-3 has-focus-visible:outline-ring"
        >
          <input v-model="mode" type="radio" name="theme" :value="m.value" class="sr-only" />
          {{ m.label }}
        </label>
      </div>
    </fieldset>
    <Button class="h-12 text-base" @click="leave">
      <LogOut aria-hidden="true" /> Changer de profil
    </Button>
  </div>
</template>
