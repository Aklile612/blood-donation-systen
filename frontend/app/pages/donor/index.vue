<template>
  <div class="space-y-6">
    <div v-if="emergencyAlert" class="bg-primary/5 border border-primary/20 rounded-xl p-4 flex items-center justify-between animate-pulse">
      <div class="flex items-center gap-3 text-primary">
        <span class="material-symbols-outlined">campaign</span>
        <span class="font-semibold">{{ emergencyAlert }}</span>
      </div>
      <NuxtLink to="/donor/appointments" class="bg-primary text-white px-4 py-1.5 rounded-lg text-sm font-bold hover:bg-primary/90 transition-colors">
        Donate Now
      </NuxtLink>
    </div>

    <div class="relative overflow-hidden bg-primary rounded-2xl p-10 text-white shadow-xl shadow-primary/20">
      <div class="relative z-10">
        <h2 class="text-3xl font-bold mb-2">Hello {{ user?.full_name || 'Donor' }}, thank you for saving {{ livesCount }} lives!</h2>
        <p class="text-white/70 text-lg max-w-lg mb-6">Your contributions are making a massive impact in our community. Keep up the amazing work!</p>
        <NuxtLink to="/donor/history" class="bg-white text-primary px-6 py-2 rounded-lg font-bold hover:bg-background-light transition-colors inline-block">
          View Impact
        </NuxtLink>
      </div>
      <div class="absolute top-0 right-0 w-64 h-64 bg-white/10 rounded-full -mr-20 -mt-20 blur-3xl"></div>
      <div class="absolute bottom-0 right-20 w-48 h-48 bg-white/10 rounded-full -mb-10 blur-2xl"></div>
    </div>

    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
      <div class="bg-white dark:bg-background-dark p-6 rounded-xl border border-slate-100 dark:border-slate-800 shadow-sm flex flex-col gap-2">
        <span class="text-slate-500 dark:text-slate-400 text-sm font-medium">Total Donations</span>
        <div class="flex items-center justify-between">
          <span class="text-3xl font-bold">{{ stats.totalDonations }}</span>
          <div class="w-10 h-10 rounded-full bg-primary/10 flex items-center justify-center text-primary">
            <span class="material-symbols-outlined">volunteer_activism</span>
          </div>
        </div>
      </div>

      <div class="bg-white dark:bg-background-dark p-6 rounded-xl border border-slate-100 dark:border-slate-800 shadow-sm flex flex-col gap-2">
        <span class="text-slate-500 dark:text-slate-400 text-sm font-medium">Next Donation</span>
        <div class="flex items-center justify-between">
          <span class="text-3xl font-bold">{{ stats.daysUntilEligible > 0 ? stats.daysUntilEligible + ' Days' : 'Eligible' }}</span>
          <div class="w-10 h-10 rounded-full bg-blue-500/10 flex items-center justify-center text-blue-500">
            <span class="material-symbols-outlined">schedule</span>
          </div>
        </div>
      </div>

      <div class="bg-white dark:bg-background-dark p-6 rounded-xl border border-slate-100 dark:border-slate-800 shadow-sm flex flex-col gap-2">
        <span class="text-slate-500 dark:text-slate-400 text-sm font-medium">Blood Type</span>
        <div class="flex items-center justify-between">
          <span class="text-3xl font-bold">{{ donorBloodType || '—' }}</span>
          <div class="w-10 h-10 rounded-full bg-emerald-500/10 flex items-center justify-center text-emerald-500">
            <span class="material-symbols-outlined">water_drop</span>
          </div>
        </div>
      </div>

      <div class="bg-white dark:bg-background-dark p-6 rounded-xl border border-slate-100 dark:border-slate-800 shadow-sm flex flex-col gap-2">
        <span class="text-slate-500 dark:text-slate-400 text-sm font-medium">Active Bookings</span>
        <div class="flex items-center justify-between">
          <span class="text-3xl font-bold">{{ stats.activeBookings }}</span>
          <div class="w-10 h-10 rounded-full bg-amber-500/10 flex items-center justify-center text-amber-500">
            <span class="material-symbols-outlined">bookmark</span>
          </div>
        </div>
      </div>
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
      <div class="bg-white dark:bg-background-dark p-6 rounded-xl border border-slate-100 dark:border-slate-800 shadow-sm">
        <div class="flex items-center justify-between mb-8">
          <h3 class="text-lg font-bold">Eligibility Status</h3>
          <NuxtLink to="/donor/eligibility" class="text-primary text-sm font-semibold">View Details</NuxtLink>
        </div>
        <div class="flex items-center gap-10">
          <div class="relative w-40 h-40">
            <svg class="w-full h-full transform -rotate-90">
              <circle class="text-slate-100 dark:text-slate-800" cx="80" cy="80" fill="transparent" r="70" stroke="currentColor" stroke-width="12" />
              <circle class="text-primary" cx="80" cy="80" fill="transparent" r="70" stroke="currentColor" :stroke-dasharray="440" :stroke-dashoffset="440 - (440 * eligibilityPercent / 100)" stroke-width="12" />
            </svg>
            <div class="absolute inset-0 flex flex-col items-center justify-center">
              <span class="text-3xl font-bold">{{ eligibilityPercent }}%</span>
              <span class="text-xs text-slate-500 uppercase font-bold tracking-tight">Ready</span>
            </div>
          </div>
          <div class="flex-1 space-y-4">
            <div class="flex flex-col gap-1">
              <p class="text-sm font-semibold">{{ eligibilityPercent >= 100 ? 'You are eligible!' : 'Almost there!' }}</p>
              <p class="text-xs text-slate-500">
                {{ stats.daysUntilEligible > 0
                  ? `You need to wait ${stats.daysUntilEligible} more days to be fully eligible.`
                  : 'You are fully eligible to donate blood again.' }}
              </p>
            </div>
          </div>
        </div>
      </div>

      <div class="bg-white dark:bg-background-dark p-6 rounded-xl border border-slate-100 dark:border-slate-800 shadow-sm">
        <div class="flex items-center justify-between mb-6">
          <h3 class="text-lg font-bold">Latest Test Vitals</h3>
          <span class="text-xs text-slate-400">{{ latestTestDate }}</span>
        </div>
        <div class="grid grid-cols-3 gap-4">
          <div class="p-4 bg-slate-50 dark:bg-slate-800/50 rounded-lg text-center">
            <p class="text-xs text-slate-500 mb-1">Hemoglobin</p>
            <p class="text-xl font-bold text-slate-800 dark:text-slate-100">{{ latestVitals.hemoglobin || '—' }}</p>
            <p class="text-[10px] font-bold uppercase mt-1" :class="latestVitals.hemoglobin >= 12.5 ? 'text-emerald-500' : 'text-amber-500'">
              {{ latestVitals.hemoglobin >= 12.5 ? 'Normal' : 'Low' }}
            </p>
          </div>
          <div class="p-4 bg-slate-50 dark:bg-slate-800/50 rounded-lg text-center">
            <p class="text-xs text-slate-500 mb-1">Blood Pressure</p>
            <p class="text-xl font-bold text-slate-800 dark:text-slate-100">{{ latestVitals.blood_pressure || '—' }}</p>
            <p class="text-[10px] text-emerald-500 font-bold uppercase mt-1">{{ latestVitals.blood_pressure ? 'Recorded' : '—' }}</p>
          </div>
          <div class="p-4 bg-slate-50 dark:bg-slate-800/50 rounded-lg text-center">
            <p class="text-xs text-slate-500 mb-1">Screening</p>
            <p class="text-xl font-bold text-slate-800 dark:text-slate-100">{{ latestVitals.is_safe ? '✓' : '—' }}</p>
            <p class="text-[10px] font-bold uppercase mt-1" :class="latestVitals.is_safe ? 'text-emerald-500' : 'text-slate-400'">
              {{ latestVitals.is_safe ? 'Clear' : 'Pending' }}
            </p>
          </div>
        </div>
        <NuxtLink to="/donor/test-results" class="block w-full mt-6 py-2.5 border border-primary/20 text-primary rounded-lg text-sm font-bold hover:bg-primary/5 transition-all text-center">
          View Full Lab Results
        </NuxtLink>
      </div>
    </div>

    <div class="bg-white dark:bg-background-dark rounded-xl border border-slate-100 dark:border-slate-800 shadow-sm overflow-hidden">
      <div class="p-6 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between">
        <h3 class="text-lg font-bold">Recent Donations</h3>
        <NuxtLink to="/donor/history" class="flex items-center gap-1 text-sm text-primary font-medium">
          View All
          <span class="material-symbols-outlined text-sm">arrow_forward</span>
        </NuxtLink>
      </div>
      <div class="overflow-x-auto">
        <table class="w-full text-left">
          <thead class="bg-slate-50 dark:bg-slate-800/50">
            <tr>
              <th class="px-6 py-4 text-xs font-bold text-slate-500 uppercase tracking-wider">Date</th>
              <th class="px-6 py-4 text-xs font-bold text-slate-500 uppercase tracking-wider">Location</th>
              <th class="px-6 py-4 text-xs font-bold text-slate-500 uppercase tracking-wider">Status</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100 dark:divide-slate-800">
            <tr v-for="d in recentDonations" :key="d.id">
              <td class="px-6 py-4">
                <span class="font-semibold">{{ formatDate(d.donation_date) }}</span>
              </td>
              <td class="px-6 py-4 text-sm">{{ d.blood_bank?.name || 'N/A' }}</td>
              <td class="px-6 py-4">
                <span
                  class="px-3 py-1 text-xs font-bold rounded-full"
                  :class="statusClass(d.status)"
                >
                  {{ d.status }}
                </span>
              </td>
            </tr>
            <tr v-if="recentDonations.length === 0">
              <td colspan="3" class="px-6 py-8 text-center text-slate-400">No donations yet. Book your first appointment!</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
definePageMeta({ layout: 'donor', middleware: 'auth' })

const { user } = useAuth()
const { query } = useGraphql()
const { apiFetch } = useApi()

const donorBloodType = useState<string>('donor_blood_type', () => '')
const eligibilityDate = useState<string>('eligibility_date', () => '')

const stats = reactive({
  totalDonations: 0,
  daysUntilEligible: 0,
  activeBookings: 0,
})

const emergencyAlert = ref('')
const latestTestDate = ref('')
const latestVitals = reactive({ hemoglobin: 0, blood_pressure: '', is_safe: false })
const recentDonations = ref<any[]>([])
const livesCount = computed(() => Math.floor(stats.totalDonations * 3))
const eligibilityPercent = computed(() => {
  if (stats.daysUntilEligible <= 0) return 100
  return Math.min(100, Math.round(((90 - stats.daysUntilEligible) / 90) * 100))
})

const formatDate = (d: string) => {
  if (!d) return '—'
  return new Date(d).toLocaleDateString('en-US', { year: 'numeric', month: 'short', day: 'numeric' })
}

const statusClass = (status: string) => {
  const map: Record<string, string> = {
    approved: 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-400',
    completed: 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-400',
    booked: 'bg-blue-100 text-blue-700 dark:bg-blue-900/30 dark:text-blue-400',
    testing: 'bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-400',
    rejected: 'bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-400',
  }
  return map[status] || 'bg-slate-100 text-slate-700'
}

onMounted(async () => {
  if (!user.value?.id) return
  try {
    const data = await query<any>(`
      query($userId: uuid!) {
        donors(where: {user_id: {_eq: $userId}}, limit: 1) {
          id
          blood_type
          last_donation_date
        }
        donations(where: {donor: {user_id: {_eq: $userId}}}, order_by: {donation_date: desc}, limit: 5) {
          id
          donation_date
          status
          blood_bank {
            name
          }
        }
        donations_aggregate(where: {donor: {user_id: {_eq: $userId}}}) {
          aggregate {
            count
          }
        }
        booked: donations_aggregate(where: {donor: {user_id: {_eq: $userId}}, status: {_eq: "booked"}}) {
          aggregate {
            count
          }
        }
        health_checks(where: {donation: {donor: {user_id: {_eq: $userId}}}}, limit: 1) {
          hemoglobin
          blood_pressure
          is_safe
          donation { donation_date }
        }
        notifications(where: {user_id: {_eq: $userId}}, order_by: {sent_at: desc}, limit: 1) {
          content
        }
      }
    `, { userId: user.value.id })

    if (data.donors?.[0]) {
      donorBloodType.value = data.donors[0].blood_type || ''
    }

    recentDonations.value = data.donations || []
    stats.totalDonations = data.donations_aggregate?.aggregate?.count || 0
    stats.activeBookings = data.booked?.aggregate?.count || 0

    // Use the backend eligibility endpoint for accurate days left
    try {
      const elig = await apiFetch<{ can_donate: boolean; message: string; days_left: number }>('/donors/eligibility')
      stats.daysUntilEligible = elig.days_left
      if (elig.days_left > 0) {
        const eligible = new Date(Date.now() + elig.days_left * 24 * 60 * 60 * 1000)
        eligibilityDate.value = eligible.toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' })
      }
    } catch (e) {
      console.error('Eligibility fetch error:', e)
    }

    if (data.health_checks?.[0]) {
      latestVitals.hemoglobin = data.health_checks[0].hemoglobin
      latestVitals.blood_pressure = data.health_checks[0].blood_pressure
      latestVitals.is_safe = data.health_checks[0].is_safe
      latestTestDate.value = formatDate(data.health_checks[0].donation?.donation_date)
    }

    if (data.notifications?.[0]) {
      emergencyAlert.value = data.notifications[0].content
    }
  } catch (e) {
    console.error('Dashboard fetch error:', e)
  }
})
</script>
<!-- gogreen-144 -->
<!-- gogreen-146 -->
