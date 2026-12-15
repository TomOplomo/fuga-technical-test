<script setup lang="ts">
import { LogOut } from '@lucide/vue'
import { useRouter } from 'vue-router'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import PillChoice from '@/components/PillChoice.vue'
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
    <PillChoice v-model="mode" legend="Apparence" name="theme" :options="modes" />
    <Button class="h-12 text-base" @click="leave">
      <LogOut aria-hidden="true" /> Changer de profil
    </Button>
  </div>
</template>
