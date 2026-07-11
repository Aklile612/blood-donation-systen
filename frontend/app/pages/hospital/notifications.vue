<template>
  <div class="space-y-8">
        <!-- Summary Cards -->
        <div class="grid grid-cols-1 sm:grid-cols-3 gap-5">
          <div class="bg-white dark:bg-slate-800/50 rounded-xl border border-slate-200 dark:border-slate-700/50 p-5">
            <div class="flex items-center justify-between mb-3">
              <span class="text-xs font-semibold uppercase tracking-wider text-slate-500">Unread</span>
              <div class="w-10 h-10 rounded-lg flex items-center justify-center bg-primary/10">
                <span class="material-symbols-outlined text-xl text-primary">mark_email_unread</span>
              </div>
            </div>
            <p class="text-3xl font-bold text-slate-800 dark:text-white">{{ unreadCount }}</p>
          </div>
          <div class="bg-white dark:bg-slate-800/50 rounded-xl border border-slate-200 dark:border-slate-700/50 p-5">
            <div class="flex items-center justify-between mb-3">
              <span class="text-xs font-semibold uppercase tracking-wider text-slate-500">Request Updates</span>
              <div class="w-10 h-10 rounded-lg flex items-center justify-center bg-blue-50 dark:bg-blue-900/20">
                <span class="material-symbols-outlined text-xl text-blue-600">update</span>
              </div>
            </div>
            <p class="text-3xl font-bold text-slate-800 dark:text-white">{{ requestUpdatesCount }}</p>
          </div>
          <div class="bg-white dark:bg-slate-800/50 rounded-xl border border-slate-200 dark:border-slate-700/50 p-5">
            <div class="flex items-center justify-between mb-3">
              <span class="text-xs font-semibold uppercase tracking-wider text-slate-500">Inventory Alerts</span>
              <div class="w-10 h-10 rounded-lg flex items-center justify-center bg-amber-50 dark:bg-amber-900/20">
                <span class="material-symbols-outlined text-xl text-amber-600">inventory</span>
              </div>
            </div>
            <p class="text-3xl font-bold text-slate-800 dark:text-white">{{ inventoryAlertsCount }}</p>
          </div>
        </div>

        <!-- Filter Tabs -->
        <div class="flex gap-2">
          <button
            v-for="tab in tabs"
            :key="tab.value"
            @click="activeTab = tab.value"
            class="px-4 py-2 rounded-lg text-sm font-medium transition-colors"
            :class="activeTab === tab.value
              ? 'bg-primary text-white'
              : 'bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-400 hover:bg-primary/5 hover:text-primary'"
          >
            {{ tab.label }}
          </button>
        </div>

        <!-- Mark All Read -->
        <div class="flex justify-end" v-if="unreadCount > 0">
          <button @click="markAllRead" class="text-xs text-primary hover:underline font-medium flex items-center gap-1">
            <span class="material-symbols-outlined text-sm">done_all</span>
            Mark all as read
          </button>
        </div>

        <!-- Notification Feed -->
        <div class="space-y-3">
          <div
            v-for="n in filteredNotifications"
            :key="n.id"
            class="bg-white dark:bg-slate-800/50 rounded-xl border border-slate-200 dark:border-slate-700/50 p-4 flex items-start gap-4 transition-colors"
            :class="{ 'border-l-4': true, [borderColor(n.type)]: true, 'opacity-60': n.read_at }"
          >
            <div class="w-10 h-10 rounded-lg flex items-center justify-center flex-shrink-0" :class="iconBg(n.type)">
              <span class="material-symbols-outlined text-xl" :class="iconColor(n.type)">{{ iconName(n.type) }}</span>
            </div>
            <div class="flex-1 min-w-0">
              <div class="flex items-center justify-between gap-2">
                <p class="text-sm font-semibold text-slate-800 dark:text-white capitalize">{{ n.type?.replace(/_/g, ' ') || 'Notification' }}</p>
                <span class="text-xs text-slate-400 whitespace-nowrap">{{ formatRelative(n.sent_at) }}</span>
              </div>
              <p class="text-sm text-slate-600 dark:text-slate-400 mt-1">{{ n.content }}</p>
            </div>
            <button
              v-if="!n.read_at"
              @click="markRead(n.id)"
              class="p-1.5 text-slate-400 hover:text-primary flex-shrink-0"
              title="Mark as read"
            >
              <span class="material-symbols-outlined text-lg">check</span>
            </button>
          </div>
          <div v-if="filteredNotifications.length === 0" class="text-center py-12 text-slate-400">
            <span class="material-symbols-outlined text-4xl block mb-2">notifications_off</span>
            <p class="text-sm">No notifications in this category</p>
          </div>
        </div>
  </div>
</template>

<script setup lang="ts">
definePageMeta({ layout: 'hospital', middleware: ['hospital-auth'] })

const { user } = useAuth()
const { query: gqlQuery } = useGraphql()

const notifications = ref<any[]>([])
const activeTab = ref('all')

const tabs = [
  { label: 'All', value: 'all' },
  { label: 'Request Updates', value: 'request' },
  { label: 'Inventory Alerts', value: 'inventory' },
  { label: 'General', value: 'general' },
]

const unreadCount = computed(() => notifications.value.filter(n => !n.read_at).length)
const requestUpdatesCount = computed(() => notifications.value.filter(n => n.type?.includes('request')).length)
const inventoryAlertsCount = computed(() => notifications.value.filter(n => n.type?.includes('inventory') || n.type?.includes('alert')).length)

const filteredNotifications = computed(() => {
  if (activeTab.value === 'all') return notifications.value
  if (activeTab.value === 'request') return notifications.value.filter(n => n.type?.includes('request'))
  if (activeTab.value === 'inventory') return notifications.value.filter(n => n.type?.includes('inventory') || n.type?.includes('alert'))
  return notifications.value.filter(n => !n.type?.includes('request') && !n.type?.includes('inventory') && !n.type?.includes('alert'))
})

function borderColor(type: string) {
  if (type?.includes('request')) return '!border-l-blue-500'
  if (type?.includes('inventory') || type?.includes('alert')) return '!border-l-amber-500'
  return '!border-l-slate-300'
}

function iconBg(type: string) {
  if (type?.includes('request')) return 'bg-blue-50 dark:bg-blue-900/20'
  if (type?.includes('inventory') || type?.includes('alert')) return 'bg-amber-50 dark:bg-amber-900/20'
  return 'bg-slate-100 dark:bg-slate-700'
}

function iconColor(type: string) {
  if (type?.includes('request')) return 'text-blue-600'
  if (type?.includes('inventory') || type?.includes('alert')) return 'text-amber-600'
  return 'text-slate-500'
}

function iconName(type: string) {
  if (type?.includes('request')) return 'assignment'
  if (type?.includes('inventory') || type?.includes('alert')) return 'warning'
  return 'info'
}

function formatRelative(d: string) {
  if (!d) return ''
  const diff = Date.now() - new Date(d).getTime()
  const mins = Math.floor(diff / 60000)
  if (mins < 1) return 'Just now'
  if (mins < 60) return `${mins}m ago`
  const hours = Math.floor(mins / 60)
  if (hours < 24) return `${hours}h ago`
  const days = Math.floor(hours / 24)
  return `${days}d ago`
}

async function fetchNotifications() {
  try {
    const data = await gqlQuery<any>(`
      query($userId: uuid!) {
        notifications(where: {user_id: {_eq: $userId}}, order_by: {sent_at: desc}) {
          id type content sent_at read_at user_id
        }
      }
    `, { userId: user.value?.id })
    notifications.value = data.notifications ?? []
  } catch (e) {
    console.error('Failed to fetch notifications:', e)
  }
}

async function markRead(id: string) {
  try {
    await gqlQuery<any>(`
      mutation($id: uuid!, $readAt: timestamptz!) {
        update_notifications_by_pk(pk_columns: {id: $id}, _set: {read_at: $readAt}) { id }
      }
    `, { id, readAt: new Date().toISOString() })
    const n = notifications.value.find(n => n.id === id)
    if (n) n.read_at = new Date().toISOString()

    // Update header unread count
    const headerCount = useState<number>('hospital_unread_notifications')
    headerCount.value = notifications.value.filter(n => !n.read_at).length
  } catch (e) {
    console.error('Failed to mark read:', e)
  }
}

async function markAllRead() {
  try {
    await gqlQuery<any>(`
      mutation($userId: uuid!, $readAt: timestamptz!) {
        update_notifications(where: {user_id: {_eq: $userId}, read_at: {_is_null: true}}, _set: {read_at: $readAt}) {
          affected_rows
        }
      }
    `, { userId: user.value?.id, readAt: new Date().toISOString() })
    notifications.value.forEach(n => { if (!n.read_at) n.read_at = new Date().toISOString() })

    const headerCount = useState<number>('hospital_unread_notifications')
    headerCount.value = 0
  } catch (e) {
    console.error('Failed to mark all read:', e)
  }
}

onMounted(fetchNotifications)
</script>
<!-- gogreen-134 -->
<!-- gogreen-176 -->
