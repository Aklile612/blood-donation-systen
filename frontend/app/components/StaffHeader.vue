<template>
  <header class="sticky top-0 z-30 bg-white/80 dark:bg-slate-900/80 backdrop-blur-md border-b border-primary/5 px-4 md:px-8 py-4 flex items-center justify-between">
    <div class="flex items-center gap-3">
      <button class="lg:hidden p-2 text-slate-500 hover:bg-slate-100 dark:hover:bg-white/5 rounded-lg" @click="mobileOpen = true">
        <span class="material-symbols-outlined">menu</span>
      </button>
      <h2 class="text-xl font-bold text-slate-800 dark:text-slate-100 hidden sm:block">{{ pageTitle }}</h2>
    </div>
    <div class="flex items-center gap-4">
      <NuxtLink to="/staff/notifications" class="relative p-2 rounded-lg hover:bg-primary/5 text-slate-600 transition-colors">
        <span class="material-symbols-outlined">notifications</span>
        <span
          v-if="unreadCount > 0"
          class="absolute -top-0.5 -right-0.5 min-w-[18px] h-[18px] flex items-center justify-center bg-primary text-white text-[10px] font-bold rounded-full px-1 border-2 border-white dark:border-slate-900"
        >
          {{ unreadCount > 99 ? '99+' : unreadCount }}
        </span>
      </NuxtLink>
      <div class="h-8 w-px bg-slate-200 dark:bg-slate-700"></div>
      <div class="flex items-center gap-3">
        <div class="text-right hidden sm:block">
          <p class="text-sm font-semibold">{{ user?.full_name || 'Staff' }}</p>
          <p class="text-xs text-slate-500">Blood Bank Staff</p>
        </div>
        <div class="w-10 h-10 rounded-full bg-primary/10 flex items-center justify-center text-primary font-bold text-sm">
          {{ userInitial }}
        </div>
      </div>
    </div>
  </header>
</template>

<script setup lang="ts">
const route = useRoute()
const { user } = useAuth()
const { query: gqlQuery } = useGraphql()

const unreadCount = useState<number>('staff_unread_notifications', () => 0)
const mobileOpen = useState<boolean>('staff_sidebar_open', () => false)

const userInitial = computed(() => user.value?.full_name?.charAt(0)?.toUpperCase() || 'S')

const pageTitles: Record<string, string> = {
  '/staff': 'Dashboard Overview',
  '/staff/donors': 'Donor Management',
  '/staff/inventory': 'Blood Inventory',
  '/staff/appointments': 'Appointments Management',
  '/staff/health-checks': 'Health Checks & Screening',
  '/staff/flagged-units': 'Flagged Units',
  '/staff/notifications': 'Notifications & Alerts',
  '/staff/settings': 'Settings',
  '/staff/change-password': 'Change Password',
}

const pageTitle = computed(() => pageTitles[route.path] || 'Staff Portal')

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
<!-- gogreen-151 -->
<!-- gogreen-179 -->
<!-- gogreen-192 -->
