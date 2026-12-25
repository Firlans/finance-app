<script setup>
import { ref } from 'vue'
import { ToggleFeature } from '@packages/components'
import AccountsSection from './sections/AccountsSection.vue'
import LoansSection from './sections/LoansSection.vue'

const activeTab = ref('accounts')
const tabs = [
  { value: 'accounts', label: 'Akun' },
  { value: 'loans', label: 'Hutang' }
]
</script>

<template>
  <section class="space-y-6">
    <div>
      <h1 class="text-2xl font-semibold text-slate-900">Dompet</h1>
      <p class="text-slate-600 mt-1">Kelola akun saldo, transfer, dan catatan hutang Anda.</p>
    </div>

    <div class="w-full md:max-w-md">
      <ToggleFeature
        v-model="activeTab"
        :options="tabs"
      />
    </div>

    <AccountsSection v-if="activeTab === 'accounts'" />
    <LoansSection v-if="activeTab === 'loans'" />
  </section>
</template>
