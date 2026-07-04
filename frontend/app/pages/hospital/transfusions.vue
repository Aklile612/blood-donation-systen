<template>
  <div class="space-y-8">
        <!-- Log Transfusion Form -->
        <div class="bg-white dark:bg-slate-800/50 rounded-xl border border-slate-200 dark:border-slate-700/50">
          <div class="p-5 border-b border-slate-200 dark:border-slate-700/50">
            <h3 class="font-semibold text-slate-800 dark:text-white flex items-center gap-2">
              <span class="material-symbols-outlined text-primary">vaccines</span>
              Log Transfusion
            </h3>
            <p class="text-sm text-slate-500 mt-1">Record a new blood transfusion</p>
          </div>
          <form class="p-5 space-y-5" @submit.prevent="submitTransfusion">
            <div class="grid grid-cols-1 md:grid-cols-2 gap-5">
              <!-- Blood Inventory ID -->
              <div>
                <label class="block text-sm font-medium text-slate-700 dark:text-slate-300 mb-1.5">Blood Inventory Unit <span class="text-red-500">*</span></label>
                <select v-model="form.blood_inventory_id" required class="w-full px-4 py-2.5 rounded-lg border border-slate-200 dark:border-slate-600 bg-white dark:bg-slate-700 text-sm focus:ring-2 focus:ring-primary/20 focus:border-primary outline-none">
                  <option value="" disabled>Select blood unit</option>
                  <option v-for="unit in availableUnits" :key="unit.id" :value="unit.id">
                    {{ unit.blood_type }} — ID: {{ unit.id.slice(0, 8) }}… ({{ unit.quantity }} units, expires {{ formatDate(unit.expiry_date) }})
                  </option>
                </select>
                <p v-if="availableUnits.length === 0" class="text-xs text-slate-400 mt-1">No available blood units found.</p>
              </div>

              <!-- Blood Request -->
              <div>
                <label class="block text-sm font-medium text-slate-700 dark:text-slate-300 mb-1.5">Linked Pending Request <span class="text-red-500">*</span></label>
                <select v-model="form.request_id" required class="w-full px-4 py-2.5 rounded-lg border border-slate-200 dark:border-slate-600 bg-white dark:bg-slate-700 text-sm focus:ring-2 focus:ring-primary/20 focus:border-primary outline-none">
                  <option value="" disabled>Select a pending request</option>
                  <option v-for="req in pendingRequests" :key="req.id" :value="req.id">
                    {{ req.blood_type }} — {{ req.quantity }} units ({{ formatDate(req.request_date) }})
                  </option>
                </select>
              </div>
            </div>

            <!-- Messages -->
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
                <span class="material-symbols-outlined text-lg" v-else>save</span>
                {{ submitting ? 'Saving...' : 'Log Transfusion' }}
              </button>
            </div>
          </form>
        </div>

        <!-- Transfusion Records Table -->
        <div class="bg-white dark:bg-slate-800/50 rounded-xl border border-slate-200 dark:border-slate-700/50">
          <div class="p-5 border-b border-slate-200 dark:border-slate-700/50 flex items-center justify-between">
            <h3 class="font-semibold text-slate-800 dark:text-white">Transfusion Records</h3>
            <span class="text-xs text-slate-500">{{ transfusions.length }} total records</span>
          </div>
          <div class="overflow-x-auto">
            <table class="w-full text-sm">
              <thead>
                <tr class="text-left text-xs text-slate-500 border-b border-slate-100 dark:border-slate-700/50">
                  <th class="p-4 font-medium">#</th>
                  <th class="p-4 font-medium">Blood Type</th>
                  <th class="p-4 font-medium">Quantity</th>
                  <th class="p-4 font-medium">Date</th>
                  <th class="p-4 font-medium">Unit ID</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="(t, idx) in paginatedTransfusions" :key="t.id" class="border-b border-slate-50 dark:border-slate-700/30 hover:bg-slate-50/50 dark:hover:bg-slate-700/20">
                  <td class="p-4 text-slate-500">{{ (currentPage - 1) * perPage + idx + 1 }}</td>
                  <td class="p-4">
                    <span class="inline-flex items-center justify-center w-10 h-10 rounded-lg bg-red-50 dark:bg-red-900/30 text-red-600 font-bold text-sm">{{ t.blood_inventory?.blood_type ?? '—' }}</span>
                  </td>
                  <td class="p-4 text-slate-700 dark:text-slate-300">{{ t.blood_inventory?.quantity ?? '—' }} units</td>
                  <td class="p-4 text-slate-500">{{ formatDate(t.transfusion_date) }}</td>
                  <td class="p-4">
                    <span class="text-xs font-mono text-slate-500 bg-slate-50 dark:bg-slate-700 px-2 py-1 rounded">{{ t.blood_inventory_id?.slice(0, 8) ?? '—' }}…</span>
                  </td>
                </tr>
                <tr v-if="transfusions.length === 0">
                  <td colspan="5" class="p-8 text-center text-slate-400">No transfusion records</td>
                </tr>
              </tbody>
            </table>
          </div>

          <!-- Pagination -->
          <div v-if="totalPages > 1" class="p-4 border-t border-slate-200 dark:border-slate-700/50 flex items-center justify-between">
            <p class="text-xs text-slate-500">Page {{ currentPage }} of {{ totalPages }}</p>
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
const { apiFetch } = useApi()

const form = reactive({
  blood_inventory_id: '',
  request_id: '',
})

const submitting = ref(false)
const successMsg = ref('')
const errorMsg = ref('')
const transfusions = ref<any[]>([])
const availableUnits = ref<any[]>([])
const pendingRequests = ref<any[]>([])
const currentPage = ref(1)
const perPage = 10

const paginatedTransfusions = computed(() => {
  const start = (currentPage.value - 1) * perPage
  return transfusions.value.slice(start, start + perPage)
})

const totalPages = computed(() => Math.max(1, Math.ceil(transfusions.value.length / perPage)))

function formatDate(d: string) {
  if (!d) return '—'
  return new Date(d).toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' })
}

async function fetchData() {
  const workplaceId = user.value?.workplace_id
  try {
    const data = await gqlQuery<any>(`
      query($hospitalId: uuid!) {
        transfusions(where: {hospital_id: {_eq: $hospitalId}}, order_by: {transfusion_date: desc}) {
          id blood_inventory_id transfusion_date hospital_id
          blood_inventory { blood_type quantity is_safe }
        }
        blood_requests(where: {hospital_id: {_eq: $hospitalId}, status: {_eq: "pending"}}, order_by: {request_date: desc}) {
          id blood_type quantity request_date
        }
        blood_inventory(where: {is_safe: {_eq: true}}, order_by: {expiry_date: asc}) {
          id blood_type quantity expiry_date collection_date
        }
      }
    `, { hospitalId: workplaceId })

    transfusions.value = data.transfusions ?? []
    pendingRequests.value = data.blood_requests ?? []
    availableUnits.value = data.blood_inventory ?? []
  } catch (e) {
    console.error('Failed to fetch transfusion data:', e)
  }
}

async function submitTransfusion() {
  successMsg.value = ''
  errorMsg.value = ''
  submitting.value = true

  try {
    const body: any = {
      blood_inventory_id: form.blood_inventory_id,
      request_id: form.request_id,
    }

    await apiFetch('/hospital/log-transfusion', {
      method: 'POST',
      body,
    })

    successMsg.value = 'Transfusion recorded successfully!'
    form.blood_inventory_id = ''
    form.request_id = ''
    await fetchData()
  } catch (e: any) {
    errorMsg.value = e?.message || 'Failed to log transfusion'
  } finally {
    submitting.value = false
  }
}

onMounted(fetchData)
</script>
<!-- gogreen-145 -->
