<template>
  <div class="space-y-8">
    <!-- Summary Stats -->
    <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
      <div class="bg-white dark:bg-slate-900 p-6 rounded-xl border border-primary/20 shadow-sm relative overflow-hidden">
        <div class="flex flex-col gap-1">
          <span class="text-slate-500 dark:text-slate-400 text-sm font-medium">Total Flagged Units</span>
          <span class="text-3xl font-bold text-primary">{{ stats.totalFlagged }}</span>
        </div>
        <div class="absolute right-6 top-1/2 -translate-y-1/2 opacity-10">
          <span class="material-symbols-outlined !text-6xl text-primary">warning</span>
        </div>
      </div>
      <div class="bg-white dark:bg-slate-900 p-6 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm relative overflow-hidden">
        <div class="flex flex-col gap-1">
          <span class="text-slate-500 dark:text-slate-400 text-sm font-medium">Safe Donations</span>
          <span class="text-3xl font-bold">{{ stats.safe }}</span>
        </div>
        <div class="absolute right-6 top-1/2 -translate-y-1/2 opacity-10">
          <span class="material-symbols-outlined !text-6xl text-emerald-500">task_alt</span>
        </div>
      </div>
      <div class="bg-white dark:bg-slate-900 p-6 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm relative overflow-hidden">
        <div class="flex flex-col gap-1">
          <span class="text-slate-500 dark:text-slate-400 text-sm font-medium">Rejected Donations</span>
          <span class="text-3xl font-bold text-slate-600 dark:text-slate-300">{{ stats.rejected }}</span>
        </div>
        <div class="absolute right-6 top-1/2 -translate-y-1/2 opacity-10">
          <span class="material-symbols-outlined !text-6xl text-slate-500">block</span>
        </div>
      </div>
    </div>

    <!-- Filters -->
    <div class="bg-white dark:bg-slate-900 p-4 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm flex flex-wrap items-center gap-4">
      <div class="relative flex-1 max-w-sm">
        <span class="material-symbols-outlined absolute left-3 top-1/2 -translate-y-1/2 text-slate-400">search</span>
        <input
          v-model="search"
          class="w-full pl-10 pr-4 py-2 bg-slate-50 dark:bg-slate-800 border-none rounded-lg text-sm focus:ring-2 focus:ring-primary/50"
          placeholder="Search by donor name..."
          type="text"
        />
      </div>
      <select v-model="bloodFilter" class="bg-slate-50 dark:bg-slate-800 border-none rounded-lg text-sm px-3 py-2 focus:ring-1 focus:ring-primary">
        <option value="">All Blood Types</option>
        <option v-for="bt in bloodTypes" :key="bt" :value="bt">{{ bt }}</option>
      </select>
    </div>

    <!-- Main Table -->
    <div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm overflow-hidden">
      <table class="w-full text-left text-sm border-collapse">
        <thead>
          <tr class="bg-slate-50 dark:bg-slate-800/50 border-b border-slate-200 dark:border-slate-800">
            <th class="p-4 font-semibold text-slate-700 dark:text-slate-200">Donor</th>
            <th class="p-4 font-semibold text-slate-700 dark:text-slate-200">Blood Type</th>
            <th class="p-4 font-semibold text-slate-700 dark:text-slate-200">Hemoglobin</th>
            <th class="p-4 font-semibold text-slate-700 dark:text-slate-200">Blood Pressure</th>
            <th class="p-4 font-semibold text-slate-700 dark:text-slate-200">Disease Screening</th>
            <th class="p-4 font-semibold text-slate-700 dark:text-slate-200">Donation Status</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-200 dark:divide-slate-800">
          <tr
            v-for="hc in filteredFlagged"
            :key="hc.id"
            class="bg-red-50/50 dark:bg-primary/5 border-l-4 border-l-primary hover:bg-red-100/50 transition-colors"
          >
            <td class="p-4 font-medium">{{ hc.donation?.donor?.user?.full_name || 'Unknown' }}</td>
            <td class="p-4">
              <span class="px-2 py-1 rounded bg-slate-100 dark:bg-slate-800 font-bold text-xs">{{ hc.donation?.donor?.blood_type || '—' }}</span>
            </td>
            <td class="p-4" :class="isLowHemoglobin(hc.hemoglobin) ? 'text-primary font-medium' : ''">
              {{ hc.hemoglobin ? hc.hemoglobin + ' g/dL' : '—' }}
            </td>
            <td class="p-4">{{ hc.blood_pressure || '—' }}</td>
            <td class="p-4">
              <span
                class="px-2 py-1 rounded-full text-xs font-medium"
                :class="hc.disease_screening_results === 'all_clear' ? 'bg-green-100 text-green-700' : 'bg-primary/10 text-primary'"
              >
                {{ hc.disease_screening_results || '—' }}
              </span>
            </td>
            <td class="p-4">
              <span class="flex items-center gap-1.5 text-primary font-semibold text-xs">
                <span class="w-1.5 h-1.5 rounded-full bg-primary"></span>
                {{ hc.donation?.status || 'rejected' }}
              </span>
            </td>
          </tr>
          <tr v-if="filteredFlagged.length === 0">
            <td colspan="6" class="p-8 text-center text-slate-400">No flagged units found.</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup lang="ts">
definePageMeta({ layout: 'staff', middleware: 'staff-auth' })

const { user } = useAuth()
const { query } = useGraphql()

const bloodTypes = ['A+', 'A-', 'B+', 'B-', 'O+', 'O-', 'AB+', 'AB-']
const search = ref('')
const bloodFilter = ref('')

const stats = ref({ totalFlagged: 0, safe: 0, rejected: 0 })
const flaggedUnits = ref<any[]>([])

const filteredFlagged = computed(() => {
  return flaggedUnits.value.filter((hc: any) => {
    const name = hc.donation?.donor?.user?.full_name?.toLowerCase() || ''
    const bt = hc.donation?.donor?.blood_type || ''
    if (search.value && !name.includes(search.value.toLowerCase())) return false
    if (bloodFilter.value && bt !== bloodFilter.value) return false
    return true
  })
})

function isLowHemoglobin(val: number) {
  return val && val < 12.5
}

onMounted(async () => {
  if (!user.value?.workplace_id) return
  try {
    const data = await query<any>(`
      query($workplaceId: uuid!) {
        flagged: health_checks(where: {is_safe: {_eq: false}, donation: {blood_bank_id: {_eq: $workplaceId}}}, order_by: {id: desc}, limit: 100) {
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
        flagged_count: health_checks_aggregate(where: {is_safe: {_eq: false}, donation: {blood_bank_id: {_eq: $workplaceId}}}) {
          aggregate { count }
        }
        safe_count: health_checks_aggregate(where: {is_safe: {_eq: true}, donation: {blood_bank_id: {_eq: $workplaceId}}}) {
          aggregate { count }
        }
        rejected_count: donations_aggregate(where: {blood_bank_id: {_eq: $workplaceId}, status: {_eq: "rejected"}}) {
          aggregate { count }
        }
      }
    `, { workplaceId: user.value.workplace_id })

    flaggedUnits.value = data.flagged || []
    stats.value = {
      totalFlagged: data.flagged_count?.aggregate?.count ?? 0,
      safe: data.safe_count?.aggregate?.count ?? 0,
      rejected: data.rejected_count?.aggregate?.count ?? 0,
    }
  } catch (e) {
    console.error('Flagged units fetch error:', e)
  }
})
</script>
