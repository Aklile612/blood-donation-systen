<template>
  <header class="sticky top-0 z-30 bg-white/80 dark:bg-background-dark/80 backdrop-blur-md border-b border-primary/5 px-4 md:px-8 py-4 flex items-center justify-between">
    <div class="flex items-center gap-3">
      <button class="lg:hidden p-2 text-slate-500 hover:bg-slate-100 dark:hover:bg-white/5 rounded-lg" @click="mobileOpen = true">
        <span class="material-symbols-outlined">menu</span>
      </button>
      <h1 class="text-xl font-bold text-slate-800 dark:text-slate-100 hidden sm:block">{{ pageTitle }}</h1>
    </div>
    <div class="flex items-center gap-4">
      <div
        v-if="eligibility"
        class="hidden md:flex px-4 py-2 rounded-lg items-center gap-2"
        :class="eligibility.can_donate ? 'bg-green-100 dark:bg-green-900/30' : 'bg-orange-100 dark:bg-orange-900/30'"
      >
        <span
          class="material-symbols-outlined text-sm"
          :class="eligibility.can_donate ? 'text-green-600' : 'text-orange-500'"
        >{{ eligibility.can_donate ? 'check_circle' : 'schedule' }}</span>
        <span
          class="text-xs font-bold uppercase tracking-wider"
          :class="eligibility.can_donate ? 'text-green-700 dark:text-green-400' : 'text-orange-600 dark:text-orange-400'"
        >
          {{ eligibility.can_donate ? 'Eligible Now' : `Next Eligible: ${nextEligibleDate}` }}
        </span>
      </div>
      <NuxtLink to="/donor/notifications" class="relative p-2 rounded-lg hover:bg-primary/5 text-slate-600 transition-colors">
        <span class="material-symbols-outlined">notifications</span>
        <span
          v-if="unreadCount > 0"
          class="absolute -top-0.5 -right-0.5 min-w-[18px] h-[18px] flex items-center justify-center bg-primary text-white text-[10px] font-bold rounded-full px-1 border-2 border-white dark:border-background-dark"
        >
          {{ unreadCount > 99 ? '99+' : unreadCount }}
        </span>
      </NuxtLink>
      <div class="h-8 w-px bg-slate-200 dark:bg-slate-700"></div>
      <NuxtLink to="/donor/settings" class="flex items-center gap-3 group">
        <div class="w-10 h-10 rounded-full bg-primary/10 flex items-center justify-center text-primary font-bold text-sm">
          {{ userInitial }}
        </div>
        <span class="text-sm font-medium group-hover:text-primary transition-colors hidden sm:block">{{ user?.full_name || 'Donor' }}</span>
      </NuxtLink>
    </div>
  </header>
</template>

<script setup lang="ts">
const route = useRoute()
const { user } = useAuth()
const { query: gqlQuery } = useGraphql()
const { apiFetch } = useApi()

const unreadCount = useState<number>('unread_notifications', () => 0)
const mobileOpen = useState<boolean>('sidebar_open', () => false)
const eligibility = ref<{ can_donate: boolean; days_left: number; message: string } | null>(null)

const userInitial = computed(() => {
  return user.value?.full_name?.charAt(0)?.toUpperCase() || 'D'
})

const nextEligibleDate = computed(() => {
  if (!eligibility.value || eligibility.value.can_donate) return ''
  const date = new Date()
  date.setDate(date.getDate() + eligibility.value.days_left)
  return date.toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' })
})

const pageTitles: Record<string, string> = {
  '/donor': 'Donor Dashboard',
  '/donor/history': 'Donation History',
  '/donor/eligibility': 'Eligibility Status',
  '/donor/test-results': 'Test Results',
  '/donor/appointments': 'Appointment Bookings',
  '/donor/notifications': 'Notifications & Reminders',
  '/donor/achievements': 'Achievements & Badges',
  '/donor/settings': 'Settings & Profile',
}

const pageTitle = computed(() => pageTitles[route.path] || 'Dashboard')

async function fetchUnreadCount() {
  if (!user.value?.id) return
  try {
    const data = await gqlQuery<any>(`
      query($userId: uuid!) {
        notifications_aggregate(where: {user_id: {_eq: $userId}, read_at: {_is_null: true}}) {
          aggregate { count }
        }
      }
    `, { userId: user.value.id })
    unreadCount.value = data.notifications_aggregate?.aggregate?.count ?? 0
  } catch (e) {
    console.error('Failed to fetch unread count:', e)
  }
}

async function fetchEligibility() {
  try {
    const data = await apiFetch<any>('/donors/eligibility')
    eligibility.value = data
  } catch (e) {
    console.error('Failed to fetch eligibility:', e)
  }
}

let interval: ReturnType<typeof setInterval>

onMounted(() => {
  fetchUnreadCount()
  fetchEligibility()
  interval = setInterval(fetchUnreadCount, 30000)
})

watch(() => route.path, () => {
  fetchEligibility()
})

onUnmounted(() => clearInterval(interval))
</script>
<!-- gogreen-118 -->
