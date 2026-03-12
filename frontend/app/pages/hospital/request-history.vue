<template>
  <div class="space-y-8">
        <!-- Summary Cards -->
        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-5">
          <div v-for="stat in summaryCards" :key="stat.label" class="bg-white dark:bg-slate-800/50 rounded-xl border border-slate-200 dark:border-slate-700/50 p-5">
            <div class="flex items-center justify-between mb-3">
              <span class="text-xs font-semibold uppercase tracking-wider text-slate-500">{{ stat.label }}</span>
              <div class="w-10 h-10 rounded-lg flex items-center justify-center" :class="stat.iconBg">
                <span class="material-symbols-outlined text-xl" :class="stat.iconColor">{{ stat.icon }}</span>
              </div>
            </div>
            <p class="text-3xl font-bold text-slate-800 dark:text-white">{{ stat.value }}</p>
          </div>
        </div>

        <!-- Filters -->
        <div class="bg-white dark:bg-slate-800/50 rounded-xl border border-slate-200 dark:border-slate-700/50 p-5">
          <div class="flex flex-wrap gap-4 items-end">
            <div>
              <label class="block text-xs font-medium text-slate-500 mb-1.5">Blood Type</label>
              <select v-model="filters.blood_type" class="px-3 py-2 rounded-lg border border-slate-200 dark:border-slate-600 bg-white dark:bg-slate-700 text-sm focus:ring-2 focus:ring-primary/20 focus:border-primary outline-none">
                <option value="">All Types</option>
                <option v-for="bt in bloodTypes" :key="bt" :value="bt">{{ bt }}</option>
              </select>
            </div>
            <div>
              <label class="block text-xs font-medium text-slate-500 mb-1.5">Status</label>
              <select v-model="filters.status" class="px-3 py-2 rounded-lg border border-slate-200 dark:border-slate-600 bg-white dark:bg-slate-700 text-sm focus:ring-2 focus:ring-primary/20 focus:border-primary outline-none">
                <option value="">All Statuses</option>
                <option value="pending">Pending</option>
                <option value="approved">Approved</option>
                <option value="rejected">Rejected</option>
                <option value="fulfilled">Fulfilled</option>
              </select>
            </div>
            <button @click="resetFilters" class="px-4 py-2 text-sm text-slate-600 dark:text-slate-400 hover:text-primary border border-slate-200 dark:border-slate-600 rounded-lg transition-colors">
              Reset
            </button>
          </div>
        </div>

        <!-- Full History Table -->
        <div class="bg-white dark:bg-slate-800/50 rounded-xl border border-slate-200 dark:border-slate-700/50">
          <div class="p-5 border-b border-slate-200 dark:border-slate-700/50">
            <h3 class="font-semibold text-slate-800 dark:text-white">Request History</h3>
          </div>
          <div class="overflow-x-auto">
            <table class="w-full text-sm">
              <thead>
                <tr class="text-left text-xs text-slate-500 border-b border-slate-100 dark:border-slate-700/50">
                  <th class="p-4 font-medium">#</th>
                  <th class="p-4 font-medium">Blood Type</th>
                  <th class="p-4 font-medium">Quantity</th>
                  <th class="p-4 font-medium">Request Date</th>
                  <th class="p-4 font-medium">Status</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="(req, idx) in filteredRequests" :key="req.id" class="border-b border-slate-50 dark:border-slate-700/30 hover:bg-slate-50/50 dark:hover:bg-slate-700/20">
                  <td class="p-4 text-slate-500">{{ idx + 1 }}</td>
                  <td class="p-4">
                    <span class="inline-flex items-center justify-center w-10 h-10 rounded-lg bg-red-50 dark:bg-red-900/30 text-red-600 font-bold text-sm">{{ req.blood_type }}</span>
                  </td>
                  <td class="p-4 text-slate-700 dark:text-slate-300">{{ req.quantity }} units</td>
                  <td class="p-4 text-slate-500">{{ formatDate(req.request_date) }}</td>
                  <td class="p-4">
                    <span class="inline-flex px-2.5 py-1 rounded-full text-xs font-semibold" :class="statusClasses(req.status)">{{ req.status }}</span>
                  </td>
                </tr>
                <tr v-if="filteredRequests.length === 0">
                  <td colspan="5" class="p-8 text-center text-slate-400">No requests found</td>
                </tr>
              </tbody>
            </table>
          </div>

          <!-- Pagination -->
          <div v-if="totalPages > 1" class="p-4 border-t border-slate-200 dark:border-slate-700/50 flex items-center justify-between">
            <p class="text-xs text-slate-500">Showing {{ filteredRequests.length }} of {{ allRequests.length }} requests</p>
            <div class="flex gap-1">
              <button
                v-for="p in totalPages"
                :key="p"
                @click="currentPage = p"
                class="px-3 py-1 rounded text-xs font-medium transition-colors"
                :class="p === currentPage ? 'bg-primary text-white' : 'text-slate-600 hover:bg-slate-100 dark:hover:bg-slate-700'"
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

const { user } = useAuth()
const { query: gqlQuery } = useGraphql()

const bloodTypes = ['A+', 'A-', 'B+', 'B-', 'AB+', 'AB-', 'O+', 'O-']
const allRequests = ref<any[]>([])
const currentPage = ref(1)
const perPage = 10

const filters = reactive({
  blood_type: '',
  status: '',
})

const totalCount = ref(0)
const approvedCount = ref(0)
const pendingCount = ref(0)
const rejectedCount = ref(0)

const summaryCards = computed(() => [
  {
    label: 'Total Requests',
    value: totalCount.value,
    icon: 'description',
    iconBg: 'bg-blue-50 dark:bg-blue-900/20',
    iconColor: 'text-blue-600',
  },
  {
    label: 'Approved',
    value: approvedCount.value,
    icon: 'check_circle',
    iconBg: 'bg-emerald-50 dark:bg-emerald-900/20',
    iconColor: 'text-emerald-600',
  },
  {
    label: 'Pending',
    value: pendingCount.value,
    icon: 'pending',
    iconBg: 'bg-amber-50 dark:bg-amber-900/20',
    iconColor: 'text-amber-600',
  },
  {
    label: 'Rejected',
    value: rejectedCount.value,
    icon: 'cancel',
    iconBg: 'bg-red-50 dark:bg-red-900/20',
    iconColor: 'text-red-600',
  },
])

const filteredRequests = computed(() => {
  let result = allRequests.value
  if (filters.blood_type) result = result.filter(r => r.blood_type === filters.blood_type)
  if (filters.status) result = result.filter(r => r.status === filters.status)
  const start = (currentPage.value - 1) * perPage
  return result.slice(start, start + perPage)
})

const totalPages = computed(() => {
  let result = allRequests.value
  if (filters.blood_type) result = result.filter(r => r.blood_type === filters.blood_type)
  if (filters.status) result = result.filter(r => r.status === filters.status)
  return Math.max(1, Math.ceil(result.length / perPage))
})

function resetFilters() {
  filters.blood_type = ''
  filters.status = ''
  currentPage.value = 1
}

function statusClasses(status: string) {
  switch (status?.toLowerCase()) {
    case 'approved': return 'bg-emerald-50 dark:bg-emerald-900/30 text-emerald-700 dark:text-emerald-400'
    case 'pending': return 'bg-amber-50 dark:bg-amber-900/30 text-amber-700 dark:text-amber-400'
    case 'rejected': return 'bg-red-50 dark:bg-red-900/30 text-red-700 dark:text-red-400'
    case 'fulfilled': return 'bg-blue-50 dark:bg-blue-900/30 text-blue-700 dark:text-blue-400'
    default: return 'bg-slate-100 dark:bg-slate-700 text-slate-600'
  }
}

function formatDate(d: string) {
  if (!d) return '—'
  return new Date(d).toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' })
}

async function fetchHistory() {
  try {
    const data = await gqlQuery<any>(`
      query($hospitalId: uuid!) {
        blood_requests(where: {hospital_id: {_eq: $hospitalId}}, order_by: {request_date: desc}) {
          id blood_type quantity status request_date
        }
        total: blood_requests_aggregate(where: {hospital_id: {_eq: $hospitalId}}) { aggregate { count } }
        approved: blood_requests_aggregate(where: {hospital_id: {_eq: $hospitalId}, status: {_eq: "approved"}}) { aggregate { count } }
        pending: blood_requests_aggregate(where: {hospital_id: {_eq: $hospitalId}, status: {_eq: "pending"}}) { aggregate { count } }
        rejected: blood_requests_aggregate(where: {hospital_id: {_eq: $hospitalId}, status: {_eq: "rejected"}}) { aggregate { count } }
      }
    `, { hospitalId: user.value?.workplace_id })

    allRequests.value = data.blood_requests ?? []
    totalCount.value = data.total?.aggregate?.count ?? 0
    approvedCount.value = data.approved?.aggregate?.count ?? 0
    pendingCount.value = data.pending?.aggregate?.count ?? 0
    rejectedCount.value = data.rejected?.aggregate?.count ?? 0
  } catch (e) {
    console.error('Failed to fetch request history:', e)
  }
}

onMounted(fetchHistory)
</script>
