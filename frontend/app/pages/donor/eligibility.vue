<template>
  <div class="space-y-8">
    <section>
      <h1 class="text-3xl font-black text-slate-800 dark:text-slate-100 tracking-tight">Eligibility Status</h1>
      <p class="text-slate-500 dark:text-slate-400 mt-1">Know when you can donate next and track your donation intervals.</p>
    </section>

    <section class="bg-white dark:bg-slate-900 rounded-xl shadow-sm border border-slate-200 dark:border-slate-800 p-8 flex flex-col md:flex-row items-center gap-10">
      <div class="relative w-48 h-48">
        <svg class="w-full h-full transform -rotate-90">
          <circle class="text-slate-100 dark:text-slate-800" cx="96" cy="96" fill="transparent" r="88" stroke="currentColor" stroke-width="12" />
          <circle class="text-primary" cx="96" cy="96" fill="transparent" r="88" stroke="currentColor" :stroke-dasharray="553" :stroke-dashoffset="553 - (553 * progressPercent / 100)" stroke-width="12" />
        </svg>
        <div class="absolute inset-0 flex flex-col items-center justify-center text-center">
          <span class="text-4xl font-black text-slate-800 dark:text-slate-100">{{ progressPercent }}%</span>
          <span class="text-xs text-slate-500 uppercase tracking-widest font-bold">Progress</span>
        </div>
      </div>
      <div class="flex-1 space-y-4">
        <div>
          <h2 class="text-2xl font-bold text-slate-900 dark:text-slate-100">
            {{ daysLeft > 0 ? `Next Eligible in ${daysLeft} Days` : 'You Are Eligible!' }}
          </h2>
          <p class="text-slate-500 font-medium">
            {{ daysLeft > 0 ? `Available on ` : 'You can donate blood now!' }}
            <span v-if="daysLeft > 0" class="text-primary">{{ eligibleDate }}</span>
          </p>
        </div>
        <div class="bg-primary/5 border border-primary/20 p-4 rounded-lg flex items-center gap-3">
          <span class="material-symbols-outlined text-primary">volunteer_activism</span>
          <p class="text-sm font-semibold text-slate-700 dark:text-slate-300">You've saved {{ livesCount }} lives so far - keep it up!</p>
        </div>
        <div class="pt-2">
          <NuxtLink
            v-if="daysLeft <= 0"
            to="/donor/appointments"
            class="bg-primary text-white font-bold px-8 py-3 rounded-lg flex items-center gap-2 w-fit hover:bg-primary/90 transition-colors"
          >
            <span class="material-symbols-outlined">calendar_add_on</span>
            Schedule Donation
          </NuxtLink>
          <button
            v-else
            class="bg-slate-200 dark:bg-slate-800 text-slate-400 font-bold px-8 py-3 rounded-lg cursor-not-allowed flex items-center gap-2"
            disabled
          >
            <span class="material-symbols-outlined">calendar_add_on</span>
            Schedule Donation
          </button>
        </div>
      </div>
    </section>

    <div class="grid grid-cols-1 lg:grid-cols-3 gap-8">
      <div class="lg:col-span-2 bg-white dark:bg-slate-900 rounded-xl shadow-sm border border-slate-200 dark:border-slate-800 p-6 flex items-start gap-4">
        <div class="p-3 bg-blue-50 dark:bg-blue-900/20 text-blue-600 rounded-lg">
          <span class="material-symbols-outlined">info</span>
        </div>
        <div class="flex-1">
          <h4 class="font-bold text-slate-900 dark:text-slate-100">Donation Interval Rules</h4>
          <p class="text-sm text-slate-500 mt-1 leading-relaxed">Whole blood donations require a 90-day wait period between donations to ensure your body has time to replenish its red blood cell count.</p>
        </div>
      </div>

      <div class="bg-primary rounded-xl shadow-sm p-6 text-white flex flex-col justify-between">
        <div>
          <h4 class="font-bold text-lg leading-tight">Need help planning?</h4>
          <p class="text-white/80 text-sm mt-2">Speak with our donation coordinators to find the best time for your next visit.</p>
        </div>
        <button class="mt-4 w-full bg-white text-primary font-bold py-2 rounded-lg text-sm hover:bg-slate-100 transition-colors">
          Contact Support
        </button>
      </div>
    </div>

    <section class="space-y-4">
      <h3 class="text-lg font-bold text-slate-800 dark:text-slate-100">Preparation Tips</h3>
      <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
        <div class="bg-white dark:bg-slate-900 p-6 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm flex flex-col items-center text-center">
          <div class="w-12 h-12 bg-blue-100 dark:bg-blue-900/30 text-blue-600 rounded-full flex items-center justify-center mb-4">
            <span class="material-symbols-outlined text-3xl">water_drop</span>
          </div>
          <h5 class="font-bold">Stay Hydrated</h5>
          <p class="text-xs text-slate-500 mt-2">Drink plenty of water before and after your donation.</p>
        </div>
        <div class="bg-white dark:bg-slate-900 p-6 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm flex flex-col items-center text-center">
          <div class="w-12 h-12 bg-green-100 dark:bg-green-900/30 text-green-600 rounded-full flex items-center justify-center mb-4">
            <span class="material-symbols-outlined text-3xl">nutrition</span>
          </div>
          <h5 class="font-bold">Iron-Rich Foods</h5>
          <p class="text-xs text-slate-500 mt-2">Eat spinach, beans, or red meat to maintain iron levels.</p>
        </div>
        <div class="bg-white dark:bg-slate-900 p-6 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm flex flex-col items-center text-center">
          <div class="w-12 h-12 bg-purple-100 dark:bg-purple-900/30 text-purple-600 rounded-full flex items-center justify-center mb-4">
            <span class="material-symbols-outlined text-3xl">dark_mode</span>
          </div>
          <h5 class="font-bold">Get Rest</h5>
          <p class="text-xs text-slate-500 mt-2">Ensure you get at least 7-8 hours of sleep the night before.</p>
        </div>
      </div>
    </section>

    <section class="bg-white dark:bg-slate-900 border-2 border-primary/20 rounded-xl p-6 flex items-center gap-6">
      <div class="w-16 h-16 shrink-0 bg-primary/10 text-primary rounded-xl flex items-center justify-center">
        <span class="material-symbols-outlined text-4xl">favorite</span>
      </div>
      <div>
        <h4 class="text-lg font-bold text-slate-900 dark:text-slate-100">Your Impact Matters</h4>
        <p class="text-slate-600 dark:text-slate-400 mt-1">
          Every donation saves up to 3 lives. You have contributed {{ totalDonations }} donations so far!
        </p>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
definePageMeta({ layout: 'donor', middleware: 'auth' })

const { user } = useAuth()
const { query } = useGraphql()
const { apiFetch } = useApi()

const daysLeft = ref(0)
const eligibleDate = ref('')
const totalDonations = ref(0)
const livesCount = computed(() => totalDonations.value * 3)
const progressPercent = computed(() => {
  if (daysLeft.value <= 0) return 100
  return Math.min(100, Math.round(((90 - daysLeft.value) / 90) * 100))
})

onMounted(async () => {
  if (!user.value?.id) return
  try {
    // Get donation count from GraphQL
    const data = await query<any>(`
      query($userId: uuid!) {
        donations_aggregate(where: {donor: {user_id: {_eq: $userId}}}) {
          aggregate { count }
        }
      }
    `, { userId: user.value.id })

    totalDonations.value = data.donations_aggregate?.aggregate?.count || 0

    // Use the backend eligibility endpoint for accurate calculation
    const elig = await apiFetch<{ can_donate: boolean; message: string; days_left: number }>('/donors/eligibility')
    daysLeft.value = elig.days_left

    if (elig.days_left > 0) {
      const eligible = new Date(Date.now() + elig.days_left * 24 * 60 * 60 * 1000)
      eligibleDate.value = eligible.toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' })
    }
  } catch (e) {
    console.error('Eligibility fetch error:', e)
  }
})
</script>
<!-- gogreen-152 -->
