<script setup lang="ts">
import { ref } from 'vue'

const summary = ref({
  total: 15,
  online: 12,
  offline: 3,
  updates_available: 42
})
</script>

<template>
  <div class="space-y-6">
    <div>
      <h2 class="text-3xl font-bold tracking-tight text-white">Dashboard</h2>
      <p class="text-slate-400 mt-1">Overview of your infrastructure fleet.</p>
    </div>

    <div class="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
      <div class="rounded-xl border border-slate-800 bg-slate-900 text-slate-50 shadow p-6">
        <div class="flex items-center justify-between space-y-0 pb-2">
          <h3 class="tracking-tight text-sm font-medium">Total Servers</h3>
        </div>
        <div class="text-2xl font-bold">{{ summary.total }}</div>
      </div>

      <div class="rounded-xl border border-slate-800 bg-slate-900 text-slate-50 shadow p-6">
        <div class="flex items-center justify-between space-y-0 pb-2">
          <h3 class="tracking-tight text-sm font-medium">Online</h3>
        </div>
        <div class="text-2xl font-bold text-green-400">{{ summary.online }}</div>
      </div>

      <div class="rounded-xl border border-slate-800 bg-slate-900 text-slate-50 shadow p-6">
        <div class="flex items-center justify-between space-y-0 pb-2">
          <h3 class="tracking-tight text-sm font-medium">Offline</h3>
        </div>
        <div class="text-2xl font-bold text-red-400">{{ summary.offline }}</div>
      </div>

      <div class="rounded-xl border border-slate-800 bg-slate-900 text-slate-50 shadow p-6">
        <div class="flex items-center justify-between space-y-0 pb-2">
          <h3 class="tracking-tight text-sm font-medium">Updates Available</h3>
        </div>
        <div class="text-2xl font-bold text-amber-400">{{ summary.updates_available }}</div>
      </div>
    </div>
  </div>
</template>
