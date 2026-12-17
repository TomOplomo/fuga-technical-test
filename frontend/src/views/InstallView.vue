<script setup lang="ts">
import { Download, Ellipsis, Share, SquarePlus } from '@lucide/vue'
import { useRouter } from 'vue-router'
import { Button } from '@/components/ui/button'
import { usePwaInstall } from '@/composables/usePwaInstall'

const router = useRouter()
const { canPrompt, isIos, install, skipInstall } = usePwaInstall()

function skip() {
  skipInstall()
  router.replace('/login')
}
</script>

<template>
  <main class="mx-auto flex w-full min-h-0 flex-1 overflow-y-auto max-w-md flex-col justify-between gap-8 px-6 pt-[max(2.5rem,env(safe-area-inset-top))] pb-[max(2.5rem,env(safe-area-inset-bottom))]">
    <div class="space-y-6">
      <p class="text-lg font-semibold">FUGA</p>
      <h1 class="text-4xl leading-tight">
        Une vraie app,<br />sur votre écran d'accueil
      </h1>
      <p class="text-base">
        Installez l'app sur votre écran d'accueil : elle s'ouvre en plein écran, comme une vraie app.
      </p>

      <Button v-if="canPrompt" class="h-10 w-full" @click="install">
        <Download aria-hidden="true" /> Installer l'application
      </Button>

      <ol v-else-if="isIos" class="space-y-3">
        <li class="flex items-center gap-4 rounded-md border bg-card p-4">
          <span class="grid size-11 shrink-0 place-items-center rounded-sm bg-primary text-primary-foreground">
            <Share aria-hidden="true" />
          </span>
          <span>1. Touchez <strong>Partager</strong>.</span>
        </li>
        <li class="flex items-center gap-4 rounded-md border bg-card p-4">
          <span class="grid size-11 shrink-0 place-items-center rounded-sm bg-primary text-primary-foreground">
            <Ellipsis aria-hidden="true" />
          </span>
          <span>2. Touchez <strong>Afficher plus</strong>.</span>
        </li>
        <li class="flex items-center gap-4 rounded-md border bg-card p-4">
          <span class="grid size-11 shrink-0 place-items-center rounded-sm bg-primary text-primary-foreground">
            <SquarePlus aria-hidden="true" />
          </span>
          <span>3. Touchez <strong>Ajouter à l'écran d'accueil</strong>.</span>
        </li>
      </ol>

      <p v-else class="rounded-md border bg-card p-4">
        Ouvrez le menu du navigateur, puis choisissez <strong>Installer</strong> ou
        <strong>Ajouter à l'écran d'accueil</strong>.
      </p>
    </div>

    <Button class="h-10 w-full" @click="skip">
      Continuer dans le navigateur
    </Button>
  </main>
</template>
