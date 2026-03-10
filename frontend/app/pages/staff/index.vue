<template>
  <div class="space-y-8">
    <!-- Stat Cards -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
      <div class="bg-white dark:bg-slate-900 p-6 rounded-xl shadow-sm border border-slate-100 dark:border-slate-800">
        <div class="flex items-center justify-between mb-4">
          <div class="p-2 bg-blue-50 dark:bg-blue-900/20 rounded-lg text-blue-600">
            <span class="material-symbols-outlined">water_drop</span>
          </div>
        </div>
        <p class="text-slate-500 text-sm font-medium">Total Units Collected</p>
        <h3 class="text-3xl font-bold mt-1">{{ stats.totalDonations }}</h3>
      </div>
      <div class="bg-white dark:bg-slate-900 p-6 rounded-xl shadow-sm border border-slate-100 dark:border-slate-800">
        <div class="flex items-center justify-between mb-4">
          <div class="p-2 bg-primary/10 rounded-lg text-primary">
            <span class="material-symbols-outlined">warning</span>
          </div>
        </div>
        <p class="text-slate-500 text-sm font-medium">Unsafe Units</p>
        <h3 class="text-3xl font-bold mt-1">{{ stats.unsafeUnits }}</h3>
      </div>
      <div class="bg-white dark:bg-slate-900 p-6 rounded-xl shadow-sm border border-slate-100 dark:border-slate-800">
        <div class="flex items-center justify-between mb-4">
          <div class="p-2 bg-amber-50 dark:bg-amber-900/20 rounded-lg text-amber-600">
            <span class="material-symbols-outlined">calendar_month</span>
          </div>
        </div>
        <p class="text-slate-500 text-sm font-medium">Booked Appointments</p>
        <h3 class="text-3xl font-bold mt-1">{{ stats.bookedAppointments }}</h3>
      </div>
      <div class="bg-white dark:bg-slate-900 p-6 rounded-xl shadow-sm border border-slate-100 dark:border-slate-800">
        <div class="flex items-center justify-between mb-4">
          <div class="p-2 bg-emerald-50 dark:bg-emerald-900/20 rounded-lg text-emerald-600">
            <span class="material-symbols-outlined">group</span>
          </div>
        </div>
        <p class="text-slate-500 text-sm font-medium">Registered Donors</p>
        <h3 class="text-3xl font-bold mt-1">{{ stats.registeredDonors }}</h3>
      </div>
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-3 gap-8">
      <div class="lg:col-span-2 space-y-6">
        <!-- Quick Actions -->
        <div class="bg-white dark:bg-slate-900 p-6 rounded-xl border border-slate-100 dark:border-slate-800">
          <h4 class="font-bold text-lg mb-4">Quick Actions</h4>
          <div class="flex flex-wrap gap-4">
            <NuxtLink to="/staff/donors" class="flex items-center gap-2 px-6 py-3 bg-primary text-white font-bold rounded-lg hover:bg-primary/90 transition-all shadow-md shadow-primary/20">
              <span class="material-symbols-outlined">add_circle</span>
              Record Walk-in Donation
            </NuxtLink>
            <NuxtLink to="/staff/health-checks" class="flex items-center gap-2 px-6 py-3 bg-white border-2 border-primary text-primary font-bold rounded-lg hover:bg-primary/5 transition-all">
              <span class="material-symbols-outlined">stethoscope</span>
              Health Screening
            </NuxtLink>
            <NuxtLink to="/staff/inventory" class="flex items-center gap-2 px-6 py-3 bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-200 font-bold rounded-lg hover:bg-slate-200 dark:hover:bg-slate-700 transition-all">
              <span class="material-symbols-outlined">inventory_2</span>
              View Inventory
            </NuxtLink>
          </div>
        </div>

        <!-- Recent Donations Table -->
        <div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-100 dark:border-slate-800 overflow-hidden">
          <div class="p-6 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between">
            <h4 class="font-bold text-lg">Recent Donations</h4>
            <NuxtLink to="/staff/donors" class="text-sm text-primary font-semibold hover:underline">View All</NuxtLink>
          </div>
          <div class="overflow-x-auto">
            <table class="w-full text-left">
              <thead class="bg-slate-50 dark:bg-slate-800/50 text-xs font-bold text-slate-500 uppercase tracking-wider">
                <tr>
                  <th class="px-6 py-3">Donor</th>
                  <th class="px-6 py-3">Blood Type</th>
                  <th class="px-6 py-3">Date</th>
                  <th class="px-6 py-3">Status</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-slate-100 dark:divide-slate-800 text-sm">
                <tr v-for="d in recentDonations" :key="d.id" class="hover:bg-slate-50 dark:hover:bg-slate-800/30 transition-colors">
                  <td class="px-6 py-4 font-medium">{{ d.donor?.user?.full_name || 'Unknown' }}</td>
                  <td class="px-6 py-4">
                    <span class="px-2 py-1 bg-primary/10 text-primary rounded font-bold text-xs">{{ d.donor?.blood_type || '—' }}</span>
                  </td>
                  <td class="px-6 py-4 text-slate-500">{{ formatDate(d.donation_date) }}</td>
                  <td class="px-6 py-4">
                    <span
                      class="px-2.5 py-0.5 rounded-full text-xs font-bold"
                      :class="statusClass(d.status)"
                    >
                      {{ d.status }}
                    </span>
                  </td>
                </tr>
                <tr v-if="recentDonations.length === 0">
                  <td colspan="4" class="px-6 py-8 text-center text-slate-400">No recent donations.</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>

      <div class="space-y-8">
        <!-- Stock by Blood Type -->
        <div class="bg-white dark:bg-slate-900 p-6 rounded-xl border border-slate-100 dark:border-slate-800">
          <h4 class="font-bold text-lg mb-6">Stock by Blood Type</h4>
          <div class="space-y-4">
            <div v-for="bt in bloodStock" :key="bt.blood_type" class="space-y-1">
              <div class="flex justify-between text-sm font-medium">
                <span>{{ bt.blood_type }}</span>
                <span>{{ bt.quantity }} Units</span>
              </div>
              <div class="w-full bg-slate-100 dark:bg-slate-800 h-2 rounded-full overflow-hidden">
                <div
                  class="h-full rounded-full transition-all"
                  :class="bt.quantity < 20 ? 'bg-primary' : bt.quantity < 50 ? 'bg-amber-500' : 'bg-primary'"
                  :style="{ width: `${Math.min(100, (bt.quantity / maxStock) * 100)}%` }"
                ></div>
              </div>
            </div>
            <div v-if="bloodStock.length === 0" class="text-sm text-slate-400 text-center py-4">No inventory data</div>
          </div>
          <NuxtLink to="/staff/inventory" class="block w-full mt-6 py-2 text-sm text-primary font-bold text-center hover:underline">View Full Inventory</NuxtLink>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
definePageMeta({ layout: 'staff', middleware: 'staff-auth' })

const { user } = useAuth()
const { query } = useGraphql()

const stats = ref({ totalDonations: 0, unsafeUnits: 0, bookedAppointments: 0, registeredDonors: 0 })
const recentDonations = ref<any[]>([])
const bloodStock = ref<any[]>([])

const maxStock = computed(() => {
  if (bloodStock.value.length === 0) return 100
  return Math.max(...bloodStock.value.map((b: any) => b.quantity), 1)
})

function formatDate(d: string) {
  if (!d) return '—'
  return new Date(d).toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' })
}

function statusClass(status: string) {
  switch (status) {
    case 'approved': return 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-400'
    case 'booked': return 'bg-blue-100 text-blue-700 dark:bg-blue-900/30 dark:text-blue-400'
    case 'testing': return 'bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-400'
    case 'rejected': return 'bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-400'
    default: return 'bg-slate-100 text-slate-600'
  }
}

onMounted(async () => {
  if (!user.value?.id) return
  try {
    const data = await query<any>(`
      query($workplaceId: uuid!) {
        donations_aggregate(where: {blood_bank_id: {_eq: $workplaceId}}) {
          aggregate { count }
        }
        unsafe: health_checks_aggregate(where: {is_safe: {_eq: false}, donation: {blood_bank_id: {_eq: $workplaceId}}}) {
          aggregate { count }
        }
        booked: donations_aggregate(where: {blood_bank_id: {_eq: $workplaceId}, status: {_eq: "booked"}}) {
          aggregate { count }
        }
        donors_aggregate {
          aggregate { count }
        }
        donations(where: {blood_bank_id: {_eq: $workplaceId}}, order_by: {donation_date: desc}, limit: 5) {
          id
          donation_date
          status
          donor {
            blood_type
            user { full_name }
          }
        }
        blood_inventory(where: {donation: {blood_bank_id: {_eq: $workplaceId}}}) {
          blood_type
          quantity
        }
      }
    `, { workplaceId: user.value.workplace_id })

    stats.value = {
      totalDonations: data.donations_aggregate?.aggregate?.count ?? 0,
      unsafeUnits: data.unsafe?.aggregate?.count ?? 0,
      bookedAppointments: data.booked?.aggregate?.count ?? 0,
      registeredDonors: data.donors_aggregate?.aggregate?.count ?? 0,
    }
    recentDonations.value = data.donations || []
    bloodStock.value = data.blood_inventory || []
  } catch (e) {
    console.error('Dashboard fetch error:', e)
  }
})
</script>
