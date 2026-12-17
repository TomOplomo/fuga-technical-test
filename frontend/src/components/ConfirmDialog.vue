<script setup lang="ts">
import { LoaderCircle } from '@lucide/vue'
import {
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogOverlay,
  AlertDialogPortal,
  AlertDialogRoot,
  AlertDialogTitle,
} from 'reka-ui'
import { Button } from '@/components/ui/button'

defineProps<{ title: string; description: string; confirmLabel: string; destructive?: boolean; busy?: boolean }>()
defineEmits<{ confirm: [] }>()
const open = defineModel<boolean>('open', { required: true })
</script>

<template>
  <AlertDialogRoot v-model:open="open">
    <AlertDialogPortal>
      <AlertDialogOverlay class="fixed inset-0 z-50 bg-black/40" />
      <AlertDialogContent
        class="fixed top-1/2 left-1/2 z-50 w-[calc(100%-1.5rem)] max-w-sm -translate-x-1/2 -translate-y-1/2 rounded-md border bg-card p-5 shadow-lg"
        @escape-key-down="busy && $event.preventDefault()"
      >
        <AlertDialogTitle class="font-heading text-lg font-semibold">{{ title }}</AlertDialogTitle>
        <AlertDialogDescription class="mt-2 text-sm text-muted-foreground">{{ description }}</AlertDialogDescription>
        <div class="mt-5 flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
          <AlertDialogCancel as-child>
            <Button variant="outline" class="h-10 px-4" :disabled="busy">Annuler</Button>
          </AlertDialogCancel>
          <Button
            :class="['h-10 px-4', destructive && 'bg-destructive text-white hover:bg-destructive/90']"
            :disabled="busy"
            @click="$emit('confirm')"
          >
            <LoaderCircle v-if="busy" class="animate-spin" aria-hidden="true" />
            <slot name="icon" v-else />
            {{ confirmLabel }}
          </Button>
        </div>
      </AlertDialogContent>
    </AlertDialogPortal>
  </AlertDialogRoot>
</template>
