<template>
  <div class="space-y-8">
    
    <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
      <div class="bg-white dark:bg-slate-900 p-6 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm flex items-center gap-4">
        <div class="size-12 rounded-full bg-emerald-100/50 dark:bg-emerald-900/20 flex items-center justify-center">
          <span class="material-symbols-outlined text-emerald-600">check_circle</span>
        </div>
        <div>
          <p class="text-sm font-medium text-slate-500">Total Units Available</p>
          <h3 class="text-2xl font-bold">{{ totalUnits }}</h3>
        </div>
      </div>
      <div class="bg-white dark:bg-slate-900 p-6 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm flex items-center gap-4">
        <div class="size-12 rounded-full bg-amber-100/50 dark:bg-amber-900/20 flex items-center justify-center">
          <span class="material-symbols-outlined text-amber-600">warning</span>
        </div>
        <div>
          <p class="text-sm font-medium text-slate-500">Low Stock Types</p>
          <h3 class="text-2xl font-bold">{{ lowStockCount }}</h3>
        </div>
      </div>
      <div class="bg-white dark:bg-slate-900 p-6 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm flex items-center gap-4">
        <div class="size-12 rounded-full bg-slate-100 dark:bg-slate-800 flex items-center justify-center">
          <span class="material-symbols-outlined text-slate-500">inventory_2</span>
        </div>
        <div>
          <p class="text-sm font-medium text-slate-500">Blood Types Tracked</p>
          <h3 class="text-2xl font-bold">{{ inventory.length }}</h3>
        </div>
      </div>
    </div>

    
    <div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm overflow-hidden">
      
      <div class="p-4 border-b border-slate-200 dark:border-slate-800 flex flex-wrap gap-4 items-center justify-between">
        <div class="flex items-center gap-3 flex-1 min-w-[300px]">
          <div class="relative flex-1 max-w-md">
            <span class="material-symbols-outlined absolute left-3 top-1/2 -translate-y-1/2 text-slate-400 text-[20px]">search</span>
            <input
              v-model="search"
              class="w-full pl-10 pr-4 py-2 bg-slate-50 dark:bg-slate-800 border-slate-200 dark:border-slate-700 rounded-lg text-sm focus:ring-primary focus:border-primary"
              placeholder="Search by blood type..."
              type="text"
            />
          </div>
        </div>
        <select v-model="typeFilter" class="bg-slate-50 dark:bg-slate-800 border-slate-200 dark:border-slate-700 rounded-lg text-sm font-medium py-2 px-3 focus:ring-primary focus:border-primary">
          <option value="">All Blood Types</option>
          <option v-for="bt in bloodTypes" :key="bt" :value="bt">{{ bt }}</option>
        </select>
      </div>

      
      <div class="overflow-x-auto">
        <table class="w-full text-left border-collapse">
          <thead class="bg-slate-50 dark:bg-slate-800/50 text-slate-500 text-xs font-semibold uppercase tracking-wider">
            <tr>
              <th class="px-6 py-4">Blood Type</th>
              <th class="px-6 py-4">Quantity (Units)</th>
              <th class="px-6 py-4">Status</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-200 dark:divide-slate-800">
            <tr
              v-for="item in filteredInventory"
              :key="item.blood_type"
              :class="item.quantity < 10 ? 'bg-red-50/50 dark:bg-primary/5 border-l-4 border-l-primary' : ''"
              class="hover:bg-slate-50 dark:hover:bg-slate-800/50 transition-colors"
            >
              <td class="px-6 py-4">
                <div class="flex items-center gap-3">
                  <div class="size-9 rounded-lg bg-primary/10 flex items-center justify-center">
                    <span class="text-primary font-bold text-lg">{{ item.blood_type }}</span>
                  </div>
                  <span class="text-sm font-medium">{{ item.blood_type }}</span>
                </div>
              </td>
              <td class="px-6 py-4">
                <span class="text-lg font-bold">{{ item.quantity }}</span>
                <span class="text-slate-400 text-sm ml-1">units</span>
              </td>
              <td class="px-6 py-4">
                <span
                  class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-xs font-semibold"
                  :class="stockStatusClass(item.quantity)"
                >
                  <span class="size-1.5 rounded-full" :class="stockDotClass(item.quantity)"></span>
                  {{ stockLabel(item.quantity) }}
                </span>
              </td>
            </tr>
            <tr v-if="filteredInventory.length === 0">
              <td colspan="3" class="px-6 py-8 text-center text-slate-400">No inventory data found.</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
definePageMeta({ layout: 'staff', middleware: 'staff-auth' })

const { user } = useAuth()
const { query } = useGraphql()

const bloodTypes = ['A+', 'A-', 'B+', 'B-', 'O+', 'O-', 'AB+', 'AB-']
const search = ref('')
const typeFilter = ref('')
const inventory = ref<any[]>([])

const totalUnits = computed(() => inventory.value.reduce((s: number, i: any) => s + (i.quantity || 0), 0))
const lowStockCount = computed(() => inventory.value.filter((i: any) => i.quantity < 20).length)

const filteredInventory = computed(() => {
  return inventory.value.filter((i: any) => {
    if (typeFilter.value && i.blood_type !== typeFilter.value) return false
    if (search.value && !i.blood_type.toLowerCase().includes(search.value.toLowerCase())) return false
    return true
  })
})

function stockStatusClass(qty: number) {
  if (qty < 10) return 'bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-400'
  if (qty < 30) return 'bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-400'
  return 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-400'
}

function stockDotClass(qty: number) {
  if (qty < 10) return 'bg-red-500'
  if (qty < 30) return 'bg-amber-500'
  return 'bg-emerald-500'
}

function stockLabel(qty: number) {
  if (qty < 10) return 'Critical'
  if (qty < 30) return 'Low'
  return 'Available'
}

onMounted(async () => {
  if (!user.value?.workplace_id) return
  try {
    const data = await query<any>(`
      query($workplaceId: uuid!) {
        blood_inventory(
          where: {donation: {blood_bank_id: {_eq: $workplaceId}}}
          order_by: {blood_type: asc}
        ) {
          blood_type
          quantity
        }
      }
    `, { workplaceId: user.value.workplace_id })

   
    const rows: any[] = data.blood_inventory || []
    const grouped: Record<string, number> = {}
    for (const row of rows) {
      grouped[row.blood_type] = (grouped[row.blood_type] || 0) + (row.quantity || 0)
    }
    inventory.value = Object.entries(grouped).map(([blood_type, quantity]) => ({ blood_type, quantity }))
  } catch (e) {
    console.error('Inventory fetch error:', e)
  }
})
</script>
