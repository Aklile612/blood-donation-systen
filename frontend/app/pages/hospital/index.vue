<template>
  <div class="space-y-8">
        <!-- Urgent Alert Banner -->
        <div v-if="urgentRequests.length > 0" class="bg-red-50 dark:bg-red-900/20 border border-red-200 dark:border-red-800 rounded-xl p-4 flex items-center gap-3">
          <span class="material-symbols-outlined text-red-600">warning</span>
          <div>
            <p class="text-sm font-semibold text-red-700 dark:text-red-400">Urgent Alert</p>
            <p class="text-sm text-red-600 dark:text-red-300">{{ urgentRequests.length }} critical blood request(s) pending — immediate action required.</p>
          </div>
        </div>

        <!-- Stats Cards -->
        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-5">
          <div v-for="stat in statsCards" :key="stat.label" class="bg-white dark:bg-slate-800/50 rounded-xl border border-slate-200 dark:border-slate-700/50 p-5">
            <div class="flex items-center justify-between mb-3">
              <span class="text-xs font-semibold uppercase tracking-wider text-slate-500">{{ stat.label }}</span>
              <div class="w-10 h-10 rounded-lg flex items-center justify-center" :class="stat.iconBg">
                <span class="material-symbols-outlined text-xl" :class="stat.iconColor">{{ stat.icon }}</span>
              </div>
            </div>
            <p class="text-3xl font-bold text-slate-800 dark:text-white">{{ stat.value }}</p>
            <p class="text-xs text-slate-500 mt-1">{{ stat.sub }}</p>
          </div>
        </div>

        <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
          <!-- Recent Blood Requests -->
          <div class="lg:col-span-2 bg-white dark:bg-slate-800/50 rounded-xl border border-slate-200 dark:border-slate-700/50">
            <div class="p-5 border-b border-slate-200 dark:border-slate-700/50 flex items-center justify-between">
              <h3 class="font-semibold text-slate-800 dark:text-white">Recent Blood Requests</h3>
              <NuxtLink to="/hospital/request-history" class="text-xs text-primary hover:underline font-medium">View All</NuxtLink>
            </div>
            <div class="overflow-x-auto">
              <table class="w-full text-sm">
                <thead>
                  <tr class="text-left text-xs text-slate-500 border-b border-slate-100 dark:border-slate-700/50">
                    <th class="p-4 font-medium">Blood Type</th>
                    <th class="p-4 font-medium">Quantity</th>
                    <th class="p-4 font-medium">Date</th>
                    <th class="p-4 font-medium">Status</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="req in recentRequests" :key="req.id" class="border-b border-slate-50 dark:border-slate-700/30 hover:bg-slate-50/50 dark:hover:bg-slate-700/20">
                    <td class="p-4">
                      <span class="inline-flex items-center justify-center w-10 h-10 rounded-lg bg-red-50 dark:bg-red-900/30 text-red-600 font-bold text-sm">{{ req.blood_type }}</span>
                    </td>
                    <td class="p-4 text-slate-700 dark:text-slate-300">{{ req.quantity }} units</td>
                    <td class="p-4 text-slate-500">{{ formatDate(req.request_date) }}</td>
                    <td class="p-4">
                      <span class="inline-flex px-2.5 py-1 rounded-full text-xs font-semibold" :class="statusClasses(req.status)">{{ req.status }}</span>
                    </td>
                  </tr>
                  <tr v-if="recentRequests.length === 0">
                    <td colspan="4" class="p-8 text-center text-slate-400">No recent requests</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>

          <!-- Quick Actions + Inventory Sidebar -->
          <div class="space-y-6">
            <!-- Quick Actions -->
            <div class="bg-white dark:bg-slate-800/50 rounded-xl border border-slate-200 dark:border-slate-700/50 p-5">
              <h3 class="font-semibold text-slate-800 dark:text-white mb-4">Quick Actions</h3>
              <div class="space-y-3">
                <NuxtLink to="/hospital/blood-request" class="flex items-center gap-3 p-3 rounded-lg bg-primary/5 hover:bg-primary/10 transition-colors text-primary">
                  <span class="material-symbols-outlined">add_circle</span>
                  <span class="text-sm font-medium">New Blood Request</span>
                </NuxtLink>
                <NuxtLink to="/hospital/transfusions" class="flex items-center gap-3 p-3 rounded-lg bg-blue-50 dark:bg-blue-900/20 hover:bg-blue-100 dark:hover:bg-blue-900/30 transition-colors text-blue-600">
                  <span class="material-symbols-outlined">vaccines</span>
                  <span class="text-sm font-medium">Log Transfusion</span>
                </NuxtLink>
                <NuxtLink to="/hospital/inventory" class="flex items-center gap-3 p-3 rounded-lg bg-emerald-50 dark:bg-emerald-900/20 hover:bg-emerald-100 dark:hover:bg-emerald-900/30 transition-colors text-emerald-600">
                  <span class="material-symbols-outlined">inventory_2</span>
                  <span class="text-sm font-medium">View Inventory</span>
                </NuxtLink>
              </div>
            </div>

            <!-- Inventory Status -->
            <div class="bg-white dark:bg-slate-800/50 rounded-xl border border-slate-200 dark:border-slate-700/50 p-5">
              <h3 class="font-semibold text-slate-800 dark:text-white mb-4">Inventory Status</h3>
              <div class="space-y-3">
                <div v-for="item in inventorySummary" :key="item.type" class="flex items-center justify-between p-3 rounded-lg bg-slate-50 dark:bg-slate-700/30">
                  <div class="flex items-center gap-3">
                    <span class="inline-flex items-center justify-center w-8 h-8 rounded bg-red-50 dark:bg-red-900/30 text-red-600 font-bold text-xs">{{ item.type }}</span>
                    <span class="text-sm text-slate-700 dark:text-slate-300">{{ item.type }}</span>
                  </div>
                  <span class="text-sm font-semibold" :class="item.units > 5 ? 'text-emerald-600' : item.units > 0 ? 'text-amber-600' : 'text-red-600'">
                    {{ item.units }} units
                  </span>
                </div>
                <p v-if="inventorySummary.length === 0" class="text-sm text-slate-400 text-center py-2">No inventory data</p>
              </div>
            </div>
          </div>
        </div>
  </div>
</template>

<script setup lang="ts">
definePageMeta({ layout: 'hospital', middleware: ['hospital-auth'] })

const { user } = useAuth()
const { query: gqlQuery } = useGraphql()
const { apiFetch } = useApi()

const loading = ref(true)
const recentRequests = ref<any[]>([])
const urgentRequests = ref<any[]>([])
const inventorySummary = ref<{ type: string; units: number }[]>([])

const totalActiveRequests = ref(0)
const totalApproved = ref(0)
const totalUnitsReceived = ref(0)
const totalTransfusions = ref(0)

const statsCards = computed(() => [
  {
    label: 'Active Requests',
    value: totalActiveRequests.value,
    icon: 'pending_actions',
    iconBg: 'bg-amber-50 dark:bg-amber-900/20',
    iconColor: 'text-amber-600',
    sub: 'Pending requests',
  },
  {
    label: 'Fulfilled',
    value: totalApproved.value,
    icon: 'check_circle',
    iconBg: 'bg-emerald-50 dark:bg-emerald-900/20',
    iconColor: 'text-emerald-600',
    sub: 'Fulfilled requests',
  },
  {
    label: 'Units Received',
    value: totalUnitsReceived.value,
    icon: 'bloodtype',
    iconBg: 'bg-blue-50 dark:bg-blue-900/20',
    iconColor: 'text-blue-600',
    sub: 'Total blood units',
  },
  {
    label: 'Transfusions',
    value: totalTransfusions.value,
    icon: 'vaccines',
    iconBg: 'bg-purple-50 dark:bg-purple-900/20',
    iconColor: 'text-purple-600',
    sub: 'Completed transfusions',
  },
])

function statusClasses(status: string) {
  switch (status?.toLowerCase()) {
    case 'fulfilled': return 'bg-emerald-50 dark:bg-emerald-900/30 text-emerald-700 dark:text-emerald-400'
    case 'pending': return 'bg-amber-50 dark:bg-amber-900/30 text-amber-700 dark:text-amber-400'
    case 'cancelled': return 'bg-red-50 dark:bg-red-900/30 text-red-700 dark:text-red-400'
    default: return 'bg-slate-100 dark:bg-slate-700 text-slate-600'
  }
}

function formatDate(d: string) {
  if (!d) return '—'
  return new Date(d).toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' })
}

async function fetchDashboard() {
  loading.value = true
  try {
    const workplaceId = user.value?.workplace_id

    // Fetch stats from GraphQL
    const data = await gqlQuery<any>(`
      query($hospitalId: uuid!) {
        active: blood_requests_aggregate(where: {hospital_id: {_eq: $hospitalId}, status: {_eq: "pending"}}) {
          aggregate { count }
        }
        fulfilled: blood_requests_aggregate(where: {hospital_id: {_eq: $hospitalId}, status: {_eq: "fulfilled"}}) {
          aggregate { count }
        }
        transfusions_aggregate(where: {hospital_id: {_eq: $hospitalId}}) {
          aggregate { count }
        }
        recent: blood_requests(where: {hospital_id: {_eq: $hospitalId}}, order_by: {request_date: desc}, limit: 5) {
          id blood_type quantity status request_date
        }
        urgent: blood_requests(where: {hospital_id: {_eq: $hospitalId}, status: {_eq: "pending"}}) {
          id blood_type quantity
        }
      }
    `, { hospitalId: workplaceId })

    totalActiveRequests.value = data.active?.aggregate?.count ?? 0
    totalApproved.value = data.fulfilled?.aggregate?.count ?? 0
    totalTransfusions.value = data.transfusions_aggregate?.aggregate?.count ?? 0
    recentRequests.value = data.recent ?? []
    urgentRequests.value = data.urgent ?? []

    // Fetch inventory from backend REST endpoint — returns { "O+": 2, ... }
    try {
      const inv = await apiFetch<Record<string, number>>('/hospital/inventory')
      if (inv && typeof inv === 'object' && !Array.isArray(inv)) {
        inventorySummary.value = Object.entries(inv).map(([type, units]) => ({ type, units }))
        totalUnitsReceived.value = Object.values(inv).reduce((sum, u) => sum + u, 0)
      } else if (Array.isArray(inv)) {
        inventorySummary.value = inv.map((i: any) => ({ type: i.blood_type, units: i.total_quantity ?? i.quantity ?? 0 }))
        totalUnitsReceived.value = inv.reduce((sum: number, i: any) => sum + (i.total_quantity ?? i.quantity ?? 0), 0)
      }
    } catch (e) {
      console.error('Failed to fetch inventory:', e)
    }
  } catch (e) {
    console.error('Failed to fetch dashboard:', e)
  } finally {
    loading.value = false
  }
}

onMounted(fetchDashboard)
</script>
<!-- gogreen-111 -->
