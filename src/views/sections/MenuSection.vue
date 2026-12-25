<script setup>
import { ref } from 'vue'
import { RouterLink, useRoute } from 'vue-router'

const sections = [
  {
    id: 1,
    name: 'Dashboard',
    link: '/dashboard',
    paths: ['/dashboard'],
    iconPaths: [
      'M3 13.125C3 12.504 3.504 12 4.125 12h2.25c.621 0 1.125.504 1.125 1.125v6.75C7.5 20.496 6.996 21 6.375 21h-2.25A1.125 1.125 0 0 1 3 19.875v-6.75ZM9.75 8.625c0-.621.504-1.125 1.125-1.125h2.25c.621 0 1.125.504 1.125 1.125v11.25c0 .621-.504 1.125-1.125 1.125h-2.25a1.125 1.125 0 0 1-1.125-1.125V8.625ZM16.5 4.125c0-.621.504-1.125 1.125-1.125h2.25C20.496 3 21 3.504 21 4.125v15.75c0 .621-.504 1.125-1.125 1.125h-2.25a1.125 1.125 0 0 1-1.125-1.125V4.125Z'
    ]
  },
  {
    id: 2,
    name: 'Transaksi',
    link: '/transactions',
    paths: ['/transactions'],
    iconPaths: [
      'M7.5 21 3 16.5m0 0L7.5 12M3 16.5h13.5m0-13.5L21 7.5m0 0L16.5 12M21 7.5H7.5'
    ]
  },
  {
    id: 3,
    name: 'Dompet',
    link: '/wallets',
    paths: ['/wallets'],
    iconPaths: [
      'M21 12a2.25 2.25 0 0 0-2.25-2.25H15a3 3 0 1 1-6 0H5.25A2.25 2.25 0 0 0 3 12m18 0v6a2.25 2.25 0 0 1-2.25 2.25H5.25A2.25 2.25 0 0 1 3 18v-6m18 0V9M3 12V9m18 0a2.25 2.25 0 0 0-2.25-2.25H5.25A2.25 2.25 0 0 0 3 9m18 0V6a2.25 2.25 0 0 0-2.25-2.25H5.25A2.25 2.25 0 0 0 3 6v3'
    ]
  },
  {
    id: 4,
    name: 'Perencanaan',
    link: '/planning',
    paths: ['/planning'],
    iconPaths: [
      'M12 6v6h4.5m4.5 0a9 9 0 1 1-18 0 9 9 0 0 1 18 0Z'
    ]
  }
]

const route = useRoute()
const isOpen = ref(true)
const toggleMenu = () => {
  isOpen.value = !isOpen.value
}
const isActive = (section) => section.paths.includes(route.path)
</script>

<template>
  <!-- Desktop Sidebar -->
  <aside
    :class="['hidden md:flex flex-col min-h-screen transition-all duration-300 border-r border-slate-800 bg-slate-950 text-slate-100', isOpen ? 'w-64' : 'w-20']">
    <div class="flex items-center justify-between gap-4 px-4 py-4 border-b border-slate-800">
      <div
        :class="['min-w-0 transition-all duration-300', isOpen ? 'flex items-center gap-3' : 'flex flex-col items-center gap-2']">
        <button v-if="!isOpen" @click="toggleMenu" :aria-label="'Buka menu'"
          class="inline-flex flex-none h-11 w-11 items-center justify-center rounded-2xl border border-slate-800 bg-slate-900 text-slate-100 hover:bg-slate-800 transition relative z-10">
          <span class="text-xl">☰</span>
        </button>
        <div class="flex h-11 w-11 items-center justify-center rounded-2xl bg-blue-600 text-base font-bold text-white">
          F
        </div>
        <div v-if="isOpen" class="overflow-hidden transition-all duration-300 min-w-0 max-w-full opacity-100">
          <h1 class="text-lg font-semibold">Finance</h1>
          <p class="text-sm text-slate-400">Panel Kontrol</p>
        </div>
      </div>
      <button v-if="isOpen" @click="toggleMenu" :aria-label="'Tutup menu'"
        class="inline-flex flex-none h-11 w-11 items-center justify-center rounded-2xl border border-slate-800 bg-slate-900 text-slate-100 hover:bg-slate-800 transition relative z-10">
        <span class="text-xl">×</span>
      </button>
    </div>

    <nav class="px-2 py-4">
      <ul class="space-y-2">
        <li v-for="section in sections" :key="section.id">
          <RouterLink :to="section.link" class="group flex items-center gap-3 rounded-2xl px-3 py-3 transition-colors"
            :class="isActive(section)
              ? 'bg-blue-600 text-white shadow-lg'
              : 'text-slate-200 hover:bg-slate-900 hover:text-white'">
            <span
              class="flex h-10 w-10 flex-none items-center justify-center rounded-2xl transition group-hover:bg-blue-600"
              :class="isActive(section) ? 'bg-blue-500 text-white' : 'bg-slate-800 text-slate-200'">
              <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.75"
                stroke="currentColor" class="h-5 w-5" aria-hidden="true">
                <path v-for="(d, idx) in section.iconPaths" :key="idx" stroke-linecap="round" stroke-linejoin="round"
                  :d="d" />
              </svg>
            </span>
            <span v-if="isOpen" class="whitespace-pre transition-all duration-300 opacity-100">
              {{ section.name }}
            </span>
          </RouterLink>
        </li>
      </ul>
    </nav>
  </aside>

  <!-- Mobile Bottom Navigation -->
  <nav
    class="md:hidden fixed bottom-0 left-0 right-0 z-50 bg-slate-950 border-t border-slate-800 grid grid-cols-4 gap-1 px-1 py-1 safe-area-inset-bottom">
    <RouterLink
      v-for="section in sections"
      :key="section.id"
      :to="section.link"
      class="flex flex-col items-center gap-1 px-1 py-2 rounded-xl transition min-w-0"
      :class="isActive(section) ? 'text-blue-400' : 'text-slate-400 hover:text-white'"
    >
      <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.75"
        stroke="currentColor" class="h-5 w-5 flex-none" aria-hidden="true">
        <path v-for="(d, idx) in section.iconPaths" :key="idx" stroke-linecap="round" stroke-linejoin="round"
          :d="d" />
      </svg>
      <span class="text-[11px] leading-tight truncate max-w-full">{{ section.name }}</span>
    </RouterLink>
  </nav>
</template>
