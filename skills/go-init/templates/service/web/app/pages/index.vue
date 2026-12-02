<template>
  <div class="flex flex-col gap-6">
    <UCard>
      <template #header>
        <h1 class="text-lg font-semibold">Greetings</h1>
      </template>

      <div class="flex flex-col gap-4">
        <GreetingForm :pending="creating" @submit="createGreeting" />

        <UAlert
          v-if="error"
          color="error"
          variant="soft"
          icon="i-lucide-triangle-alert"
          title="Could not load greetings"
          :description="error"
        />

        <UTable
          :data="greetings"
          :columns="columns"
          :loading="loading"
          empty="No greetings yet. Create one above."
        >
          <template #created_at-cell="{ row }">
            {{ formatDate(row.original.created_at) }}
          </template>
        </UTable>
      </div>
    </UCard>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import type { TableColumn } from '@nuxt/ui'

interface Greeting {
  message: string
  created_at: string
}

const greetings = ref<Greeting[]>([])
const loading = ref(false)
const creating = ref(false)
const error = ref('')

const columns: TableColumn<Greeting>[] = [
  { accessorKey: 'message', header: 'Message' },
  { accessorKey: 'created_at', header: 'Created at' },
]

function formatDate(value: string): string {
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? value : date.toLocaleString()
}

async function loadGreetings() {
  loading.value = true
  error.value = ''
  try {
    const data = await $fetch<{ greetings: Greeting[] }>('/api/v1/greetings')
    greetings.value = data.greetings ?? []
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Unknown error'
  } finally {
    loading.value = false
  }
}

async function createGreeting(name: string) {
  creating.value = true
  error.value = ''
  try {
    const created = await $fetch<Greeting>('/api/v1/greetings', {
      method: 'POST',
      body: { name },
    })
    greetings.value = [...greetings.value, created]
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Unknown error'
  } finally {
    creating.value = false
  }
}

onMounted(loadGreetings)
</script>
