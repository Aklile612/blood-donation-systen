<template>
  <header class="h-16 bg-white dark:bg-background-dark border-b border-slate-200 dark:border-slate-800 flex items-center justify-between px-4 md:px-8 sticky top-0 z-30">
    <div class="flex items-center gap-3">
      <button class="lg:hidden p-2 text-slate-500 hover:bg-slate-100 dark:hover:bg-white/5 rounded-lg" @click="mobileOpen = true">
        <span class="material-symbols-outlined">menu</span>
      </button>
      <h1 class="text-lg font-bold text-slate-800 dark:text-slate-100 hidden sm:block">{{ pageTitle }}</h1>
    </div>
    <div class="flex items-center gap-3">
      <NuxtLink to="/donor/notifications" class="relative p-2 text-slate-500 hover:bg-slate-100 dark:hover:bg-white/5 rounded-lg transition-colors">
        <span class="material-symbols-outlined">notifications</span>
        <span
          v-if="unreadCount > 0"
          class="absolute -top-0.5 -right-0.5 min-w-[18px] h-[18px] flex items-center justify-center bg-primary text-white text-[10px] font-bold rounded-full px-1 border-2 border-white dark:border-background-dark"
        >
          {{ unreadCount > 99 ? '99+' : unreadCount }}
        </span>
      </NuxtLink>
      <div class="h-8 w-px bg-slate-200 dark:bg-slate-800"></div>
      <NuxtLink to="/donor/settings" class="flex items-center gap-3 group">
        <div class="size-8 rounded-full bg-primary/10 flex items-center justify-center text-primary font-bold text-sm">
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

const unreadCount = useState<number>('unread_notifications', () => 0)
const mobileOpen = useState<boolean>('sidebar_open', () => false)

const userInitial = computed(() => {
  return user.value?.full_name?.charAt(0)?.toUpperCase() || 'D'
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

let interval: ReturnType<typeof setInterval>

onMounted(() => {
  fetchUnreadCount()
  interval = setInterval(fetchUnreadCount, 30000)
})

onUnmounted(() => clearInterval(interval))
</script>
