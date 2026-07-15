<template>
  <div class="space-y-8">
    <!-- Record Walk-in Donation Form -->
    <section class="bg-white dark:bg-slate-900 rounded-xl border border-primary/10 shadow-sm overflow-hidden">
      <div class="p-6 border-b border-primary/5">
        <h2 class="text-lg font-semibold flex items-center gap-2">
          <span class="material-symbols-outlined text-primary">add_circle</span>
          Record Walk-in Donation
        </h2>
      </div>
      <div class="p-6">
        <form class="space-y-8" @submit.prevent="submitWalkin">
          <!-- Primary Info -->
          <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
            <div class="space-y-2">
              <label class="text-sm font-medium text-slate-700 dark:text-slate-300">Donor</label>
              <select
                v-model="walkinForm.donor_id"
                class="w-full rounded-sm h-8 pl-2 border-primary/20 bg-primary/5 focus:border-primary focus:ring-primary dark:bg-slate-800"
                required
              >
                <option value="" disabled>Select a donor...</option>
                <option v-for="d in availableDonors" :key="d.id" :value="d.id">
                  {{ d.user?.full_name || 'Unknown' }} ({{ d.blood_type }})({{ d.user?.email || 'Unknown' }})
                </option>
              </select>
            </div>
            <div class="space-y-2">
              <label class="text-sm font-medium text-slate-700 dark:text-slate-300">Blood Pressure (mmHg)</label>
              <input
                v-model="walkinForm.blood_pressure"
                type="text"
                class="w-full rounded-sm h-8 pl-2 border-primary/20 bg-primary/5 focus:border-primary focus:ring-primary dark:bg-slate-800"
                placeholder="120/80"
                required
              />
            </div>
          </div>
          <!-- Health Checks -->
          <div class="bg-primary/5 rounded-xl p-6 border border-primary/10 space-y-4">
            <h3 class="text-sm font-bold uppercase tracking-widest text-primary">Health Checks</h3>
            <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
              <div class="space-y-2">
                <label class="text-xs font-semibold text-slate-600 dark:text-slate-400">Hemoglobin (g/dL)</label>
                <input
                  v-model.number="walkinForm.hemoglobin"
                  type="number"
                  step="0.1"
                  class="w-full rounded-sm pl-2 h-8 border-primary/20 bg-white dark:bg-slate-800 focus:border-primary focus:ring-primary"
                  placeholder="12.5"
                  required
                />
              </div>
              <div class="lg:col-span-2 space-y-2">
                <label class="text-xs font-semibold text-slate-600 dark:text-slate-400">Disease Screening Results</label>
                <div class="flex flex-wrap items-center gap-6">
                  <label class="flex items-center gap-2 cursor-pointer">
                    <input v-model="screenHiv" type="checkbox" class="rounded text-primary focus:ring-primary" />
                    <span class="text-sm text-slate-700 dark:text-slate-300">HIV Positive</span>
                  </label>
                  <label class="flex items-center gap-2 cursor-pointer">
                    <input v-model="screenHep" type="checkbox" class="rounded text-primary focus:ring-primary" />
                    <span class="text-sm text-slate-700 dark:text-slate-300">Hepatitis Positive</span>
                  </label>
                  <label class="flex items-center gap-2 cursor-pointer">
                    <input v-model="screenSyp" type="checkbox" class="rounded text-primary focus:ring-primary" />
                    <span class="text-sm text-slate-700 dark:text-slate-300">Syphilis Positive</span>
                  </label>
                </div>
              </div>
            </div>
          </div>
          <div class="flex items-center justify-between">
            <p v-if="walkinMsg" :class="walkinError ? 'text-red-500' : 'text-emerald-600'" class="text-sm font-medium">{{ walkinMsg }}</p>
            <div class="flex justify-end flex-1">
              <button
                type="submit"
                :disabled="walkinLoading"
                class="bg-primary hover:bg-primary/90 text-white px-8 py-2.5 rounded-lg font-semibold transition-all shadow-md shadow-primary/20 disabled:opacity-50"
              >
                {{ walkinLoading ? 'Processing...' : 'Submit Record' }}
              </button>
            </div>
          </div>
        </form>
      </div>
    </section>

    <!-- Recent Donors Table -->
    <section class="bg-white dark:bg-slate-900 rounded-xl border border-primary/10 shadow-sm overflow-hidden">
      <div class="p-6 border-b border-primary/5 flex flex-col md:flex-row md:items-center justify-between gap-4">
        <h2 class="text-lg font-semibold">Recent Donors</h2>
        <div class="flex flex-wrap items-center gap-3">
          <div class="relative">
            <span class="material-symbols-outlined absolute left-3 top-1/2 -translate-y-1/2 text-slate-400 text-sm">search</span>
            <input
              v-model="search"
              class="pl-9 pr-4 py-2 rounded-lg border-primary/10 bg-primary/5 focus:border-primary focus:ring-primary text-sm"
              placeholder="Search donors..."
              type="text"
            />
          </div>
          <select v-model="bloodFilter" class="rounded-lg border-primary/10 bg-primary/5 focus:border-primary focus:ring-primary text-sm py-2">
            <option value="">All Blood Types</option>
            <option v-for="bt in bloodTypes" :key="bt" :value="bt">{{ bt }}</option>
          </select>
          <select v-model="statusFilter" class="rounded-lg border-primary/10 bg-primary/5 focus:border-primary focus:ring-primary text-sm py-2">
            <option value="">All Status</option>
            <option value="approved">Approved</option>
            <option value="rejected">Rejected</option>
            <option value="testing">Testing</option>
            <option value="booked">Booked</option>
          </select>
        </div>
      </div>
      <div class="overflow-x-auto">
        <table class="w-full text-left">
          <thead>
            <tr class="bg-primary/5 border-b border-primary/10">
              <th class="px-6 py-4 text-xs font-bold uppercase tracking-wider text-slate-600 dark:text-slate-400">Donor Name</th>
              <th class="px-6 py-4 text-xs font-bold uppercase tracking-wider text-slate-600 dark:text-slate-400">Blood Type</th>
              <th class="px-6 py-4 text-xs font-bold uppercase tracking-wider text-slate-600 dark:text-slate-400">Date</th>
              <th class="px-6 py-4 text-xs font-bold uppercase tracking-wider text-slate-600 dark:text-slate-400">Status</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-primary/5 text-sm">
            <tr
              v-for="d in filteredDonors"
              :key="d.id"
              :class="d.status === 'rejected' ? 'bg-red-50/50 dark:bg-primary/5' : ''"
              class="hover:bg-slate-50 dark:hover:bg-slate-800/30 transition-colors"
            >
              <td class="px-6 py-4 font-medium">{{ d.donor?.user?.full_name || 'Unknown' }}</td>
              <td class="px-6 py-4">
                <span class="px-2 py-1 bg-primary/10 text-primary rounded font-bold text-xs">{{ d.donor?.blood_type || '—' }}</span>
              </td>
              <td class="px-6 py-4 text-slate-600 dark:text-slate-400">{{ formatDate(d.donation_date) }}</td>
              <td class="px-6 py-4">
                <span
                  class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-xs font-medium"
                  :class="statusClass(d.status)"
                >
                  <span class="w-1.5 h-1.5 rounded-full" :class="statusDot(d.status)"></span>
                  {{ d.status }}
                </span>
              </td>
            </tr>
            <tr v-if="filteredDonors.length === 0">
              <td colspan="4" class="px-6 py-8 text-center text-slate-400">No donors found.</td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
definePageMeta({ layout: 'staff', middleware: 'staff-auth' })

const { user } = useAuth()
const { query } = useGraphql()
const { apiFetch } = useApi()

const bloodTypes = ['A+', 'A-', 'B+', 'B-', 'O+', 'O-', 'AB+', 'AB-']
const search = ref('')
const bloodFilter = ref('')
const statusFilter = ref('')
const availableDonors = ref<any[]>([])


const walkinForm = ref({
  donor_id: '',
  hemoglobin: null as number | null,
  blood_pressure: '',
})
const screenHiv = ref(false)
const screenHep = ref(false)
const screenSyp = ref(false)
const walkinLoading = ref(false)
const walkinMsg = ref('')
const walkinError = ref(false)

const diseaseResults = computed(() => {
  const results: string[] = []
  if (screenHiv.value) results.push('HIV_positive')
  if (screenHep.value) results.push('Hepatitis_positive')
  if (screenSyp.value) results.push('Syphilis_positive')
  return results.length > 0 ? results.join(', ') : 'all_clear'
})

async function submitWalkin() {
  walkinLoading.value = true
  walkinMsg.value = ''
  walkinError.value = false
  try {
    const res = await apiFetch<any>('/staff/record-walkin', {
      method: 'POST',
      body: {
        donor_id: walkinForm.value.donor_id,
        hemoglobin: walkinForm.value.hemoglobin,
        blood_pressure: walkinForm.value.blood_pressure,
        disease_screening_results: diseaseResults.value,
      },
    })
    walkinMsg.value = res.message || 'Walk-in donation recorded successfully!'
    walkinForm.value = { donor_id: '', hemoglobin: null, blood_pressure: '' }
    screenHiv.value = false
    screenHep.value = false
    screenSyp.value = false
    fetchDonors()
  } catch (e: any) {
    walkinError.value = true
    walkinMsg.value = e?.data?.error || e?.message || 'Failed to record donation'
  } finally {
    walkinLoading.value = false
  }
}


const donors = ref<any[]>([])

const filteredDonors = computed(() => {
  return donors.value.filter((d: any) => {
    const name = d.donor?.user?.full_name?.toLowerCase() || ''
    const bt = d.donor?.blood_type || ''
    if (search.value && !name.includes(search.value.toLowerCase())) return false
    if (bloodFilter.value && bt !== bloodFilter.value) return false
    if (statusFilter.value && d.status !== statusFilter.value) return false
    return true
  })
})

function formatDate(d: string) {
  if (!d) return '—'
  return new Date(d).toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' })
}

function statusClass(status: string) {
  switch (status) {
    case 'approved': return 'bg-green-100 text-green-700'
    case 'rejected': return 'bg-primary/10 text-primary'
    case 'testing': return 'bg-amber-100 text-amber-700'
    case 'booked': return 'bg-blue-100 text-blue-700'
    default: return 'bg-slate-100 text-slate-600'
  }
}

function statusDot(status: string) {
  switch (status) {
    case 'approved': return 'bg-green-500'
    case 'rejected': return 'bg-primary'
    case 'testing': return 'bg-amber-500'
    case 'booked': return 'bg-blue-500'
    default: return 'bg-slate-400'
  }
}

async function fetchDonors() {
  try {
    const data = await query<any>(`
      query($workplaceId: uuid!) {
        donations(where: {blood_bank_id: {_eq: $workplaceId}}, order_by: {donation_date: desc}, limit: 50) {
          id
          donation_date
          status
          donor {
            blood_type
            user { full_name }
          }
        }
        donors {
          id
          blood_type
          user { full_name email }
        }
      }
    `, { workplaceId: user.value?.workplace_id })
    donors.value = data.donations || []
    availableDonors.value = data.donors || []
  } catch (e) {
    console.error('Fetch donors error:', e)
  }
}

onMounted(fetchDonors)
</script>
<!-- gogreen-178 -->
<!-- gogreen-198 -->
