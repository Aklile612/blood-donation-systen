<template>
  <div class="space-y-8">
   
    <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
      <!-- Register Hospital -->
      <div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm p-6">
        <div class="flex items-center gap-3 mb-4">
          <div class="size-10 rounded-lg bg-purple-100 dark:bg-purple-900/30 flex items-center justify-center">
            <span class="material-symbols-outlined text-purple-600">apartment</span>
          </div>
          <h3 class="font-bold text-lg">Register Hospital</h3>
        </div>
        <form class="space-y-4" @submit.prevent="registerHospital">
          <div class="space-y-2">
            <label class="text-sm font-medium text-slate-700 dark:text-slate-300">User</label>
            <select v-model="hospitalForm.user_id" class="w-full h-10 rounded-lg border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 pl-3 text-sm focus:ring-primary focus:border-primary" required>
              <option value="" disabled>Select a user...</option>
              <option v-for="u in availableUsers" :key="u.id" :value="u.id">{{ u.full_name }} ({{ u.email }})</option>
            </select>
          </div>
          <div class="space-y-2">
            <label class="text-sm font-medium text-slate-700 dark:text-slate-300">Hospital Name</label>
            <input v-model="hospitalForm.name" type="text" class="w-full h-10 rounded-lg border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 pl-3 text-sm focus:ring-primary focus:border-primary" placeholder="Hospital name" required />
          </div>
          <div class="space-y-2">
            <label class="text-sm font-medium text-slate-700 dark:text-slate-300">Address</label>
            <input v-model="hospitalForm.address" type="text" class="w-full h-10 rounded-lg border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 pl-3 text-sm focus:ring-primary focus:border-primary" placeholder="Address" required />
          </div>
          <div class="space-y-2">
            <label class="text-sm font-medium text-slate-700 dark:text-slate-300">Contact Info</label>
            <input v-model="hospitalForm.contact_info" type="text" class="w-full h-10 rounded-lg border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 pl-3 text-sm focus:ring-primary focus:border-primary" placeholder="Phone / email" />
          </div>
          <p v-if="hospitalMsg" :class="hospitalError ? 'text-red-500' : 'text-emerald-600'" class="text-sm font-medium">{{ hospitalMsg }}</p>
          <button type="submit" :disabled="hospitalLoading" class="w-full bg-primary hover:bg-primary/90 text-white py-2.5 rounded-lg font-semibold transition-all shadow-md shadow-primary/20 disabled:opacity-50">
            {{ hospitalLoading ? 'Registering...' : 'Register Hospital' }}
          </button>
        </form>
      </div>

      <!-- Register Blood Bank -->
      <div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm p-6">
        <div class="flex items-center gap-3 mb-4">
          <div class="size-10 rounded-lg bg-primary/10 flex items-center justify-center">
            <span class="material-symbols-outlined text-primary">local_hospital</span>
          </div>
          <h3 class="font-bold text-lg">Register Blood Bank</h3>
        </div>
        <form class="space-y-4" @submit.prevent="registerBloodBank">
          <div class="space-y-2">
            <label class="text-sm font-medium text-slate-700 dark:text-slate-300">User</label>
            <select v-model="bbForm.user_id" class="w-full h-10 rounded-lg border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 pl-3 text-sm focus:ring-primary focus:border-primary" required>
              <option value="" disabled>Select a user...</option>
              <option v-for="u in availableUsers" :key="u.id" :value="u.id">{{ u.full_name }} ({{ u.email }})</option>
            </select>
          </div>
          <div class="space-y-2">
            <label class="text-sm font-medium text-slate-700 dark:text-slate-300">Blood Bank Name</label>
            <input v-model="bbForm.name" type="text" class="w-full h-10 rounded-lg border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 pl-3 text-sm focus:ring-primary focus:border-primary" placeholder="Blood bank name" required />
          </div>
          <div class="space-y-2">
            <label class="text-sm font-medium text-slate-700 dark:text-slate-300">Location</label>
            <input v-model="bbForm.location" type="text" class="w-full h-10 rounded-lg border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 pl-3 text-sm focus:ring-primary focus:border-primary" placeholder="Location" required />
          </div>
          <div class="space-y-2">
            <label class="text-sm font-medium text-slate-700 dark:text-slate-300">Contact Info</label>
            <input v-model="bbForm.contact_info" type="text" class="w-full h-10 rounded-lg border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 pl-3 text-sm focus:ring-primary focus:border-primary" placeholder="Phone / email" />
          </div>
          <p v-if="bbMsg" :class="bbError ? 'text-red-500' : 'text-emerald-600'" class="text-sm font-medium">{{ bbMsg }}</p>
          <button type="submit" :disabled="bbLoading" class="w-full bg-primary hover:bg-primary/90 text-white py-2.5 rounded-lg font-semibold transition-all shadow-md shadow-primary/20 disabled:opacity-50">
            {{ bbLoading ? 'Registering...' : 'Register Blood Bank' }}
          </button>
        </form>
      </div>

      <!-- Register Staff -->
      <div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm p-6">
        <div class="flex items-center gap-3 mb-4">
          <div class="size-10 rounded-lg bg-emerald-100 dark:bg-emerald-900/30 flex items-center justify-center">
            <span class="material-symbols-outlined text-emerald-600">badge</span>
          </div>
          <h3 class="font-bold text-lg">Register Staff</h3>
        </div>
        <form class="space-y-4" @submit.prevent="registerStaff">
          <div class="space-y-2">
            <label class="text-sm font-medium text-slate-700 dark:text-slate-300">Full Name</label>
            <input v-model="staffForm.full_name" type="text" class="w-full h-10 rounded-lg border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 pl-3 text-sm focus:ring-primary focus:border-primary" placeholder="Staff full name" required />
          </div>
          <div class="space-y-2">
            <label class="text-sm font-medium text-slate-700 dark:text-slate-300">Email</label>
            <input v-model="staffForm.email" type="email" class="w-full h-10 rounded-lg border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 pl-3 text-sm focus:ring-primary focus:border-primary" placeholder="staff@example.com" required />
          </div>
          <div class="space-y-2">
            <label class="text-sm font-medium text-slate-700 dark:text-slate-300">Role</label>
            <select v-model="staffForm.role" class="w-full h-10 rounded-lg border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 pl-3 text-sm focus:ring-primary focus:border-primary" required>
              <option value="" disabled>Select role</option>
              <option value="blood_bank_staff">Blood Bank Staff</option>
              <option value="hospital_staff">Hospital Staff</option>
            </select>
          </div>
          <div class="space-y-2">
            <label class="text-sm font-medium text-slate-700 dark:text-slate-300">Workplace ID</label>
            <select v-model="staffForm.workplace_id" class="w-full h-10 rounded-lg border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 pl-3 text-sm focus:ring-primary focus:border-primary" required>
              <option value="" disabled>Select workplace</option>
              <option v-for="wp in filteredWorkplaces" :key="wp.id" :value="wp.id">{{ wp.name }}</option>
            </select>
          </div>
          <p v-if="staffMsg" :class="staffError ? 'text-red-500' : 'text-emerald-600'" class="text-sm font-medium">{{ staffMsg }}</p>
          <button type="submit" :disabled="staffLoading" class="w-full bg-primary hover:bg-primary/90 text-white py-2.5 rounded-lg font-semibold transition-all shadow-md shadow-primary/20 disabled:opacity-50">
            {{ staffLoading ? 'Registering...' : 'Register Staff' }}
          </button>
        </form>
      </div>
    </div>

    <!-- Approval Requests Table -->
    <div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm overflow-hidden">
      <div class="p-5 border-b border-slate-200 dark:border-slate-800">
        <h3 class="font-bold text-lg">Approval Requests</h3>
        <p class="text-sm text-slate-500 mt-1">Review pending staff and hospital registration requests.</p>
      </div>
      <div class="overflow-x-auto">
        <table class="w-full text-left border-collapse">
          <thead class="bg-slate-50 dark:bg-slate-800/50 text-slate-500 text-xs font-semibold uppercase tracking-wider">
            <tr>
              <th class="px-6 py-4">Name</th>
              <th class="px-4 py-4">Email</th>
              <th class="px-4 py-4">Role Requested</th>
              <th class="px-4 py-4">Status</th>
              <th class="px-4 py-4">Submitted</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100 dark:divide-slate-800 text-sm">
            <tr v-for="req in approvalRequests" :key="req.id" class="hover:bg-slate-50 dark:hover:bg-slate-800/50 transition-colors">
              <td class="px-6 py-4 font-medium">{{ req.user?.full_name || '—' }}</td>
              <td class="px-4 py-4 text-slate-500">{{ req.user?.email || '—' }}</td>
              <td class="px-4 py-4">
                <span class="px-2.5 py-0.5 rounded-full text-[11px] font-bold uppercase bg-blue-100 text-blue-700 dark:bg-blue-900/30 dark:text-blue-400">
                  {{ req.role_requested?.replace(/_/g, ' ') }}
                </span>
              </td>
              <td class="px-4 py-4">
                <span
                  class="px-2.5 py-0.5 rounded-full text-[11px] font-bold uppercase"
                  :class="req.status === 'pending' ? 'bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-400' : 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-400'"
                >
                  {{ req.status }}
                </span>
              </td>
              <td class="px-4 py-4 text-slate-400 text-xs">{{ formatDate(req.submitted_at) }}</td>
            </tr>
            <tr v-if="approvalRequests.length === 0">
              <td colspan="5" class="px-6 py-8 text-center text-slate-400">No approval requests found.</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
definePageMeta({ layout: 'admin', middleware: 'admin-auth' })

const { query } = useGraphql()
const { apiFetch } = useApi()

const approvalRequests = ref<any[]>([])
const bloodBanks = ref<any[]>([])
const hospitals = ref<any[]>([])
const availableUsers = ref<any[]>([])

// Hospital form
const hospitalForm = ref({ user_id: '', name: '', address: '', contact_info: '' })
const hospitalLoading = ref(false)
const hospitalMsg = ref('')
const hospitalError = ref(false)

// Blood bank form
const bbForm = ref({ user_id: '', name: '', location: '', contact_info: '' })
const bbLoading = ref(false)
const bbMsg = ref('')
const bbError = ref(false)

// Staff form
const staffForm = ref({ full_name: '', email: '', role: '', workplace_id: '' })
const staffLoading = ref(false)
const staffMsg = ref('')
const staffError = ref(false)

const filteredWorkplaces = computed(() => {
  if (staffForm.value.role === 'blood_bank_staff') return bloodBanks.value
  if (staffForm.value.role === 'hospital_staff') return hospitals.value
  return [...bloodBanks.value, ...hospitals.value]
})

function formatDate(d: string) {
  if (!d) return '—'
  return new Date(d).toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' })
}

async function registerHospital() {
  hospitalLoading.value = true; hospitalMsg.value = ''; hospitalError.value = false
  try {
    const res = await apiFetch<any>('/admin/hospitals/register', { method: 'POST', body: hospitalForm.value })
    hospitalMsg.value = res.message || 'Hospital registered'
    hospitalForm.value = { user_id: '', name: '', address: '', contact_info: '' }
    fetchData()
  } catch (e: any) {
    hospitalError.value = true
    hospitalMsg.value = e?.data?.error || e?.message || 'Failed to register hospital'
  } finally { hospitalLoading.value = false }
}

async function registerBloodBank() {
  bbLoading.value = true; bbMsg.value = ''; bbError.value = false
  try {
    const res = await apiFetch<any>('/admin/blood_bank/register', { method: 'POST', body: bbForm.value })
    bbMsg.value = res.message || 'Blood bank registered'
    bbForm.value = { user_id: '', name: '', location: '', contact_info: '' }
    fetchData()
  } catch (e: any) {
    bbError.value = true
    bbMsg.value = e?.data?.error || e?.message || 'Failed to register blood bank'
  } finally { bbLoading.value = false }
}

async function registerStaff() {
  staffLoading.value = true; staffMsg.value = ''; staffError.value = false
  try {
    const res = await apiFetch<any>('/admin/register-staff', { method: 'POST', body: staffForm.value })
    staffMsg.value = `${res.message}. Temporary password: ${res.temporary_pass}`
    staffForm.value = { full_name: '', email: '', role: '', workplace_id: '' }
  } catch (e: any) {
    staffError.value = true
    staffMsg.value = e?.data?.error || e?.message || 'Failed to register staff'
  } finally { staffLoading.value = false }
}

async function fetchData() {
  try {
    const data = await query<any>(`
      query {
        approval_requests(order_by: {submitted_at: desc}) {
          id role_requested status submitted_at
          user { full_name email }
        }
        blood_banks { id name }
        hospitals { id name }
        users(order_by: {full_name: asc}) { id full_name email }
      }
    `)
    approvalRequests.value = data.approval_requests || []
    bloodBanks.value = data.blood_banks || []
    hospitals.value = data.hospitals || []
    availableUsers.value = data.users || []
  } catch (e) {
    console.error('Approvals fetch error:', e)
  }
}

onMounted(fetchData)
</script>
<!-- gogreen-50 -->
<!-- gogreen-107 -->
