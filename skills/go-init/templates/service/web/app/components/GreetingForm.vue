<template>
  <form class="flex items-end gap-2" @submit.prevent="onSubmit">
    <UFormField label="Name" class="flex-1">
      <UInput
        v-model="name"
        placeholder="Ada"
        :disabled="pending"
        class="w-full"
      />
    </UFormField>
    <UButton type="submit" color="primary" :loading="pending">
      Greet
    </UButton>
  </form>
</template>

<script setup lang="ts">
import { ref } from 'vue'

defineProps<{ pending?: boolean }>()
const emit = defineEmits<{ submit: [name: string] }>()

const name = ref('')

function onSubmit() {
  const trimmed = name.value.trim()
  if (!trimmed) return
  emit('submit', trimmed)
  name.value = ''
}
</script>
