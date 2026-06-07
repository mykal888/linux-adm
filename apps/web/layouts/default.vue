<template>
  <div class="min-h-screen bg-slate-950 text-slate-50 font-sans antialiased">
    <div class="flex h-screen">
      <aside class="w-64 border-r border-slate-800 bg-slate-900 flex flex-col">
        <div class="p-6">
          <h1 class="text-xl font-bold tracking-tight text-white flex items-center gap-2">
            <svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="lucide lucide-server"><rect width="20" height="8" x="2" y="2" rx="2" ry="2"/><rect width="20" height="8" x="2" y="14" rx="2" ry="2"/><line x1="6" x2="6.01" y1="6" y2="6"/><line x1="6" x2="6.01" y1="18" y2="18"/></svg>
            Fleet Manager
          </h1>
        </div>
        <nav class="flex-1 px-4 space-y-2">
          <NuxtLink to="/" class="flex items-center gap-3 px-3 py-2 rounded-md transition-colors text-slate-300 hover:text-white hover:bg-slate-800" active-class="bg-slate-800 text-white font-medium">
            Dashboard
          </NuxtLink>
          <NuxtLink to="/servers" class="flex items-center gap-3 px-3 py-2 rounded-md transition-colors text-slate-300 hover:text-white hover:bg-slate-800" active-class="bg-slate-800 text-white font-medium">
            Servers
          </NuxtLink>
        </nav>
      </aside>
      <main class="flex-1 overflow-y-auto bg-slate-950 p-8">
        <slot />
      </main>
    </div>
  </div>
</template>

<style>
::-webkit-scrollbar {
  width: 8px;
  height: 8px;
}
::-webkit-scrollbar-track {
  background: #0f172a;
}
::-webkit-scrollbar-thumb {
  background: #334155;
  border-radius: 4px;
}
::-webkit-scrollbar-thumb:hover {
  background: #475569;
}
</style>
