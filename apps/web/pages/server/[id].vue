<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { useRoute } from 'vue-router'
import { Terminal } from '@xterm/xterm'
import { Loader2 } from 'lucide-vue-next'
import { FitAddon } from '@xterm/addon-fit'
import '@xterm/xterm/css/xterm.css'

const route = useRoute()
const serverId = route.params.id

const { data, pending, refresh } = await useFetch(`/api/v1/servers/${serverId}`)

const terminalRef = ref<HTMLElement | null>(null)
const isUpdating = ref(false)
let term: Terminal | null = null
let fitAddon: FitAddon | null = null
let ws: WebSocket | null = null

onMounted(() => {
  if (terminalRef.value) {
    term = new Terminal({
      theme: { background: '#0f172a', foreground: '#f8fafc' },
      fontFamily: 'monospace',
      fontSize: 14,
      convertEol: true
    })
    fitAddon = new FitAddon()
    term.loadAddon(fitAddon)
    term.open(terminalRef.value)
    fitAddon.fit()
    term.writeln('Ready to stream logs...')
  }

  // Connect WS to listen for logs
  ws = new WebSocket(window.location.protocol.replace('http', 'ws') + '//' + window.location.host + '/_ws')
  ws.onmessage = (event) => {
    try {
      const msg = JSON.parse(event.data)
      if (msg.type === 'log') {
        term?.writeln(msg.message)
      }
    } catch(e) {}
  }
})

onUnmounted(() => {
  term?.dispose()
  ws?.close()
})

const triggerUpdate = async () => {
  if (isUpdating.value) return

  isUpdating.value = true
  try {
    term?.writeln('\n$ Triggering update packages...')
    await $fetch(`/api/v1/servers/${serverId}/jobs`, {
      method: 'POST',
      body: { action: 'update_packages' }
    })
  } catch (err: any) {
    term?.writeln('Failed to trigger update: ' + err.message)
  } finally {
    isUpdating.value = false
  }
}
</script>

<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <div>
        <h2 class="text-3xl font-bold tracking-tight text-white">{{ data?.server?.hostname || 'Server' }}</h2>
        <p class="text-slate-400 mt-1">{{ data?.server?.ip }} • {{ data?.server?.os }}</p>
      </div>
      <button
        @click="triggerUpdate"
        :disabled="isUpdating"
        :aria-busy="isUpdating"
        class="inline-flex items-center justify-center gap-2 rounded-md text-sm font-medium bg-indigo-500 text-white transition-colors hover:bg-indigo-600 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-400 focus-visible:ring-offset-2 focus-visible:ring-offset-slate-950 disabled:opacity-50 disabled:cursor-not-allowed h-10 px-4 py-2"
      >
        <Loader2 v-if="isUpdating" class="h-4 w-4 animate-spin" />
        {{ isUpdating ? 'Updating...' : 'Update Packages' }}
      </button>
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
      <div class="lg:col-span-1 space-y-6">
        <div class="rounded-md border border-slate-800 bg-slate-900 p-6">
          <h3 class="text-lg font-medium text-white mb-4">Hardware Info</h3>
          <dl class="space-y-4 text-sm">
            <div class="flex justify-between">
              <dt class="text-slate-400">CPU</dt>
              <dd class="text-slate-50 font-medium">{{ data?.server?.cpu_usage || 0 }}%</dd>
            </div>
            <div class="flex justify-between">
              <dt class="text-slate-400">RAM</dt>
              <dd class="text-slate-50 font-medium">{{ data?.server?.ram_used || 0 }} MB / {{ data?.server?.ram_total || 0 }} MB</dd>
            </div>
            <div class="flex justify-between">
              <dt class="text-slate-400">Disk</dt>
              <dd class="text-slate-50 font-medium">{{ data?.server?.disk_usage || 0 }}%</dd>
            </div>
            <div class="flex justify-between">
              <dt class="text-slate-400">Uptime</dt>
              <dd class="text-slate-50 font-medium">{{ data?.server?.uptime || 0 }}s</dd>
            </div>
          </dl>
        </div>
      </div>

      <div class="lg:col-span-2">
        <div class="rounded-md border border-slate-800 bg-slate-900 p-4 h-full flex flex-col">
          <h3 class="text-lg font-medium text-white mb-4">Live Terminal</h3>
          <div class="flex-1 w-full bg-slate-950 rounded border border-slate-800 overflow-hidden min-h-[400px]">
            <div ref="terminalRef" class="h-full p-2"></div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
