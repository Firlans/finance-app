<script setup>
import { ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { ToggleFeature } from '@packages/components'
import CategoriesSection from './sections/CategoriesSection.vue'
import ProfileSection from './sections/ProfileSection.vue'

const route = useRoute()
const tabs = [
  { value: 'categories', label: 'Kategori' },
  { value: 'profile', label: 'Profil' }
]
const validTabValues = tabs.map((tab) => tab.value)
const activeTab = ref(
  validTabValues.includes(route.query.tab) ? route.query.tab : 'categories'
)

watch(
  () => route.query.tab,
  (tab) => {
    if (validTabValues.includes(tab)) {
      activeTab.value = tab
    }
  }
)
</script>

<template>
  <section class="space-y-6">
    <div>
      <h1 class="text-2xl font-semibold text-slate-900">Pengaturan</h1>
      <p class="text-slate-600 mt-1">Kelola kategori transaksi dan informasi profil akun Anda.</p>
    </div>

    <div class="w-full md:max-w-md">
      <ToggleFeature
        v-model="activeTab"
        :options="tabs"
      />
    </div>

    <CategoriesSection v-if="activeTab === 'categories'" />
    <ProfileSection v-if="activeTab === 'profile'" />
  </section>
</template>
