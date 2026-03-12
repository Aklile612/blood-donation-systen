<template>
  <div class="space-y-8">
        <!-- Blood Request Form -->
        <div class="bg-white dark:bg-slate-800/50 rounded-xl border border-slate-200 dark:border-slate-700/50">
          <div class="p-5 border-b border-slate-200 dark:border-slate-700/50">
            <h3 class="font-semibold text-slate-800 dark:text-white flex items-center gap-2">
              <span class="material-symbols-outlined text-primary">water_drop</span>
              New Blood Request
            </h3>
            <p class="text-sm text-slate-500 mt-1">Submit a blood request to the blood bank network</p>
          </div>
          <form class="p-5 space-y-5" @submit.prevent="submitRequest">
            <div class="grid grid-cols-1 md:grid-cols-2 gap-5">
              <!-- Blood Type -->
              <div>
                <label class="block text-sm font-medium text-slate-700 dark:text-slate-300 mb-1.5">Blood Type <span class="text-red-500">*</span></label>
                <select v-model="form.blood_type" required class="w-full px-4 py-2.5 rounded-lg border border-slate-200 dark:border-slate-600 bg-white dark:bg-slate-700 text-sm focus:ring-2 focus:ring-primary/20 focus:border-primary outline-none">
                  <option value="" disabled>Select blood type</option>
                  <option v-for="bt in bloodTypes" :key="bt" :value="bt">{{ bt }}</option>
                </select>
              </div>

              <!-- Quantity -->
              <div>
                <label class="block text-sm font-medium text-slate-700 dark:text-slate-300 mb-1.5">Quantity (units) <span class="text-red-500">*</span></label>
                <input v-model.number="form.quantity" type="number" min="1" required placeholder="Enter quantity" class="w-full px-4 py-2.5 rounded-lg border border-slate-200 dark:border-slate-600 bg-white dark:bg-slate-700 text-sm focus:ring-2 focus:ring-primary/20 focus:border-primary outline-none" />
              </div>
            </div>

            <!-- Success / Error Messages -->
            <div v-if="successMsg" class="bg-emerald-50 dark:bg-emerald-900/20 border border-emerald-200 dark:border-emerald-800 rounded-lg p-3 text-sm text-emerald-700 dark:text-emerald-400 flex items-center gap-2">
              <span class="material-symbols-outlined text-lg">check_circle</span>
              {{ successMsg }}
            </div>
            <div v-if="errorMsg" class="bg-red-50 dark:bg-red-900/20 border border-red-200 dark:border-red-800 rounded-lg p-3 text-sm text-red-700 dark:text-red-400 flex items-center gap-2">
              <span class="material-symbols-outlined text-lg">error</span>
              {{ errorMsg }}
            </div>

            <div class="flex justify-end">
              <button type="submit" :disabled="submitting" class="px-6 py-2.5 bg-primary text-white rounded-lg text-sm font-semibold hover:bg-primary/90 transition-colors disabled:opacity-50 flex items-center gap-2">
                <span v-if="submitting" class="material-symbols-outlined animate-spin text-lg">progress_activity</span>
                <span class="material-symbols-outlined text-lg" v-else>send</span>
                {{ submitting ? 'Submitting...' : 'Submit Request' }}
              </button>
            </div>
          </form>
        </div>

        <!-- Recent Requests Table -->
        <div class="bg-white dark:bg-slate-800/50 rounded-xl border border-slate-200 dark:border-slate-700/50">
          <div class="p-5 border-b border-slate-200 dark:border-slate-700/50 flex items-center justify-between">
            <h3 class="font-semibold text-slate-800 dark:text-white">Recent Requests</h3>
            <NuxtLink to="/hospital/request-history" class="text-xs text-primary hover:underline font-medium">View Full History</NuxtLink>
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
  </div>
</template>

<script setup lang="ts">
definePageMeta({ layout: 'hospital', middleware: ['hospital-auth'] })

const { user } = useAuth()
const { query: gqlQuery } = useGraphql()

const bloodTypes = ['A+', 'A-', 'B+', 'B-', 'AB+', 'AB-', 'O+', 'O-']

const form = reactive({
  blood_type: '',
  quantity: 1,
})

const submitting = ref(false)
const successMsg = ref('')
const errorMsg = ref('')
const recentRequests = ref<any[]>([])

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

async function fetchRecentRequests() {
  try {
    const data = await gqlQuery<any>(`
      query($hospitalId: uuid!) {
        blood_requests(where: {hospital_id: {_eq: $hospitalId}}, order_by: {request_date: desc}, limit: 10) {
          id blood_type quantity status request_date
        }
      }
    `, { hospitalId: user.value?.workplace_id })
    recentRequests.value = data.blood_requests ?? []
  } catch (e) {
    console.error('Failed to fetch recent requests:', e)
  }
}

async function submitRequest() {
  successMsg.value = ''
  errorMsg.value = ''
  submitting.value = true

  try {
    await gqlQuery<any>(`
      mutation($object: blood_requests_insert_input!) {
        insert_blood_requests_one(object: $object) { id }
      }
    `, {
      object: {
        blood_type: form.blood_type,
        quantity: form.quantity,
        hospital_id: user.value?.workplace_id,
        status: 'pending',
        request_date: new Date().toISOString(),
      },
    })

    successMsg.value = 'Blood request submitted successfully!'
    form.blood_type = ''
    form.quantity = 1
    await fetchRecentRequests()
  } catch (e: any) {
    errorMsg.value = e?.message || 'Failed to submit request'
  } finally {
    submitting.value = false
  }
}

onMounted(fetchRecentRequests)
</script>
