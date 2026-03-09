<template>
  <div class="space-y-8">
    <div>
      <h1 class="text-3xl font-bold text-slate-900 dark:text-white mb-2">Donation History</h1>
      <p class="text-slate-500 dark:text-slate-400 text-lg">Track all your past blood donations and see how your contributions saved lives.</p>
    </div>

    <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
      <div class="bg-white dark:bg-slate-800/50 p-6 rounded-xl border border-slate-200 dark:border-slate-700 flex justify-between items-start">
        <div>
          <p class="text-slate-500 dark:text-slate-400 text-sm font-medium mb-1">Total Donations</p>
          <h3 class="text-3xl font-bold text-slate-900 dark:text-white">{{ totalCount }}</h3>
        </div>
        <div class="bg-primary/10 p-2 rounded-lg text-primary">
          <span class="material-symbols-outlined">analytics</span>
        </div>
      </div>
      <div class="bg-white dark:bg-slate-800/50 p-6 rounded-xl border border-slate-200 dark:border-slate-700 flex justify-between items-start">
        <div>
          <p class="text-slate-500 dark:text-slate-400 text-sm font-medium mb-1">Approved</p>
          <h3 class="text-3xl font-bold text-slate-900 dark:text-white">{{ approvedCount }}</h3>
        </div>
        <div class="bg-green-100 dark:bg-green-900/30 p-2 rounded-lg text-green-600">
          <span class="material-symbols-outlined filled-icon">favorite</span>
        </div>
      </div>
      <div class="bg-white dark:bg-slate-800/50 p-6 rounded-xl border border-slate-200 dark:border-slate-700 flex justify-between items-start">
        <div>
          <p class="text-slate-500 dark:text-slate-400 text-sm font-medium mb-1">Next Eligibility</p>
          <h3 class="text-3xl font-bold text-slate-900 dark:text-white">{{ daysLeft > 0 ? daysLeft + ' Days' : 'Eligible' }}</h3>
        </div>
        <div class="bg-blue-100 dark:bg-blue-900/30 p-2 rounded-lg text-blue-600">
          <span class="material-symbols-outlined">calendar_today</span>
        </div>
      </div>
    </div>

    <div class="flex flex-col md:flex-row gap-4 items-center justify-between">
      <div class="flex flex-wrap gap-3 w-full md:w-auto">
        <div class="relative min-w-[160px]">
          <select v-model="filterStatus" class="w-full bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-lg text-sm px-4 py-2.5 appearance-none focus:ring-primary focus:border-primary">
            <option value="">All Status</option>
            <option value="approved">Approved</option>
            <option value="booked">Booked</option>
            <option value="testing">Testing</option>
            <option value="rejected">Rejected</option>
          </select>
        </div>
      </div>
      <div class="relative w-full md:w-80">
        <span class="material-symbols-outlined absolute left-3 top-2.5 text-slate-400">search</span>
        <input
          v-model="searchQuery"
          class="w-full bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-lg text-sm pl-10 pr-4 py-2.5 focus:ring-primary focus:border-primary"
          placeholder="Search donations..."
          type="text"
        />
      </div>
    </div>

    <div class="bg-white dark:bg-slate-800 shadow-sm rounded-xl border border-slate-200 dark:border-slate-700 overflow-hidden">
      <table class="w-full text-left border-collapse">
        <thead>
          <tr class="bg-slate-50 dark:bg-slate-700/50">
            <th class="px-6 py-4 text-xs font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">Date</th>
            <th class="px-6 py-4 text-xs font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">Location</th>
            <th class="px-6 py-4 text-xs font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">Status</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-100 dark:divide-slate-700">
          <tr
            v-for="d in filteredDonations"
            :key="d.id"
            class="hover:bg-slate-50 dark:hover:bg-slate-700/30 transition-colors"
          >
            <td class="px-6 py-4 text-sm font-medium text-slate-900 dark:text-white">{{ formatDate(d.donation_date) }}</td>
            <td class="px-6 py-4 text-sm text-slate-600 dark:text-slate-300">{{ d.blood_bank?.name || 'N/A' }}</td>
            <td class="px-6 py-4">
              <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium" :class="statusClass(d.status)">
                {{ d.status }}
              </span>
            </td>
          </tr>
          <tr v-if="filteredDonations.length === 0">
            <td colspan="3" class="px-6 py-8 text-center text-slate-400">No donations found.</td>
          </tr>
        </tbody>
      </table>
      <div class="px-6 py-4 border-t border-slate-100 dark:border-slate-700 flex items-center justify-between">
        <p class="text-sm text-slate-500 dark:text-slate-400">Showing {{ filteredDonations.length }} of {{ donations.length }} donations</p>
      </div>
    </div>

    <div class="bg-red-50 dark:bg-red-950/20 border border-primary rounded-xl p-6 flex flex-col md:flex-row items-center justify-between gap-6 shadow-sm">
      <div class="flex items-center gap-4">
        <div class="w-12 h-12 bg-primary/20 rounded-full flex items-center justify-center text-primary">
          <span class="material-symbols-outlined text-3xl">celebration</span>
        </div>
        <div>
          <h4 class="text-lg font-bold text-slate-900 dark:text-white">You're almost ready!</h4>
          <p class="text-slate-600 dark:text-slate-300">Schedule your next donation and help save 3 lives.</p>
        </div>
      </div>
      <NuxtLink to="/donor/appointments" class="bg-primary hover:bg-primary/90 text-white font-bold py-3 px-8 rounded-lg transition-transform active:scale-95 shadow-lg shadow-primary/25 whitespace-nowrap">
        Book Appointment
      </NuxtLink>
    </div>
  </div>
</template>

<script setup lang="ts">
definePageMeta({ layout: 'donor', middleware: 'auth' })

const { user } = useAuth()
const { query } = useGraphql()
const { apiFetch } = useApi()

const donations = ref<any[]>([])
const totalCount = ref(0)
const approvedCount = ref(0)
const daysLeft = ref(0)
const filterStatus = ref('')
const searchQuery = ref('')

const filteredDonations = computed(() => {
  let results = donations.value
  if (filterStatus.value) {
    results = results.filter(d => d.status === filterStatus.value)
  }
  if (searchQuery.value) {
    const q = searchQuery.value.toLowerCase()
    results = results.filter(d => d.blood_bank?.name?.toLowerCase().includes(q) || d.status.toLowerCase().includes(q))
  }
  return results
})

const formatDate = (d: string) => {
  if (!d) return '—'
  return new Date(d).toLocaleDateString('en-US', { year: 'numeric', month: 'short', day: 'numeric' })
}

const statusClass = (status: string) => {
  const map: Record<string, string> = {
    approved: 'bg-green-100 text-green-800 dark:bg-green-900/40 dark:text-green-300',
    completed: 'bg-green-100 text-green-800 dark:bg-green-900/40 dark:text-green-300',
    booked: 'bg-blue-100 text-blue-800 dark:bg-blue-900/40 dark:text-blue-300',
    testing: 'bg-yellow-100 text-orange-800 dark:bg-yellow-900/40 dark:text-orange-300',
    rejected: 'bg-red-100 text-red-800 dark:bg-red-900/40 dark:text-red-300',
  }
  return map[status] || 'bg-slate-100 text-slate-700'
}

onMounted(async () => {
  if (!user.value?.id) return
  try {
    const data = await query<any>(`
      query($userId: uuid!) {
        donations(where: {donor: {user_id: {_eq: $userId}}}, order_by: {donation_date: desc}) {
          id
          donation_date
          status
          blood_bank {
            name
          }
        }
        total: donations_aggregate(where: {donor: {user_id: {_eq: $userId}}}) {
          aggregate { count }
        }
        approved: donations_aggregate(where: {donor: {user_id: {_eq: $userId}}, status: {_eq: "approved"}}) {
          aggregate { count }
        }
      }
    `, { userId: user.value.id })

    donations.value = data.donations || []
    totalCount.value = data.total?.aggregate?.count || 0
    approvedCount.value = data.approved?.aggregate?.count || 0

    // Use the backend eligibility endpoint
    try {
      const elig = await apiFetch<{ days_left: number }>('/donors/eligibility')
      daysLeft.value = elig.days_left
    } catch (e) {
      console.error('Eligibility fetch error:', e)
    }
  } catch (e) {
    console.error('History fetch error:', e)
  }
})
</script>
