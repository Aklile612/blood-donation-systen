<template>
  <div class="space-y-8">
    <!-- Summary Cards -->
    <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
      <div class="bg-white dark:bg-slate-900 p-6 rounded-xl shadow-sm border border-primary/5 flex items-center justify-between">
        <div>
          <p class="text-sm font-medium text-slate-500">Total Screened</p>
          <p class="text-3xl font-bold mt-1">{{ stats.totalScreened }}</p>
        </div>
        <div class="p-3 bg-slate-50 dark:bg-primary/5 rounded-lg">
          <span class="material-symbols-outlined text-slate-400 text-3xl">group</span>
        </div>
      </div>
      <div class="bg-white dark:bg-slate-900 p-6 rounded-xl shadow-sm border border-primary/5 flex items-center justify-between">
        <div>
          <p class="text-sm font-medium text-slate-500">Passed (Safe)</p>
          <p class="text-3xl font-bold mt-1 text-green-600">{{ stats.passed }}</p>
        </div>
        <div class="p-3 bg-green-50 rounded-lg">
          <span class="material-symbols-outlined text-green-500 text-3xl">check_circle</span>
        </div>
      </div>
      <div class="bg-white dark:bg-slate-900 p-6 rounded-xl shadow-sm border border-primary/5 flex items-center justify-between">
        <div>
          <p class="text-sm font-medium text-slate-500">Flagged (Unsafe)</p>
          <p class="text-3xl font-bold mt-1 text-primary">{{ stats.flagged }}</p>
        </div>
        <div class="p-3 bg-primary/5 rounded-lg">
          <span class="material-symbols-outlined text-primary text-3xl">flag</span>
        </div>
      </div>
    </div>

    <!-- Tabs: Pre-Screen / Lab Results -->
    <div class="bg-white dark:bg-slate-900 rounded-xl shadow-sm border border-primary/5 overflow-hidden">
      <div class="border-b border-primary/10">
        <div class="flex">
          <button
            class="px-6 py-4 text-sm font-bold transition-colors border-b-2"
            :class="tab === 'prescreen' ? 'border-primary text-primary' : 'border-transparent text-slate-500 hover:text-primary'"
            @click="tab = 'prescreen'"
          >
            Pre-Screen Vitals
          </button>
          <button
            class="px-6 py-4 text-sm font-bold transition-colors border-b-2"
            :class="tab === 'lab' ? 'border-primary text-primary' : 'border-transparent text-slate-500 hover:text-primary'"
            @click="tab = 'lab'"
          >
            Lab Results
          </button>
        </div>
      </div>

      <!-- Pre-Screen Form -->
      <div v-if="tab === 'prescreen'" class="p-6">
        <form class="space-y-6" @submit.prevent="submitPreScreen">
          <h3 class="font-bold text-lg">Record Pre-Screen Vitals</h3>
          <p class="text-sm text-slate-500">Record hemoglobin and blood pressure for a booked donation. Status will change to "testing".</p>
          <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
            <div class="space-y-2">
              <label class="text-sm font-medium text-slate-700 dark:text-slate-300">Donation / Donor (Booked)</label>
              <select v-model="preForm.donation_id" class="w-full h-8 rounded-sm pl-2 border-primary/20 bg-primary/5 focus:border-primary focus:ring-primary dark:bg-slate-800" required>
                <option value="" disabled>Select booked donation</option>
                <option v-for="d in pendingDonations" :key="d.id" :value="d.id">
                  {{ d.donor?.user?.full_name || 'Unknown' }} ({{ d.donor?.user?.email }})
                </option>
              </select>
            </div>
            <div class="space-y-2">
              <label class="text-sm font-medium text-slate-700 dark:text-slate-300">Hemoglobin (g/dL)</label>
              <input v-model.number="preForm.hemoglobin" type="number" step="0.1" class="w-full h-8 rounded-sm pl-2 border-primary/20 bg-primary/5 focus:border-primary focus:ring-primary dark:bg-slate-800" placeholder="12.5" required />
            </div>
            <div class="space-y-2">
              <label class="text-sm font-medium text-slate-700 dark:text-slate-300">Blood Pressure (mmHg)</label>
              <input v-model="preForm.blood_pressure" type="text" class="w-full h-8 rounded-sm pl-2 border-primary/20 bg-primary/5 focus:border-primary focus:ring-primary dark:bg-slate-800" placeholder="120/80" required />
            </div>
          </div>
          <div class="flex items-center justify-between">
            <p v-if="preMsg" :class="preError ? 'text-red-500' : 'text-emerald-600'" class="text-sm font-medium">{{ preMsg }}</p>
            <div class="flex justify-end flex-1">
              <button type="submit" :disabled="preLoading" class="bg-primary hover:bg-primary/90 text-white px-6 py-2.5 rounded-lg font-semibold transition-all shadow-md shadow-primary/20 disabled:opacity-50">
                {{ preLoading ? 'Saving...' : 'Submit Pre-Screen' }}
              </button>
            </div>
          </div>
        </form>
      </div>

      <!-- Lab Results Form -->
      <div v-if="tab === 'lab'" class="p-6">
        <form class="space-y-6" @submit.prevent="submitLabResults">
          <h3 class="font-bold text-lg">Record Lab Results</h3>
          <p class="text-sm text-slate-500">Add disease screening results and blood type for a donation in "testing" status. This will finalize the donation as approved or rejected.</p>
          <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
            <div class="space-y-2">
              <label class="text-sm font-medium text-slate-700 dark:text-slate-300">Donation / Donor (Testing)</label>
              <select v-model="labForm.donation_id" class="w-full h-8 rounded-sm pl-2 border-primary/20 bg-primary/5 focus:border-primary focus:ring-primary dark:bg-slate-800" required>
                <option value="" disabled>Select donation in testing</option>
                <option v-for="d in testingDonations" :key="d.id" :value="d.id">
                  {{ d.donor?.user?.full_name || 'Unknown' }} ({{ d.donor?.user?.email }})
                </option>
              </select>
            </div>
            <div class="space-y-2">
              <label class="text-sm font-medium text-slate-700 dark:text-slate-300">Blood Type</label>
              <select v-model="labForm.blood_type" class="w-full rounded-sm h-8 pl-2 border-primary/20 bg-primary/5 focus:border-primary focus:ring-primary dark:bg-slate-800" required>
                <option value="" disabled>Select Type</option>
                <option v-for="bt in bloodTypes" :key="bt" :value="bt">{{ bt }}</option>
              </select>
            </div>
            <div class="space-y-2">
              <label class="text-sm font-medium text-slate-700 dark:text-slate-300">Disease Screening</label>
              <div class="flex flex-wrap items-center gap-4 mt-1">
                <label class="flex items-center gap-2 cursor-pointer">
                  <input v-model="labHiv" type="checkbox" class="rounded text-primary focus:ring-primary" />
                  <span class="text-sm">HIV+</span>
                </label>
                <label class="flex items-center gap-2 cursor-pointer">
                  <input v-model="labHep" type="checkbox" class="rounded text-primary focus:ring-primary" />
                  <span class="text-sm">Hepatitis+</span>
                </label>
                <label class="flex items-center gap-2 cursor-pointer">
                  <input v-model="labSyp" type="checkbox" class="rounded text-primary focus:ring-primary" />
                  <span class="text-sm">Syphilis+</span>
                </label>
              </div>
            </div>
          </div>
          <div class="flex items-center justify-between">
            <p v-if="labMsg" :class="labError ? 'text-red-500' : 'text-emerald-600'" class="text-sm font-medium">{{ labMsg }}</p>
            <div class="flex justify-end flex-1">
              <button type="submit" :disabled="labLoading" class="bg-primary hover:bg-primary/90 text-white px-6 py-2.5 rounded-lg font-semibold transition-all shadow-md shadow-primary/20 disabled:opacity-50">
                {{ labLoading ? 'Processing...' : 'Submit Lab Results' }}
              </button>
            </div>
          </div>
        </form>
      </div>
    </div>

    <!-- Health Checks Table -->
    <div class="bg-white dark:bg-slate-900 rounded-xl shadow-sm border border-primary/5 overflow-hidden">
      <div class="p-4 border-b border-primary/10 flex flex-wrap items-center justify-between gap-4">
        <h3 class="font-bold text-lg">Screening Records</h3>
        <div class="flex items-center gap-3">
          <div class="relative flex-1 max-w-sm">
            <span class="material-symbols-outlined absolute left-3 top-1/2 -translate-y-1/2 text-slate-400 text-[20px]">search</span>
            <input v-model="hcSearch" class="w-full pl-10 pr-4 py-2 bg-slate-50 dark:bg-slate-800 border-transparent rounded-lg text-sm focus:border-primary focus:ring-0" placeholder="Search records..." type="text" />
          </div>
        </div>
      </div>
      <div class="overflow-x-auto">
        <table class="w-full text-left border-collapse">
          <thead>
            <tr class="bg-slate-50 dark:bg-primary/5 text-slate-500 text-xs uppercase tracking-wider font-semibold">
              <th class="px-6 py-4">Donor</th>
              <th class="px-4 py-4">Blood Type</th>
              <th class="px-4 py-4">Hemoglobin</th>
              <th class="px-4 py-4">Blood Pressure</th>
              <th class="px-4 py-4">Diseases</th>
              <th class="px-4 py-4 text-center">Safe</th>
            </tr>
          </thead>
          <tbody class="text-sm divide-y divide-primary/5">
            <tr
              v-for="hc in filteredHealthChecks"
              :key="hc.id"
              :class="!hc.is_safe ? 'bg-red-50 dark:bg-primary/5' : ''"
              class="hover:bg-slate-50 dark:hover:bg-slate-800/30 group transition-colors"
            >
              <td class="px-6 py-4">
                <div class="flex items-center gap-3">
                  <div class="size-8 rounded-full flex items-center justify-center font-bold text-xs"
                       :class="hc.is_safe ? 'bg-blue-100 text-blue-600' : 'bg-primary/10 text-primary'">
                    {{ initials(hc.donation?.donor?.user?.full_name) }}
                  </div>
                  <span class="font-semibold">{{ hc.donation?.donor?.user?.full_name || 'Unknown' }}</span>
                </div>
              </td>
              <td class="px-4 py-4 font-medium">{{ hc.donation?.donor?.blood_type || '—' }}</td>
              <td class="px-4 py-4">{{ hc.hemoglobin ? hc.hemoglobin + ' g/dL' : '—' }}</td>
              <td class="px-4 py-4">{{ hc.blood_pressure || '—' }}</td>
              <td class="px-4 py-4 text-xs">{{ hc.disease_screening_results || '—' }}</td>
              <td class="px-4 py-4 text-center">
                <span
                  class="px-2.5 py-0.5 rounded-full text-[11px] font-bold uppercase tracking-tight"
                  :class="hc.is_safe ? 'bg-green-100 text-green-700' : 'bg-primary/10 text-primary'"
                >
                  {{ hc.is_safe ? 'Pass' : 'Fail' }}
                </span>
              </td>
            </tr>
            <tr v-if="filteredHealthChecks.length === 0">
              <td colspan="6" class="px-6 py-8 text-center text-slate-400">No screening records found.</td>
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
const { query: gql } = useGraphql()
const { apiFetch } = useApi()

const bloodTypes = ['A+', 'A-', 'B+', 'B-', 'O+', 'O-', 'AB+', 'AB-']
const tab = ref<'prescreen' | 'lab'>('prescreen')

const pendingDonations = ref<any[]>([])
const testingDonations = ref<any[]>([])

const stats = ref({ totalScreened: 0, passed: 0, flagged: 0 })


const preForm = ref({ donation_id: '', hemoglobin: null as number | null, blood_pressure: '' })
const preLoading = ref(false)
const preMsg = ref('')
const preError = ref(false)

async function submitPreScreen() {
  preLoading.value = true
  preMsg.value = ''
  preError.value = false
  try {
    const res = await apiFetch<any>('/staff/pre-screen', {
      method: 'POST',
      body: {
        donation_id: preForm.value.donation_id,
        hemoglobin: preForm.value.hemoglobin,
        blood_pressure: preForm.value.blood_pressure,
      },
    })
    preMsg.value = res.message || 'Pre-screen recorded'
    preForm.value = { donation_id: '', hemoglobin: null, blood_pressure: '' }
    fetchData()
  } catch (e: any) {
    preError.value = true
    preMsg.value = e?.data?.error || e?.message || 'Failed to record pre-screen'
  } finally {
    preLoading.value = false
  }
}


const labForm = ref({ donation_id: '', blood_type: '' })
const labHiv = ref(false)
const labHep = ref(false)
const labSyp = ref(false)
const labLoading = ref(false)
const labMsg = ref('')
const labError = ref(false)

const labDiseaseResults = computed(() => {
  const r: string[] = []
  if (labHiv.value) r.push('HIV_positive')
  if (labHep.value) r.push('Hepatitis_positive')
  if (labSyp.value) r.push('Syphilis_positive')
  return r.length > 0 ? r.join(', ') : 'all_clear'
})

async function submitLabResults() {
  labLoading.value = true
  labMsg.value = ''
  labError.value = false
  try {
    const res = await apiFetch<any>('/staff/lab-results', {
      method: 'POST',
      body: {
        donation_id: labForm.value.donation_id,
        disease_screening_results: labDiseaseResults.value,
        blood_type: labForm.value.blood_type,
      },
    })
    labMsg.value = res.message || 'Lab results recorded'
    labForm.value = { donation_id: '', blood_type: '' }
    labHiv.value = false
    labHep.value = false
    labSyp.value = false
    fetchData()
  } catch (e: any) {
    labError.value = true
    labMsg.value = e?.data?.error || e?.message || 'Failed to record lab results'
  } finally {
    labLoading.value = false
  }
}


const healthChecks = ref<any[]>([])
const hcSearch = ref('')

const filteredHealthChecks = computed(() => {
  if (!hcSearch.value) return healthChecks.value
  const s = hcSearch.value.toLowerCase()
  return healthChecks.value.filter((h: any) =>
    (h.donation?.donor?.user?.full_name || '').toLowerCase().includes(s)
  )
})

function initials(name: string) {
  if (!name) return '?'
  return name.split(' ').map((w: string) => w[0]).join('').toUpperCase().slice(0, 2)
}

async function fetchData() {
  if (!user.value?.workplace_id) return
  try {
    const data = await gql<any>(`
      query($workplaceId: uuid!) {
        pending_donations: donations(where: {blood_bank_id: {_eq: $workplaceId}, status: {_eq: "booked"}}) {
          id
          donor {
            blood_type
            user { full_name email }
          }
        }
        testing_donations: donations(where: {blood_bank_id: {_eq: $workplaceId}, status: {_eq: "testing"}}) {
          id
          donor {
            blood_type
            user { full_name email }
          }
        }
        health_checks_aggregate(where: {donation: {blood_bank_id: {_eq: $workplaceId}}}) {
          aggregate { count }
        }
        safe: health_checks_aggregate(where: {donation: {blood_bank_id: {_eq: $workplaceId}}, is_safe: {_eq: true}}) {
          aggregate { count }
        }
        unsafe: health_checks_aggregate(where: {donation: {blood_bank_id: {_eq: $workplaceId}}, is_safe: {_eq: false}}) {
          aggregate { count }
        }
        health_checks(where: {donation: {blood_bank_id: {_eq: $workplaceId}}}, order_by: {id: desc}, limit: 50) {
          id
          hemoglobin
          blood_pressure
          disease_screening_results
          is_safe
          donation {
            id
            status
            donor {
              blood_type
              user { full_name }
            }
          }
        }
      }
    `, { workplaceId: user.value.workplace_id })

    pendingDonations.value = data.pending_donations || []
    testingDonations.value = data.testing_donations || []

    stats.value = {
      totalScreened: data.health_checks_aggregate?.aggregate?.count ?? 0,
      passed: data.safe?.aggregate?.count ?? 0,
      flagged: data.unsafe?.aggregate?.count ?? 0,
    }
    healthChecks.value = data.health_checks || []
  } catch (e) {
    console.error('Health checks fetch error:', e)
  }
}

onMounted(fetchData)
</script>
<!-- gogreen-157 -->
