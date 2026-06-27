<template>
  <div class="space-y-6">
    <!-- Summary Cards -->
    <div class="grid grid-cols-2 sm:grid-cols-4 gap-4">
      <div v-for="bt in bloodTypes" :key="bt" class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 p-4 shadow-sm">
        <div class="flex items-center justify-between mb-2">
          <span class="text-2xl font-extrabold text-primary">{{ bt }}</span>
          <span class="material-symbols-outlined text-primary/30 text-3xl">water_drop</span>
        </div>
        <p class="text-2xl font-bold">{{ getTotal(bt) }}</p>
        <p class="text-xs text-slate-400 mt-1">units available</p>
        <div class="mt-2 h-1.5 bg-slate-100 dark:bg-slate-800 rounded-full overflow-hidden">
          <div class="h-full rounded-full" :class="getTotal(bt) > 20 ? 'bg-emerald-500' : getTotal(bt) > 5 ? 'bg-amber-500' : 'bg-red-500'" :style="{ width: Math.min(100, (getTotal(bt) / 50) * 100) + '%' }"></div>
        </div>
      </div>
    </div>

    <!-- Filter -->
    <div class="flex flex-col sm:flex-row items-start sm:items-center gap-4">
      <select v-model="bankFilter" class="h-10 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 pl-3 pr-8 text-sm focus:ring-primary focus:border-primary">
        <option value="">All Blood Banks</option>
        <option v-for="b in bankNames" :key="b" :value="b">{{ b }}</option>
      </select>
      <select v-model="typeFilter" class="h-10 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 pl-3 pr-8 text-sm focus:ring-primary focus:border-primary">
        <option value="">All Blood Types</option>
        <option v-for="bt in bloodTypes" :key="bt" :value="bt">{{ bt }}</option>
      </select>
    </div>

    <!-- Inventory Table -->
    <div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm overflow-hidden">
      <div class="p-5 border-b border-slate-200 dark:border-slate-800">
        <h3 class="font-bold text-lg">Blood Inventory Details</h3>
        <p class="text-sm text-slate-500 mt-0.5">Aggregated inventory across all blood banks</p>
      </div>
      <div class="overflow-x-auto">
        <table class="w-full text-left border-collapse">
          <thead class="bg-slate-50 dark:bg-slate-800/50 text-slate-500 text-xs font-semibold uppercase tracking-wider">
            <tr>
              <th class="px-6 py-4">Blood Bank</th>
              <th class="px-4 py-4">Blood Type</th>
              <th class="px-4 py-4">Quantity (units)</th>
              <th class="px-4 py-4">Status</th>
              <th class="px-4 py-4">Last Updated</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100 dark:divide-slate-800 text-sm">
            <tr v-for="item in filteredInventory" :key="item.id" class="hover:bg-slate-50 dark:hover:bg-slate-800/50 transition-colors">
              <td class="px-6 py-4 font-medium">{{ item.donation?.blood_bank?.name || '—' }}</td>
              <td class="px-4 py-4">
                <span class="px-2 py-0.5 rounded bg-primary/10 text-primary font-bold text-xs">{{ item.blood_type }}</span>
              </td>
              <td class="px-4 py-4 font-semibold">{{ item.quantity }}</td>
              <td class="px-4 py-4">
                <span
                  class="px-2.5 py-0.5 rounded-full text-[11px] font-bold uppercase"
                  :class="item.quantity > 20 ? 'bg-emerald-100 text-emerald-700' : item.quantity > 5 ? 'bg-amber-100 text-amber-700' : 'bg-red-100 text-red-700'"
                >{{ item.quantity > 20 ? 'Sufficient' : item.quantity > 5 ? 'Low' : 'Critical' }}</span>
              </td>
              <td class="px-4 py-4 text-slate-400 text-xs">{{ formatDate(item.collection_date) }}</td>
            </tr>
            <tr v-if="filteredInventory.length === 0">
              <td colspan="5" class="px-6 py-8 text-center text-slate-400">No inventory data found.</td>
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

const inventory = ref<any[]>([])
const bankFilter = ref('')
const typeFilter = ref('')

const bloodTypes = ['A+', 'A-', 'B+', 'B-', 'AB+', 'AB-', 'O+', 'O-']

const bankNames = computed(() => {
  const names = new Set(inventory.value.map((i: any) => i.donation?.blood_bank?.name).filter(Boolean))
  return [...names].sort()
})

const filteredInventory = computed(() => {
  return inventory.value.filter((i: any) => {
    const matchBank = !bankFilter.value || i.donation?.blood_bank?.name === bankFilter.value
    const matchType = !typeFilter.value || i.blood_type === typeFilter.value
    return matchBank && matchType
  })
})

function getTotal(bt: string) {
  return inventory.value.filter((i: any) => i.blood_type === bt).reduce((sum: number, i: any) => sum + (i.quantity || 0), 0)
}

function formatDate(d: string) {
  if (!d) return '—'
  return new Date(d).toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' })
}

async function fetchInventory() {
  try {
    const data = await gqlQuery<any>(`
      query {
        blood_inventory(order_by: {blood_type: asc}) {
          id blood_type quantity collection_date
          donation {
            blood_bank { name }
          }
        }
      }
    `)
    inventory.value = data.blood_inventory || []
  } catch (e) {
    console.error('Failed to fetch inventory:', e)
  }
}

onMounted(fetchInventory)
</script>
<!-- gogreen-110 -->
