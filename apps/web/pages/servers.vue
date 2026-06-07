<script setup lang="ts">
import { ref, onMounted } from 'vue'

const { data: servers, pending, refresh } = await useFetch('/api/v1/servers')

onMounted(() => {
  const ws = new WebSocket(window.location.protocol.replace('http', 'ws') + '//' + window.location.host + '/_ws')
  ws.onmessage = (event) => {
    // In a full app we'd handle pubsub updates here
    refresh()
  }
})

</script>

<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <div>
        <h2 class="text-3xl font-bold tracking-tight text-white">Servers</h2>
        <p class="text-slate-400 mt-1">Manage your connected agents.</p>
      </div>
    </div>

    <div class="rounded-md border border-slate-800 bg-slate-900 overflow-hidden">
      <table class="w-full text-sm text-left">
        <thead class="text-xs text-slate-400 uppercase bg-slate-900/50 border-b border-slate-800">
          <tr>
            <th class="px-6 py-4 font-medium">Hostname</th>
            <th class="px-6 py-4 font-medium">IP</th>
            <th class="px-6 py-4 font-medium">OS</th>
            <th class="px-6 py-4 font-medium">Status</th>
            <th class="px-6 py-4 font-medium">CPU</th>
            <th class="px-6 py-4 font-medium">Uptime</th>
            <th class="px-6 py-4 text-right font-medium">Actions</th>
          </tr>
        </thead>
        <tbody v-if="!pending">
          <tr v-if="servers?.length === 0">
            <td colspan="7" class="px-6 py-8 text-center text-slate-400">No servers registered.</td>
          </tr>
          <tr v-for="server in servers" :key="server.id" class="border-b border-slate-800 hover:bg-slate-800/50 transition-colors">
            <td class="px-6 py-4 font-medium text-white">{{ server.hostname }}</td>
            <td class="px-6 py-4 text-slate-300">{{ server.ip }}</td>
            <td class="px-6 py-4 text-slate-300">{{ server.os }}</td>
            <td class="px-6 py-4">
              <span v-if="server.status === 'online'" class="inline-flex items-center px-2 py-1 rounded-full text-xs font-medium bg-green-400/10 text-green-400">
                Online
              </span>
              <span v-else class="inline-flex items-center px-2 py-1 rounded-full text-xs font-medium bg-red-400/10 text-red-400">
                Offline
              </span>
            </td>
            <td class="px-6 py-4 text-slate-300">{{ server.cpu_usage }}%</td>
            <td class="px-6 py-4 text-slate-300">{{ server.uptime }}s</td>
            <td class="px-6 py-4 text-right">
              <NuxtLink :to="`/server/${server.id}`" class="text-indigo-400 hover:text-indigo-300 text-sm font-medium">
                View Details
              </NuxtLink>
            </td>
          </tr>
        </tbody>
        <tbody v-else>
          <tr>
            <td colspan="7" class="px-6 py-8 text-center text-slate-400">Loading servers...</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
