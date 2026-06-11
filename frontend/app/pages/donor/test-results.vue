<template>
  <div class="space-y-8">
    <section>
      <h1 class="text-3xl font-black text-slate-800 dark:text-slate-100 tracking-tight">Health Test Results</h1>
      <p class="text-slate-500 dark:text-slate-400 mt-1">Track your vitals and health screening results over time.</p>
    </section>

    <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
      <div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm p-5 flex items-center gap-4">
        <div class="w-12 h-12 bg-primary/10 text-primary rounded-lg flex items-center justify-center">
          <span class="material-symbols-outlined text-2xl">bloodtype</span>
        </div>
        <div>
          <p class="text-xs text-slate-500 font-semibold uppercase tracking-wider">Blood Type</p>
          <p class="text-2xl font-black text-slate-800 dark:text-slate-100">{{ bloodType || '—' }}</p>
        </div>
      </div>
      <div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm p-5 flex items-center gap-4">
        <div class="w-12 h-12 bg-green-100 dark:bg-green-900/20 text-green-600 rounded-lg flex items-center justify-center">
          <span class="material-symbols-outlined text-2xl">verified</span>
        </div>
        <div>
          <p class="text-xs text-slate-500 font-semibold uppercase tracking-wider">Last Screening</p>
          <p class="text-2xl font-black text-slate-800 dark:text-slate-100">{{ lastScreeningDate || '—' }}</p>
        </div>
      </div>
      <div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm p-5 flex items-center gap-4">
        <div class="w-12 h-12 bg-blue-100 dark:bg-blue-900/20 text-blue-600 rounded-lg flex items-center justify-center">
          <span class="material-symbols-outlined text-2xl">trending_up</span>
        </div>
        <div>
          <p class="text-xs text-slate-500 font-semibold uppercase tracking-wider">Hemoglobin Trend</p>
          <p class="text-2xl font-black" :class="hemoglobinTrend === 'up' ? 'text-green-600' : hemoglobinTrend === 'down' ? 'text-red-500' : 'text-slate-800 dark:text-slate-100'">
            {{ latestHemoglobin ? `${latestHemoglobin} g/dL` : '—' }}
          </p>
        </div>
      </div>
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-2 gap-8">
      <div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm p-6">
        <h3 class="font-bold text-slate-800 dark:text-slate-100 mb-4">Hemoglobin Levels</h3>
        <div class="h-48 flex items-end gap-2">
          <div v-for="(point, idx) in hemoglobinData" :key="idx" class="flex-1 flex flex-col items-center gap-1">
            <span class="text-[10px] font-bold text-slate-500">{{ point.value }}</span>
            <div
              class="w-full rounded-t-md transition-all min-w-[16px]"
              :class="point.value >= 12.5 ? 'bg-green-500' : point.value >= 11 ? 'bg-yellow-500' : 'bg-red-500'"
              :style="{ height: `${Math.max(12, Math.round((point.value / 18) * 160))}px` }"
            ></div>
            <span class="text-[10px] text-slate-400">{{ point.label }}</span>
          </div>
        </div>
        <div class="mt-4 flex items-center gap-4 text-xs text-slate-500">
          <span class="flex items-center gap-1"><span class="w-2 h-2 rounded-full bg-green-500"></span> Normal (≥12.5)</span>
          <span class="flex items-center gap-1"><span class="w-2 h-2 rounded-full bg-yellow-500"></span> Low (11-12.5)</span>
          <span class="flex items-center gap-1"><span class="w-2 h-2 rounded-full bg-red-500"></span> Critical (&lt;11)</span>
        </div>
      </div>

      <div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm p-6">
        <h3 class="font-bold text-slate-800 dark:text-slate-100 mb-4">Blood Pressure History</h3>
        <div class="h-48 flex items-end gap-2">
          <div v-for="(point, idx) in bpData" :key="idx" class="flex-1 flex flex-col items-center gap-1">
            <span class="text-[10px] font-bold text-slate-500">{{ point.systolic }}/{{ point.diastolic }}</span>
            <div class="w-full flex flex-col gap-0.5 min-w-[16px]">
              <div
                class="w-full rounded-t-md bg-primary/70"
                :style="{ height: `${Math.max(8, Math.round((point.systolic / 180) * 100))}px` }"
              ></div>
              <div
                class="w-full rounded-b-md bg-primary/30"
                :style="{ height: `${Math.max(8, Math.round((point.diastolic / 120) * 60))}px` }"
              ></div>
            </div>
            <span class="text-[10px] text-slate-400">{{ point.label }}</span>
          </div>
        </div>
        <div class="mt-4 flex items-center gap-4 text-xs text-slate-500">
          <span class="flex items-center gap-1"><span class="w-2 h-2 rounded-full bg-primary/70"></span> Systolic</span>
          <span class="flex items-center gap-1"><span class="w-2 h-2 rounded-full bg-primary/30"></span> Diastolic</span>
        </div>
      </div>
    </div>

    <section class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm overflow-hidden">
      <div class="px-6 py-4 border-b border-slate-200 dark:border-slate-800 flex items-center justify-between">
        <h3 class="font-bold text-slate-800 dark:text-slate-100">Detailed Results</h3>
        <div class="flex gap-2">
          <button
            v-for="tab in ['All', 'Normal', 'Abnormal']"
            :key="tab"
            class="px-3 py-1 text-xs font-bold rounded-full transition-colors"
            :class="activeTab === tab ? 'bg-primary text-white' : 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400 hover:bg-slate-200'"
            @click="activeTab = tab"
          >
            {{ tab }}
          </button>
        </div>
      </div>

      <div class="overflow-x-auto">
        <table class="w-full text-sm">
          <thead class="bg-slate-50 dark:bg-slate-800">
            <tr>
              <th class="text-left px-6 py-3 text-xs text-slate-500 font-bold uppercase tracking-wider">Date</th>
              <th class="text-left px-6 py-3 text-xs text-slate-500 font-bold uppercase tracking-wider">Hemoglobin</th>
              <th class="text-left px-6 py-3 text-xs text-slate-500 font-bold uppercase tracking-wider">Blood Pressure</th>
              <th class="text-left px-6 py-3 text-xs text-slate-500 font-bold uppercase tracking-wider">Disease Screening</th>
              <th class="text-left px-6 py-3 text-xs text-slate-500 font-bold uppercase tracking-wider">Status</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100 dark:divide-slate-800">
            <tr
              v-for="result in filteredResults"
              :key="result.id"
              class="hover:bg-slate-50 dark:hover:bg-slate-800/50 transition-colors"
            >
              <td class="px-6 py-4 font-semibold text-slate-700 dark:text-slate-300">{{ formatDate(result.donation?.donation_date) }}</td>
              <td class="px-6 py-4">
                <span class="font-bold" :class="parseFloat(result.hemoglobin) >= 12.5 ? 'text-green-600' : 'text-red-500'">
                  {{ result.hemoglobin }} g/dL
                </span>
              </td>
              <td class="px-6 py-4 font-medium text-slate-600 dark:text-slate-400">{{ result.blood_pressure || '—' }}</td>
              <td class="px-6 py-4">
                <span
                  class="px-2.5 py-0.5 rounded-full text-xs font-bold"
                  :class="result.disease_screening_results === 'negative' ? 'bg-green-100 text-green-700 dark:bg-green-900/30 dark:text-green-400' : 'bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-400'"
                >
                  {{ result.disease_screening_results || '—' }}
                </span>
              </td>
              <td class="px-6 py-4">
                <span
                  class="px-2.5 py-0.5 rounded-full text-xs font-bold"
                  :class="result.is_safe ? 'bg-green-100 text-green-700 dark:bg-green-900/30 dark:text-green-400' : 'bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-400'"
                >
                  {{ result.is_safe ? 'Safe' : 'Flagged' }}
                </span>
              </td>
            </tr>
            <tr v-if="filteredResults.length === 0">
              <td colspan="5" class="px-6 py-12 text-center text-slate-400">
                <span class="material-symbols-outlined text-4xl mb-2 block">science</span>
                No test results found
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
definePageMeta({ layout: 'donor', middleware: 'auth' })

const { user } = useAuth()
const { query: gqlQuery } = useGraphql()

const activeTab = ref('All')
const bloodType = ref('')
const results = ref<any[]>([])

const hemoglobinData = computed(() =>
  results.value.slice(-8).map(r => ({
    value: parseFloat(r.hemoglobin) || 0,
    label: new Date(r.donation?.donation_date).toLocaleDateString('en-US', { month: 'short', day: 'numeric' })
  }))
)

const bpData = computed(() =>
  results.value.slice(-8).map(r => {
    const parts = (r.blood_pressure || '0/0').split('/')
    return {
      systolic: parseInt(parts[0]) || 0,
      diastolic: parseInt(parts[1]) || 0,
      label: new Date(r.donation?.donation_date).toLocaleDateString('en-US', { month: 'short', day: 'numeric' })
    }
  })
)

const latestHemoglobin = computed(() => {
  if (results.value.length === 0) return null
  return parseFloat(results.value[results.value.length - 1].hemoglobin) || null
})

const hemoglobinTrend = computed(() => {
  if (results.value.length < 2) return 'stable'
  const last = parseFloat(results.value[results.value.length - 1].hemoglobin)
  const prev = parseFloat(results.value[results.value.length - 2].hemoglobin)
  return last > prev ? 'up' : last < prev ? 'down' : 'stable'
})

const lastScreeningDate = computed(() => {
  if (results.value.length === 0) return null
  return formatDate(results.value[results.value.length - 1].donation?.donation_date)
})

const filteredResults = computed(() => {
  if (activeTab.value === 'Normal') return results.value.filter(r => r.is_safe)
  if (activeTab.value === 'Abnormal') return results.value.filter(r => !r.is_safe)
  return results.value
})

function formatDate(d: string) {
  return new Date(d).toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' })
}

onMounted(async () => {
  if (!user.value?.id) return
  try {
    const data = await gqlQuery<any>(`
      query($userId: uuid!) {
        donors(where: {user_id: {_eq: $userId}}, limit: 1) {
          blood_type
        }
        health_checks(
          where: {donation: {donor: {user_id: {_eq: $userId}}}}
        ) {
          id
          hemoglobin
          blood_pressure
          disease_screening_results
          is_safe
          donation { donation_date }
        }
      }
    `, { userId: user.value.id })

    bloodType.value = data.donors?.[0]?.blood_type || ''
    results.value = data.health_checks || []
  } catch (e) {
    console.error('Test results fetch error:', e)
  }
})
</script>
<!-- gogreen-62 -->
