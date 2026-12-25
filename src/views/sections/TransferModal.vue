<script setup>
import { reactive, computed, watch } from 'vue'
import dayjs from 'dayjs'
import { BaseButton, FormFeatures, BaseInput, BaseSelect, BaseSheet } from '@packages/components'
import { Loading } from '@packages/utils/Loading.js'
import { Notification } from '@packages/utils/Notification.js'
import { createTransfer, getTransferByID, updateTransfer } from '@/DataService.js'

const props = defineProps({
  isOpen: {
    type: Boolean,
    default: false
  },
  accounts: {
    type: Array,
    default: () => []
  },
  editingId: {
    type: [Number, String],
    default: null
  }
})

const emit = defineEmits(['close', 'success'])

const loading = new Loading()
const notification = new Notification()
const token = localStorage.getItem('access_token')

const form = reactive({
  from_account_id: '',
  to_account_id: '',
  amount: '',
  admin_fee: 0,
  description: '',
  transaction_date: dayjs().format('YYYY-MM-DD')
})

const modalTitle = computed(() => (props.editingId ? 'Edit Transfer / Tarik Tunai' : 'Transfer / Tarik Tunai'))
const submitLabel = computed(() => (props.editingId ? 'Simpan Perubahan' : 'Kirim Transfer'))

const fromAccountOptions = computed(() => {
  return props.accounts.map(acc => ({
    value: acc.id,
    label: `${acc.account_name} (${formatCurrency(acc.balance)})`
  }))
})

const toAccountOptions = computed(() => {
  return props.accounts
    .filter(acc => String(acc.id) !== String(form.from_account_id))
    .map(acc => ({
      value: acc.id,
      label: `${acc.account_name} (${formatCurrency(acc.balance)})`
    }))
})

const selectedFromAccount = computed(() => {
  return props.accounts.find(a => String(a.id) === String(form.from_account_id))
})

const totalDeducted = computed(() => {
  const amountNum = Number(form.amount) || 0
  const feeNum = Number(form.admin_fee) || 0
  return amountNum + feeNum
})

const isBalanceSufficient = computed(() => {
  if (!selectedFromAccount.value) return true
  return Number(selectedFromAccount.value.balance) >= totalDeducted.value
})

const formatCurrency = (val) =>
  new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(Number(val) || 0)

watch([() => props.isOpen, () => props.editingId], async ([open, editId]) => {
  if (open) {
    if (editId) {
      loading.start({ label: 'Memuat data transfer...' })
      try {
        const transferData = await getTransferByID(token, editId)
        if (transferData) {
          form.from_account_id = transferData.from_account_id
          form.to_account_id = transferData.to_account_id
          form.amount = transferData.amount
          form.admin_fee = transferData.admin_fee || 0
          form.description = transferData.description || ''
          if (transferData.transaction_date) {
            form.transaction_date = dayjs(transferData.transaction_date).format('YYYY-MM-DD')
          }
        }
      } catch (err) {
        notification.showError(err?.message || 'Gagal memuat detail transfer')
      } finally {
        loading.stop()
      }
    } else {
      resetForm()
      if (props.accounts.length >= 2 && !form.from_account_id) {
        form.from_account_id = props.accounts[0].id
        form.to_account_id = props.accounts[1].id
      }
    }
  } else {
    resetForm()
  }
})

const resetForm = () => {
  form.from_account_id = ''
  form.to_account_id = ''
  form.amount = ''
  form.admin_fee = 0
  form.description = ''
  form.transaction_date = dayjs().format('YYYY-MM-DD')
}

const handleSubmit = async (event) => {
  if (!form.from_account_id) {
    notification.showError('Pilih Akun Asal')
    return
  }
  if (!form.to_account_id) {
    notification.showError('Pilih Akun Tujuan')
    return
  }
  if (String(form.from_account_id) === String(form.to_account_id)) {
    notification.showError('Akun Asal dan Akun Tujuan tidak boleh sama')
    return
  }
  if (!form.amount || Number(form.amount) <= 0) {
    notification.showError('Masukkan nominal transfer yang valid')
    return
  }
  if (!isBalanceSufficient.value) {
    notification.showError(`Saldo ${selectedFromAccount.value?.account_name || 'Akun Asal'} tidak mencukupi (Tersedia: ${formatCurrency(selectedFromAccount.value?.balance)})`)
    return
  }

  event.loading.start()
  try {
    const payload = {
      from_account_id: Number(form.from_account_id),
      to_account_id: Number(form.to_account_id),
      amount: Number(form.amount),
      admin_fee: Number(form.admin_fee) || 0,
      description: form.description || '',
      transaction_date: new Date(form.transaction_date).toISOString()
    }
    if (props.editingId) {
      await updateTransfer(token, props.editingId, payload)
      notification.showSuccess('Transfer berhasil diperbarui!')
    } else {
      await createTransfer(token, payload)
      notification.showSuccess('Transfer berhasil dilakukan!')
    }
    emit('success')
    emit('close')
  } catch (error) {
    notification.showError(error?.message || 'Gagal menyimpan transfer')
  } finally {
    event.loading.stop()
  }
}
</script>

<template>
  <BaseSheet
    :model-value="isOpen"
    :title="modalTitle"
    description="Pindahkan saldo antar akun milik Anda"
    size="lg"
    body-class="flex flex-1 flex-col overflow-hidden"
    @close="$emit('close')"
  >
    <!-- Form Body -->
    <FormFeatures @submit="handleSubmit" class="flex flex-1 flex-col overflow-hidden">
      <div class="flex-1 overflow-y-auto px-6 py-5 space-y-5">
        <!-- Akun Asal & Akun Tujuan -->
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <div>
            <label class="mb-1 block text-xs font-semibold uppercase tracking-wider text-slate-500">Akun Asal (Keluar)</label>
            <BaseSelect v-model="form.from_account_id" :options="fromAccountOptions" placeholder="Pilih Akun Asal" />
          </div>
          <div>
            <label class="mb-1 block text-xs font-semibold uppercase tracking-wider text-slate-500">Akun Tujuan (Masuk)</label>
            <BaseSelect v-model="form.to_account_id" :options="toAccountOptions" placeholder="Pilih Akun Tujuan" />
          </div>
        </div>

        <!-- Nominal & Admin Fee -->
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <div>
            <label class="mb-1 block text-xs font-semibold uppercase tracking-wider text-slate-500">Nominal Transfer (Rp)</label>
            <BaseInput v-model="form.amount" type="number" placeholder="Contoh: 500000" min="1" step="any" required />
          </div>
          <div>
            <label class="mb-1 block text-xs font-semibold uppercase tracking-wider text-slate-500">Biaya Admin (Opsional)</label>
            <BaseInput v-model="form.admin_fee" type="number" placeholder="Contoh: 2500" min="0" step="any" />
          </div>
        </div>

        <!-- Tanggal & Catatan -->
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <div>
            <label class="mb-1 block text-xs font-semibold uppercase tracking-wider text-slate-500">Tanggal</label>
            <BaseInput v-model="form.transaction_date" type="date" required />
          </div>
          <div>
            <label class="mb-1 block text-xs font-semibold uppercase tracking-wider text-slate-500">Catatan / Keterangan</label>
            <BaseInput v-model="form.description" type="text" placeholder="Misal: Tarik tunai di ATM BCA" />
          </div>
        </div>

        <!-- Info Summary Box -->
        <div v-if="form.amount" class="rounded-xl border p-3 text-sm transition-all" :class="isBalanceSufficient ? 'border-blue-100 bg-blue-50/50 text-blue-900' : 'border-red-200 bg-red-50 text-red-800'">
          <div class="flex items-center justify-between font-medium">
            <span>Total Potongan Saldo Asal:</span>
            <span class="font-bold">{{ formatCurrency(totalDeducted) }}</span>
          </div>
          <div v-if="form.admin_fee > 0" class="mt-1 flex items-center justify-between text-xs opacity-80">
            <span>(Nominal {{ formatCurrency(form.amount) }} + Fee {{ formatCurrency(form.admin_fee) }})</span>
          </div>
          <div v-if="!isBalanceSufficient" class="mt-2 text-xs font-semibold text-red-600">
            ⚠️ Saldo akun asal tidak mencukupi (Tersedia: {{ formatCurrency(selectedFromAccount?.balance) }})
          </div>
        </div>
      </div>

      <!-- Action Buttons -->
      <div class="shrink-0 border-t border-slate-200 bg-white px-6 py-4 flex flex-col gap-3 sm:flex-row sm:justify-end">
        <button type="button" @click="$emit('close')" class="w-full rounded-xl border border-slate-300 bg-white px-4 py-3 text-sm font-semibold text-slate-700 transition hover:bg-slate-50 sm:w-auto">
          Batal
        </button>
        <BaseButton type="submit" :disabled="!isBalanceSufficient" buttonClass="w-full inline-flex items-center justify-center space-x-2 rounded-xl bg-blue-600 px-4 py-3 text-sm font-semibold text-white transition hover:bg-blue-700 disabled:opacity-50 sm:w-auto">
          <span>{{ submitLabel }}</span>
        </BaseButton>
      </div>
    </FormFeatures>
  </BaseSheet>
</template>
