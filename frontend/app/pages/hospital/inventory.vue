<template>
  <div class="space-y-8">
        <!-- Summary Cards -->
        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-5">
          <div v-for="stat in statsCards" :key="stat.label" class="bg-white dark:bg-slate-800/50 rounded-xl border border-slate-200 dark:border-slate-700/50 p-5">
            <div class="flex items-center justify-between mb-3">
              <span class="text-xs font-semibold uppercase tracking-wider text-slate-500">{{ stat.label }}</span>
              <div class="w-10 h-10 rounded-lg flex items-center justify-center" :class="stat.iconBg">
                <span class="material-symbols-outlined text-xl" :class="stat.iconColor">{{ stat.icon }}</span>
              </div>
            </div>
            <p class="text-3xl font-bold text-slate-800 dark:text-white">{{ stat.value }}</p>
          </div>
        </div>

        <!-- Filter -->
        <div class="flex gap-2 flex-wrap">
          <button
            v-for="bt in ['All', ...bloodTypes]"
            :key="bt"
            @click="filterType = bt === 'All' ? '' : bt"
            class="px-4 py-2 rounded-lg text-sm font-medium transition-colors"
            :class="(bt === 'All' && !filterType) || filterType === bt
              ? 'bg-primary text-white'
              : 'bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-400 hover:bg-primary/5 hover:text-primary'"
          >
            {{ bt }}
          </button>
        </div>

        <!-- Inventory Grid -->
        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-5">
          <div
            v-for="item in filteredInventory"
            :key="item.type"
            class="bg-white dark:bg-slate-800/50 rounded-xl border border-slate-200 dark:border-slate-700/50 p-5"
          >
            <div class="flex items-center gap-3 mb-4">
              <span class="inline-flex items-center justify-center w-12 h-12 rounded-xl bg-red-50 dark:bg-red-900/30 text-red-600 font-bold text-lg">{{ item.type }}</span>
              <div>
                <p class="text-sm font-semibold text-slate-700 dark:text-slate-300">{{ item.type }}</p>
                <p class="text-xs text-slate-400">Blood Type</p>
              </div>
            </div>
            <div class="space-y-2">
              <div class="flex justify-between text-sm">
                <span class="text-slate-500">Available Units</span>
                <span class="font-semibold" :class="item.units > 5 ? 'text-emerald-600' : item.units > 0 ? 'text-amber-600' : 'text-red-600'">
                  {{ item.units }}
                </span>
              </div>
              <!-- Progress bar -->
              <div class="w-full bg-slate-100 dark:bg-slate-700 rounded-full h-2">
                <div
                  class="h-2 rounded-full transition-all"
                  :class="item.units > 5 ? 'bg-emerald-500' : item.units > 0 ? 'bg-amber-500' : 'bg-red-500'"
                  :style="{ width: `${Math.min(100, (item.units / maxUnits) * 100)}%` }"
                ></div>
              </div>
              <p class="text-xs text-slate-400">
                <span v-if="item.units <= 0" class="text-red-500 font-medium">Out of stock</span>
                <span v-else-if="item.units <= 5" class="text-amber-500 font-medium">Low stock</span>
                <span v-else class="text-emerald-500 font-medium">Adequate</span>
              </p>
            </div>
          </div>
          <div v-if="filteredInventory.length === 0" class="col-span-full text-center py-12 text-slate-400">
            <span class="material-symbols-outlined text-4xl block mb-2">inventory_2</span>
            <p class="text-sm">No inventory data available</p>
          </div>
        </div>

        <!-- Detailed Inventory Table -->
        <div class="bg-white dark:bg-slate-800/50 rounded-xl border border-slate-200 dark:border-slate-700/50">
          <div class="p-5 border-b border-slate-200 dark:border-slate-700/50">
            <h3 class="font-semibold text-slate-800 dark:text-white">Detailed Inventory</h3>
          </div>
          <div class="overflow-x-auto">
            <table class="w-full text-sm">
              <thead>
                <tr class="text-left text-xs text-slate-500 border-b border-slate-100 dark:border-slate-700/50">
                  <th class="p-4 font-medium">Blood Type</th>
                  <th class="p-4 font-medium">Quantity</th>
                  <th class="p-4 font-medium">Collection Date</th>
                  <th class="p-4 font-medium">Expiry Date</th>
                  <th class="p-4 font-medium">Status</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="unit in paginatedUnits" :key="unit.id" class="border-b border-slate-50 dark:border-slate-700/30 hover:bg-slate-50/50 dark:hover:bg-slate-700/20">
                  <td class="p-4">
                    <span class="inline-flex items-center justify-center w-10 h-10 rounded-lg bg-red-50 dark:bg-red-900/30 text-red-600 font-bold text-sm">{{ unit.blood_type }}</span>
                  </td>
                  <td class="p-4 text-slate-700 dark:text-slate-300">{{ unit.quantity }} units</td>
                  <td class="p-4 text-slate-500">{{ formatDate(unit.collection_date) }}</td>
                  <td class="p-4 text-slate-500">{{ formatDate(unit.expiry_date) }}</td>
                  <td class="p-4">
                    <span class="inline-flex px-2.5 py-1 rounded-full text-xs font-semibold" :class="unit.is_safe ? 'bg-emerald-50 dark:bg-emerald-900/30 text-emerald-700 dark:text-emerald-400' : 'bg-red-50 dark:bg-red-900/30 text-red-700 dark:text-red-400'">
                      {{ unit.is_safe ? 'Safe' : 'Flagged' }}
                    </span>
                  </td>
                </tr>
                <tr v-if="allUnits.length === 0">
                  <td colspan="5" class="p-8 text-center text-slate-400">No blood units found</td>
                </tr>
              </tbody>
            </table>
          </div>
          <div v-if="unitsTotalPages > 1" class="p-4 border-t border-slate-200 dark:border-slate-700/50 flex items-center justify-between">
            <p class="text-xs text-slate-500">Page {{ unitsPage }} of {{ unitsTotalPages }}</p>
            <div class="flex gap-1">
              <button
                v-for="p in unitsTotalPages"
                :key="p"
                @click="unitsPage = p"
                class="px-3 py-1 rounded text-xs font-medium transition-colors"
                :class="p === unitsPage ? 'bg-primary text-white' : 'text-slate-600 hover:bg-slate-100 dark:hover:bg-slate-700'"
              >
                {{ p }}
              </button>
            </div>
          </div>
        </div>
  </div>
</template>

<script setup lang="ts">
definePageMeta({ layout: 'hospital', middleware: ['hospital-auth'] })

const { apiFetch } = useApi()
const { query: gqlQuery } = useGraphql()

const bloodTypes = ['A+', 'A-', 'B+', 'B-', 'AB+', 'AB-', 'O+', 'O-']
const filterType = ref('')
const inventorySummary = ref<{ type: string; units: number }[]>([])
const allUnits = ref<any[]>([])
const unitsPage = ref(1)
const perPage = 10

const totalUnits = computed(() => inventorySummary.value.reduce((s, i) => s + i.units, 0))
const safeUnits = computed(() => allUnits.value.filter(u => u.is_safe).length)
const expiringSoon = computed(() => {
  const week = Date.now() + 7 * 24 * 60 * 60 * 1000
  return allUnits.value.filter(u => u.expiry_date && new Date(u.expiry_date).getTime() <= week && new Date(u.expiry_date).getTime() > Date.now()).length
})
const bloodTypesCount = computed(() => new Set(inventorySummary.value.filter(i => i.units > 0).map(i => i.type)).size)

const statsCards = computed(() => [
  { label: 'Total Units', value: totalUnits.value, icon: 'inventory_2', iconBg: 'bg-blue-50 dark:bg-blue-900/20', iconColor: 'text-blue-600' },
  { label: 'Safe Units', value: safeUnits.value, icon: 'verified', iconBg: 'bg-emerald-50 dark:bg-emerald-900/20', iconColor: 'text-emerald-600' },
  { label: 'Expiring Soon', value: expiringSoon.value, icon: 'schedule', iconBg: 'bg-amber-50 dark:bg-amber-900/20', iconColor: 'text-amber-600' },
  { label: 'Blood Types', value: bloodTypesCount.value, icon: 'bloodtype', iconBg: 'bg-purple-50 dark:bg-purple-900/20', iconColor: 'text-purple-600' },
])

const maxUnits = computed(() => Math.max(1, ...inventorySummary.value.map(i => i.units)))

const filteredInventory = computed(() => {
  if (!filterType.value) return inventorySummary.value
  return inventorySummary.value.filter(i => i.type === filterType.value)
})

const filteredUnits = computed(() => {
  if (!filterType.value) return allUnits.value
  return allUnits.value.filter(u => u.blood_type === filterType.value)
})

const paginatedUnits = computed(() => {
  const start = (unitsPage.value - 1) * perPage
  return filteredUnits.value.slice(start, start + perPage)
})

const unitsTotalPages = computed(() => Math.max(1, Math.ceil(filteredUnits.value.length / perPage)))

function formatDate(d: string) {
  if (!d) return '—'
  return new Date(d).toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' })
}

async function fetchInventory() {
  // Fetch grouped inventory from REST endpoint — returns { "O+": 2, "A-": 1, ... }
  try {
    const inv = await apiFetch<Record<string, number>>('/hospital/inventory')
    if (inv && typeof inv === 'object' && !Array.isArray(inv)) {
      inventorySummary.value = Object.entries(inv).map(([type, units]) => ({ type, units }))
    } else if (Array.isArray(inv)) {
      inventorySummary.value = inv.map((i: any) => ({ type: i.blood_type, units: i.total_quantity ?? i.quantity ?? 0 }))
    }
  } catch (e) {
    console.error('Failed to fetch inventory summary:', e)
  }

  // Fetch detailed units from GraphQL
  try {
    const data = await gqlQuery<any>(`
      query {
        blood_inventory(order_by: {expiry_date: asc}) {
          id blood_type quantity collection_date expiry_date is_safe donation_id
        }
      }
    `)
    allUnits.value = data.blood_inventory ?? []
  } catch (e) {
    console.error('Failed to fetch blood inventory:', e)
  }
}

onMounted(fetchInventory)
</script>
