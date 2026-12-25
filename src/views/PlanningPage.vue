<script setup>
import { ref } from 'vue'
import { ToggleFeature } from '@packages/components'
import BudgetsSection from './sections/BudgetsSection.vue'
import GoalsSection from './sections/GoalsSection.vue'

const activeTab = ref('budgets')
const tabs = [
  { value: 'budgets', label: 'Budget' },
  { value: 'goals', label: 'Goals' }
]
</script>

<template>
  <section class="space-y-6">
    <div>
      <h1 class="text-2xl font-semibold text-slate-900">Perencanaan</h1>
      <p class="text-slate-600 mt-1">Atur batas anggaran dan pantau target tabungan Anda.</p>
    </div>

    <div class="w-full md:max-w-md">
      <ToggleFeature
        v-model="activeTab"
        :options="tabs"
      />
    </div>

    <BudgetsSection v-if="activeTab === 'budgets'" />
    <GoalsSection v-if="activeTab === 'goals'" />
  </section>
</template>
