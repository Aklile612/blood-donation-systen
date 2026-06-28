<template>
  <div class="space-y-6">
    <!-- KPI Cards -->
    <div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
      <div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 p-5 shadow-sm">
        <div class="flex items-center gap-3 mb-3">
          <div class="size-10 rounded-lg bg-primary/10 flex items-center justify-center">
            <span class="material-symbols-outlined text-primary">water_drop</span>
          </div>
          <p class="text-sm font-semibold text-slate-500">Total Donations</p>
        </div>
        <p class="text-3xl font-extrabold">{{ stats.totalDonations }}</p>
      </div>
      <div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 p-5 shadow-sm">
        <div class="flex items-center gap-3 mb-3">
          <div class="size-10 rounded-lg bg-emerald-100 dark:bg-emerald-900/30 flex items-center justify-center">
            <span class="material-symbols-outlined text-emerald-600">check_circle</span>
          </div>
          <p class="text-sm font-semibold text-slate-500">Approved</p>
        </div>
        <p class="text-3xl font-extrabold text-emerald-600">{{ stats.approved }}</p>
      </div>
      <div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 p-5 shadow-sm">
        <div class="flex items-center gap-3 mb-3">
          <div class="size-10 rounded-lg bg-amber-100 dark:bg-amber-900/30 flex items-center justify-center">
            <span class="material-symbols-outlined text-amber-600">schedule</span>
          </div>
          <p class="text-sm font-semibold text-slate-500">Pending</p>
        </div>
        <p class="text-3xl font-extrabold text-amber-600">{{ stats.booked }}</p>
      </div>
      <div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 p-5 shadow-sm">
        <div class="flex items-center gap-3 mb-3">
          <div class="size-10 rounded-lg bg-blue-100 dark:bg-blue-900/30 flex items-center justify-center">
            <span class="material-symbols-outlined text-blue-600">science</span>
          </div>
          <p class="text-sm font-semibold text-slate-500">Tested</p>
        </div>
        <p class="text-3xl font-extrabold text-blue-600">{{ stats.tested }}</p>
      </div>
    </div>

    <!-- Charts Section -->
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
      <!-- Donations by Blood Type -->
      <div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm p-6">
        <h3 class="font-bold text-lg mb-4">Donations by Blood Type</h3>
        <div class="space-y-3">
          <div v-for="bt in bloodTypes" :key="bt" class="flex items-center gap-3">
            <span class="w-10 text-sm font-bold text-primary">{{ bt }}</span>
            <div class="flex-1 h-6 bg-slate-100 dark:bg-slate-800 rounded-full overflow-hidden">
              <div
                class="h-full bg-gradient-to-r from-primary to-red-400 rounded-full transition-all duration-500"
                :style="{ width: getBarWidth(bt) + '%' }"
              ></div>
            </div>
            <span class="w-10 text-right text-sm font-semibold">{{ getDonationCount(bt) }}</span>
          </div>
        </div>
      </div>

      <!-- Donations by Status -->
      <div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm p-6">
        <h3 class="font-bold text-lg mb-4">Donation Status Breakdown</h3>
        <div class="space-y-4">
          <div v-for="s in statusBreakdown" :key="s.status" class="flex items-center gap-3">
            <span
              class="px-2.5 py-0.5 rounded-full text-[11px] font-bold uppercase w-20 text-center"
              :class="statusColor(s.status)"
            >{{ s.status }}</span>
            <div class="flex-1 h-6 bg-slate-100 dark:bg-slate-800 rounded-full overflow-hidden">
              <div
                class="h-full rounded-full transition-all duration-500"
                :class="statusBarColor(s.status)"
                :style="{ width: (stats.totalDonations ? (s.count / stats.totalDonations) * 100 : 0) + '%' }"
              ></div>
            </div>
            <span class="w-10 text-right text-sm font-semibold">{{ s.count }}</span>
          </div>
        </div>
      </div>
    </div>

    <!-- Blood Bank Performance -->
    <div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm overflow-hidden">
      <div class="p-5 border-b border-slate-200 dark:border-slate-800">
        <h3 class="font-bold text-lg">Blood Bank Inventory Summary</h3>
        <p class="text-sm text-slate-500 mt-0.5">Inventory levels per blood bank</p>
      </div>
      <div class="overflow-x-auto">
        <table class="w-full text-left border-collapse">
          <thead class="bg-slate-50 dark:bg-slate-800/50 text-slate-500 text-xs font-semibold uppercase tracking-wider">
            <tr>
              <th class="px-6 py-4">Blood Bank</th>
              <th v-for="bt in bloodTypes" :key="bt" class="px-3 py-4 text-center">{{ bt }}</th>
              <th class="px-4 py-4 text-center">Total</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100 dark:divide-slate-800 text-sm">
            <tr v-for="bank in bankSummary" :key="bank.name" class="hover:bg-slate-50 dark:hover:bg-slate-800/50 transition-colors">
              <td class="px-6 py-4 font-medium">{{ bank.name }}</td>
              <td v-for="bt in bloodTypes" :key="bt" class="px-3 py-4 text-center">
                <span
                  class="inline-flex items-center justify-center size-8 rounded-lg text-xs font-bold"
                  :class="(bank.types[bt] || 0) > 10 ? 'bg-emerald-100 text-emerald-700' : (bank.types[bt] || 0) > 0 ? 'bg-amber-100 text-amber-700' : 'bg-slate-100 text-slate-400'"
                >{{ bank.types[bt] || 0 }}</span>
              </td>
              <td class="px-4 py-4 text-center font-bold">{{ bank.total }}</td>
            </tr>
            <tr v-if="bankSummary.length === 0">
              <td :colspan="bloodTypes.length + 2" class="px-6 py-8 text-center text-slate-400">No data available.</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
definePageMeta({ layout: 'admin', middleware: 'admin-auth' })

const { query: gqlQuery } = useGraphql()

const bloodTypes = ['A+', 'A-', 'B+', 'B-', 'AB+', 'AB-', 'O+', 'O-']
const donations = ref<any[]>([])
const inventory = ref<any[]>([])

const stats = computed(() => {
  const total = donations.value.length
  const approved = donations.value.filter((d: any) => d.status === 'approved').length
  const booked = donations.value.filter((d: any) => d.status === 'booked').length
  const tested = donations.value.filter((d: any) => d.status === 'tested').length
  return { totalDonations: total, approved, booked, tested }
})

const statusBreakdown = computed(() => {
  const counts: Record<string, number> = {}
  donations.value.forEach((d: any) => {
    counts[d.status] = (counts[d.status] || 0) + 1
  })
  return Object.entries(counts).map(([status, count]) => ({ status, count })).sort((a, b) => b.count - a.count)
})

const donationsByType = computed(() => {
  const counts: Record<string, number> = {}
  donations.value.forEach((d: any) => {
    const bt = d.donor?.blood_type
    if (bt) counts[bt] = (counts[bt] || 0) + 1
  })
  return counts
})

const bankSummary = computed(() => {
  const banks: Record<string, { name: string; types: Record<string, number>; total: number }> = {}
  inventory.value.forEach((i: any) => {
    const name = i.donation?.blood_bank?.name || 'Unknown'
    if (!banks[name]) banks[name] = { name, types: {}, total: 0 }
    banks[name].types[i.blood_type] = (banks[name].types[i.blood_type] || 0) + (i.quantity || 0)
    banks[name].total += i.quantity || 0
  })
  return Object.values(banks).sort((a, b) => b.total - a.total)
})

function getDonationCount(bt: string) {
  return donationsByType.value[bt] || 0
}

function getBarWidth(bt: string) {
  const max = Math.max(...Object.values(donationsByType.value), 1)
  return (getDonationCount(bt) / max) * 100
}

function statusColor(status: string) {
  const map: Record<string, string> = {
    booked: 'bg-amber-100 text-amber-700',
    approved: 'bg-emerald-100 text-emerald-700',
    donated: 'bg-blue-100 text-blue-700',
    tested: 'bg-purple-100 text-purple-700',
    rejected: 'bg-red-100 text-red-700',
  }
  return map[status] || 'bg-slate-100 text-slate-500'
}

function statusBarColor(status: string) {
  const map: Record<string, string> = {
    booked: 'bg-amber-500',
    approved: 'bg-emerald-500',
    donated: 'bg-blue-500',
    tested: 'bg-purple-500',
    rejected: 'bg-red-500',
  }
  return map[status] || 'bg-slate-400'
}

async function fetchReports() {
  try {
    const data = await gqlQuery<any>(`
      query {
        donations(order_by: {appointment_date: desc}) {
          id status appointment_date
          donor { blood_type }
        }
        blood_inventory {
          id blood_type quantity
          donation {
            blood_bank { name }
          }
        }
      }
    `)
    donations.value = data.donations || []
    inventory.value = data.blood_inventory || []
  } catch (e) {
    console.error('Failed to fetch reports:', e)
  }
}

onMounted(fetchReports)
</script>
<!-- gogreen-34 -->
<!-- gogreen-115 -->
