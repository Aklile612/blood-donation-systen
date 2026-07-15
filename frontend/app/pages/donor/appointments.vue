<template>
  <div class="space-y-8">
    <div class="flex flex-col md:flex-row md:items-center justify-between gap-4">
      <div>
        <h1 class="text-3xl font-black tracking-tight text-slate-900 dark:text-white">Appointment Bookings</h1>
        <p class="text-slate-500 dark:text-slate-400 mt-1">View and manage your upcoming and past blood donation appointments.</p>
      </div>
      <button
        class="flex items-center justify-center gap-2 bg-primary text-white px-6 py-3 rounded-xl font-bold hover:bg-primary/90 transition-colors shadow-lg shadow-primary/20"
        @click="showBooking = true"
      >
        <span class="material-symbols-outlined">add</span>
        Schedule New Donation
      </button>
    </div>

    <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
      <div class="bg-white dark:bg-slate-900 p-6 rounded-xl border border-slate-200 dark:border-slate-800 flex flex-col gap-1">
        <span class="text-sm font-medium text-slate-500">Upcoming</span>
        <span class="text-3xl font-bold text-primary">{{ upcomingCount }}</span>
      </div>
      <div class="bg-white dark:bg-slate-900 p-6 rounded-xl border border-slate-200 dark:border-slate-800 flex flex-col gap-1">
        <span class="text-sm font-medium text-slate-500">Total Bookings</span>
        <span class="text-3xl font-bold text-slate-900 dark:text-white">{{ totalCount }}</span>
      </div>
      <div class="bg-white dark:bg-slate-900 p-6 rounded-xl border border-slate-200 dark:border-slate-800 flex flex-col gap-1">
        <span class="text-sm font-medium text-slate-500">Next Donation</span>
        <span class="text-2xl font-bold text-slate-900 dark:text-white">{{ nextDate || 'None' }}</span>
      </div>
    </div>

    <div v-if="showBooking" class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 p-6 shadow-sm">
      <h3 class="text-lg font-bold mb-6">Book New Appointment</h3>
      <div v-if="bookingError" class="mb-4 p-3 bg-red-50 border border-red-200 rounded-lg text-sm text-red-600">{{ bookingError }}</div>
      <div v-if="bookingSuccess" class="mb-4 p-3 bg-emerald-50 border border-emerald-200 rounded-lg text-sm text-emerald-600">Appointment booked successfully!</div>
      <form class="grid grid-cols-1 md:grid-cols-2 gap-6" @submit.prevent="handleBookAppointment">
        <div>
          <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-2">Blood Bank</label>
          <select
            v-model="bookingForm.blood_bank_id"
            required
            class="w-full h-12 px-4 rounded-lg border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 focus:ring-2 focus:ring-primary/20 focus:border-primary"
          >
            <option value="">Select Blood Bank</option>
            <option v-for="bb in bloodBanks" :key="bb.id" :value="bb.id">{{ bb.name }}</option>
          </select>
        </div>
        <div>
          <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-2">Preferred Date</label>
          <input
            v-model="bookingForm.preferred_date"
            type="date"
            required
            class="w-full h-12 px-4 rounded-lg border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 focus:ring-2 focus:ring-primary/20 focus:border-primary"
          />
        </div>
        <div class="col-span-full flex gap-3 mt-15">
          <button
            type="submit"
            :disabled="bookingLoading"
            class="bg-primary text-white px-8 py-3 rounded-lg font-bold hover:bg-primary/90 transition-colors disabled:opacity-50"
          >
            {{ bookingLoading ? 'Booking...' : 'Confirm Booking' }}
          </button>
          <button type="button" class="px-8 py-3 rounded-lg font-medium text-slate-500 hover:text-slate-700" @click="showBooking = false">
            Cancel
          </button>
        </div>
      </form>
    </div>

    <div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 overflow-hidden">
      <div class="px-6 py-4 flex items-center justify-between border-b border-slate-100 dark:border-slate-800">
        <div class="flex items-center gap-2">
          <span class="material-symbols-outlined text-slate-400">history</span>
          <h3 class="font-bold">All Appointments</h3>
        </div>
      </div>
      <div class="overflow-x-auto">
        <table class="w-full text-left">
          <thead class="bg-slate-50 dark:bg-slate-800/50 text-xs font-bold text-slate-400 uppercase tracking-wider">
            <tr>
              <th class="px-6 py-3">Date</th>
              <th class="px-6 py-3">Location</th>
              <th class="px-6 py-3">Status</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100 dark:divide-slate-800 text-sm">
            <tr v-for="a in appointments" :key="a.id" class="hover:bg-slate-50 dark:hover:bg-slate-700/30 transition-colors">
              <td class="px-6 py-4 font-medium">{{ formatDate(a.donation_date || a.created_at) }}</td>
              <td class="px-6 py-4 text-slate-500">{{ a.blood_bank?.name || 'N/A' }}</td>
              <td class="px-6 py-4">
                <span class="flex items-center gap-1.5 font-semibold" :class="a.status === 'booked' ? 'text-blue-600' : a.status === 'approved' ? 'text-emerald-600' : 'text-slate-500'">
                  <span class="w-1.5 h-1.5 rounded-full" :class="a.status === 'booked' ? 'bg-blue-600' : a.status === 'approved' ? 'bg-emerald-600' : 'bg-slate-400'"></span>
                  {{ a.status }}
                </span>
              </td>
            </tr>
            <tr v-if="appointments.length === 0">
              <td colspan="3" class="px-6 py-8 text-center text-slate-400">No appointments found.</td>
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

const appointments = ref<any[]>([])
const bloodBanks = ref<any[]>([])
const totalCount = ref(0)
const upcomingCount = ref(0)
const nextDate = ref('')
const showBooking = ref(false)
const bookingLoading = ref(false)
const bookingError = ref('')
const bookingSuccess = ref(false)

const bookingForm = reactive({
  blood_bank_id: '',
  preferred_date: '',
})

const formatDate = (d: string) => {
  if (!d) return '—'
  return new Date(d).toLocaleDateString('en-US', { year: 'numeric', month: 'short', day: 'numeric' })
}

const handleBookAppointment = async () => {
  bookingLoading.value = true
  bookingError.value = ''
  bookingSuccess.value = false
  try {
    await apiFetch('/donors/book-appointment', {
      method: 'POST',
      body: {
        blood_bank_id: bookingForm.blood_bank_id,
        appointment_date: `${bookingForm.preferred_date}T00:00:00Z`,
      },
    })
    bookingSuccess.value = true
    showBooking.value = false
    bookingForm.blood_bank_id = ''
    bookingForm.preferred_date = ''
    await loadData()
  } catch (e: any) {
    bookingError.value = e?.data?.error || e?.message || 'Failed to book appointment.'
  } finally {
    bookingLoading.value = false
  }
}

const loadData = async () => {
  if (!user.value?.id) return

  // Fetch blood banks independently so an error on donations doesn't block the dropdown
  try {
    const bbData = await query<any>(`query { blood_banks { id name location } }`)
    bloodBanks.value = bbData.blood_banks || []
  } catch (e) {
    console.error('Failed to fetch blood banks:', e)
  }

  try {
    const data = await query<any>(`
      query($userId: uuid!) {
        donations(where: {donor: {user_id: {_eq: $userId}}}, order_by: {donation_date: desc}) {
          id
          donation_date
          appointment_date
          status
          blood_bank {
            name
          }
        }
      }
    `, { userId: user.value.id })

    appointments.value = data.donations || []
    totalCount.value = appointments.value.length
    const upcoming = appointments.value.filter((a: any) => a.status === 'booked')
    upcomingCount.value = upcoming.length
    if (upcoming.length > 0) {
      nextDate.value = formatDate(upcoming[0].appointment_date || upcoming[0].donation_date)
    }
  } catch (e) {
    console.error('Appointments fetch error:', e)
  }
}

onMounted(loadData)
</script>
<!-- gogreen-164 -->
<!-- gogreen-195 -->
