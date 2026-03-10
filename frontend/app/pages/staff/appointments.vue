<template>
  <div class="space-y-8">
    <!-- Summary Cards -->
    <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
      <div class="bg-white dark:bg-slate-900 p-6 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm flex items-center gap-5">
        <div class="size-12 rounded-full bg-blue-50 dark:bg-blue-900/20 flex items-center justify-center text-blue-600">
          <span class="material-symbols-outlined text-3xl">today</span>
        </div>
        <div>
          <p class="text-slate-500 text-sm font-medium">Total Booked</p>
          <h3 class="text-2xl font-bold">{{ stats.total }}</h3>
        </div>
      </div>
      <div class="bg-white dark:bg-slate-900 p-6 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm flex items-center gap-5">
        <div class="size-12 rounded-full bg-emerald-50 dark:bg-emerald-900/20 flex items-center justify-center text-emerald-600">
          <span class="material-symbols-outlined text-3xl">schedule</span>
        </div>
        <div>
          <p class="text-slate-500 text-sm font-medium">Upcoming</p>
          <h3 class="text-2xl font-bold">{{ stats.upcoming }}</h3>
        </div>
      </div>
      <div class="bg-red-50 dark:bg-red-900/10 p-6 rounded-xl border border-red-100 dark:border-red-900/30 shadow-sm flex items-center gap-5">
        <div class="size-12 rounded-full bg-white dark:bg-slate-900 flex items-center justify-center text-primary border border-red-100 dark:border-red-900/30">
          <span class="material-symbols-outlined text-3xl">check_circle</span>
        </div>
        <div>
          <p class="text-primary/70 text-sm font-medium">Processed</p>
          <h3 class="text-2xl font-bold text-primary">{{ stats.processed }}</h3>
        </div>
      </div>
    </div>

    <!-- Appointments Table -->
    <div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm overflow-hidden">
      <!-- Filters -->
      <div class="p-4 border-b border-slate-200 dark:border-slate-800 flex flex-wrap items-center gap-4">
        <div class="relative flex-1 max-w-sm">
          <span class="material-symbols-outlined absolute left-3 top-1/2 -translate-y-1/2 text-slate-400 text-lg">search</span>
          <input
            v-model="search"
            class="w-full pl-10 pr-4 py-2 border border-slate-200 dark:border-slate-800 rounded-lg bg-white dark:bg-slate-900 text-sm focus:ring-primary focus:border-primary"
            placeholder="Search donor name..."
            type="text"
          />
        </div>
        <select v-model="statusFilter" class="border border-slate-200 dark:border-slate-800 rounded-lg bg-white dark:bg-slate-900 text-sm py-2 px-3 focus:ring-primary focus:border-primary">
          <option value="">All Status</option>
          <option value="booked">Booked</option>
          <option value="approved">Approved</option>
          <option value="testing">Testing</option>
          <option value="rejected">Rejected</option>
        </select>
      </div>

      <!-- Table -->
      <div class="overflow-x-auto">
        <table class="w-full text-left border-collapse">
          <thead>
            <tr class="bg-slate-50/50 dark:bg-slate-800/50 border-b border-slate-200 dark:border-slate-800">
              <th class="px-6 py-4 text-xs font-bold text-slate-500 uppercase tracking-wider">Donor</th>
              <th class="px-6 py-4 text-xs font-bold text-slate-500 uppercase tracking-wider">Blood Type</th>
              <th class="px-6 py-4 text-xs font-bold text-slate-500 uppercase tracking-wider">Date</th>
              <th class="px-6 py-4 text-xs font-bold text-slate-500 uppercase tracking-wider">Status</th>
              <th class="px-6 py-4 text-xs font-bold text-slate-500 uppercase tracking-wider text-right">Actions</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100 dark:divide-slate-800 text-sm">
            <tr
              v-for="a in filteredAppointments"
              :key="a.id"
              class="hover:bg-slate-50/50 dark:hover:bg-slate-800/30 transition-colors"
            >
              <td class="px-6 py-4">
                <div class="flex items-center gap-3">
                  <div class="size-8 rounded-full bg-primary/10 text-primary flex items-center justify-center font-bold text-xs">
                    {{ initials(a.donor?.user?.full_name) }}
                  </div>
                  <span class="font-medium">{{ a.donor?.user?.full_name || 'Unknown' }}</span>
                </div>
              </td>
              <td class="px-6 py-4">
                <span class="px-2 py-1 bg-slate-100 dark:bg-slate-800 rounded text-xs font-bold">{{ a.donor?.blood_type || '—' }}</span>
              </td>
              <td class="px-6 py-4">
                <div class="text-sm">{{ formatDate(a.appointment_date) }}</div>
              </td>
              <td class="px-6 py-4">
                <span
                  class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                  :class="appointmentStatusClass(a.status)"
                >
                  {{ a.status }}
                </span>
              </td>
              <td class="px-6 py-4 text-right">
                <div class="flex justify-end gap-2">
                  <button
                    v-if="a.status === 'booked'"
                    class="p-1.5 text-primary hover:bg-primary/10 rounded transition-colors"
                    title="Start Pre-Screen"
                    @click="startPreScreen(a.id)"
                  >
                    <span class="material-symbols-outlined text-xl">stethoscope</span>
                  </button>
                </div>
              </td>
            </tr>
            <tr v-if="filteredAppointments.length === 0">
              <td colspan="5" class="px-6 py-8 text-center text-slate-400">No appointments found.</td>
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
const router = useRouter()

const search = ref('')
const statusFilter = ref('')

const stats = ref({ total: 0, upcoming: 0, processed: 0 })
const appointments = ref<any[]>([])

const filteredAppointments = computed(() => {
  return appointments.value.filter((a: any) => {
    const name = a.donor?.user?.full_name?.toLowerCase() || ''
    if (search.value && !name.includes(search.value.toLowerCase())) return false
    if (statusFilter.value && a.status !== statusFilter.value) return false
    return true
  })
})

function initials(name: string) {
  if (!name) return '?'
  return name.split(' ').map((w: string) => w[0]).join('').toUpperCase().slice(0, 2)
}

function formatDate(d: string) {
  if (!d) return '—'
  return new Date(d).toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' })
}

function appointmentStatusClass(status: string) {
  switch (status) {
    case 'booked': return 'bg-blue-100 text-blue-800 dark:bg-blue-900/30 dark:text-blue-300'
    case 'approved': return 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300'
    case 'testing': return 'bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300'
    case 'rejected': return 'bg-primary/20 text-primary'
    default: return 'bg-slate-100 text-slate-600'
  }
}

function startPreScreen(donationId: string) {
  router.push({ path: '/staff/health-checks', query: { donation_id: donationId } })
}

async function fetchAppointments() {
  if (!user.value?.workplace_id) return
  try {
    const today = new Date().toISOString().split('T')[0]
    const data = await query<any>(`
      query($workplaceId: uuid!) {
        donations(where: {blood_bank_id: {_eq: $workplaceId}}, order_by: {appointment_date: desc}, limit: 100) {
          id
          appointment_date
          donation_date
          status
          donor {
            blood_type
            user { full_name }
          }
        }
        total: donations_aggregate(where: {blood_bank_id: {_eq: $workplaceId}}) {
          aggregate { count }
        }
        upcoming: donations_aggregate(where: {blood_bank_id: {_eq: $workplaceId}, status: {_eq: "booked"}}) {
          aggregate { count }
        }
        processed: donations_aggregate(where: {blood_bank_id: {_eq: $workplaceId}, status: {_in: ["approved","rejected"]}}) {
          aggregate { count }
        }
      }
    `, { workplaceId: user.value.workplace_id })

    appointments.value = data.donations || []
    stats.value = {
      total: data.total?.aggregate?.count ?? 0,
      upcoming: data.upcoming?.aggregate?.count ?? 0,
      processed: data.processed?.aggregate?.count ?? 0,
    }
  } catch (e) {
    console.error('Appointments fetch error:', e)
  }
}

onMounted(fetchAppointments)
</script>
