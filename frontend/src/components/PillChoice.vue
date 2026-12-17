<script setup lang="ts" generic="T extends string">
// Segmented pill (radio group): one choice among a few, e.g. Salle / Cuisine.
defineProps<{ legend: string; name: string; required?: boolean; options: { value: T; label: string }[] }>()
const model = defineModel<T>({ required: true })
</script>

<template>
  <fieldset class="flex flex-col">
    <legend class="mb-1.5 text-sm font-medium" :class="required && 'req'">{{ legend }}</legend>
    <div class="grid auto-cols-fr grid-flow-col rounded-md border border-input bg-card p-1">
      <label
        v-for="o in options"
        :key="o.value"
        class="flex h-8 cursor-pointer items-center justify-center rounded-sm text-sm text-muted-foreground has-checked:bg-primary has-checked:text-primary-foreground has-focus-visible:outline-3 has-focus-visible:outline-ring"
      >
        <input v-model="model" type="radio" :name="name" :value="o.value" class="sr-only" />
        {{ o.label }}
      </label>
    </div>
  </fieldset>
</template>
