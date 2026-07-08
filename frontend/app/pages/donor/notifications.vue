<template>
  <div class="space-y-8">
    <section class="flex items-center justify-between">
      <div>
        <h1 class="text-3xl font-black text-slate-800 dark:text-slate-100 tracking-tight">Notifications</h1>
        <p class="text-slate-500 dark:text-slate-400 mt-1">Stay updated on your donations, eligibility, and more.</p>
      </div>
      <div class="flex items-center gap-3">
        <span class="bg-primary/10 text-primary px-3 py-1 rounded-full text-xs font-bold">{{ unreadCount }} Unread</span>
        <button
          v-if="unreadCount > 0"
          class="text-xs font-bold text-primary hover:underline"
          @click="markAllRead"
        >
          Mark all as read
        </button>
      </div>
    </section>

    <div class="flex gap-2 flex-wrap">
      <button
        v-for="tab in tabs"
        :key="tab"
        class="px-4 py-2 text-sm font-bold rounded-full transition-colors"
        :class="activeTab === tab ? 'bg-primary text-white' : 'bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-400 border border-slate-200 dark:border-slate-800 hover:bg-slate-50'"
        @click="activeTab = tab"
      >
        {{ tab }}
        <span
          v-if="getTabCount(tab) > 0"
          class="ml-1 inline-flex items-center justify-center w-5 h-5 rounded-full text-[10px]"
          :class="activeTab === tab ? 'bg-white/20 text-white' : 'bg-slate-200 dark:bg-slate-700 text-slate-600 dark:text-slate-300'"
        >
          {{ getTabCount(tab) }}
        </span>
      </button>
    </div>

    <div class="space-y-3">
      <TransitionGroup name="list">
        <div
          v-for="notif in filteredNotifications"
          :key="notif.id"
          class="bg-white dark:bg-slate-900 rounded-xl border shadow-sm p-5 flex items-start gap-4 transition-all cursor-pointer hover:shadow-md"
          :class="notif.read_at ? 'border-slate-200 dark:border-slate-800' : 'border-primary/30 bg-primary/[0.02]'"
          @click="toggleRead(notif)"
        >
          <div
            class="w-10 h-10 rounded-full flex items-center justify-center shrink-0"
            :class="iconStyle(notif.type)"
          >
            <span class="material-symbols-outlined text-xl">{{ iconName(notif.type) }}</span>
          </div>
          <div class="flex-1 min-w-0">
            <div class="flex items-start justify-between gap-4">
              <div>
                <h4 class="font-bold text-slate-800 dark:text-slate-100 text-sm">{{ notif.type || 'Notification' }}</h4>
                <p class="text-slate-500 text-sm mt-1 leading-relaxed">{{ notif.content }}</p>
              </div>
              <div class="flex items-center gap-2 shrink-0">
                <span v-if="!notif.read_at" class="w-2.5 h-2.5 bg-primary rounded-full"></span>
                <span class="text-xs text-slate-400 whitespace-nowrap">{{ timeAgo(notif.sent_at) }}</span>
              </div>
            </div>
            <div class="mt-2 flex items-center gap-3">
              <span
                class="text-[10px] uppercase tracking-widest font-bold px-2 py-0.5 rounded"
                :class="typeTagStyle(notif.type)"
              >
                {{ notif.type }}
              </span>
            </div>
          </div>
        </div>
      </TransitionGroup>

      <div v-if="filteredNotifications.length === 0" class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 p-12 text-center">
        <span class="material-symbols-outlined text-5xl text-slate-300 dark:text-slate-600 mb-3 block">notifications_off</span>
        <p class="text-slate-500 font-semibold">No notifications in this category</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
definePageMeta({ layout: 'donor', middleware: 'auth' })

const { user } = useAuth()
const { query } = useGraphql()

const tabs = ['All', 'Urgent', 'Donations', 'Eligibility', 'System']
const activeTab = ref('All')
const notifications = ref<any[]>([])

const unreadCount = computed(() => notifications.value.filter(n => !n.read_at).length)

const filteredNotifications = computed(() => {
  if (activeTab.value === 'All') return notifications.value
  return notifications.value.filter(n => n.type?.toLowerCase() === activeTab.value.toLowerCase())
})

function getTabCount(tab: string) {
  if (tab === 'All') return notifications.value.length
  return notifications.value.filter(n => n.type?.toLowerCase() === tab.toLowerCase()).length
}

function iconName(type: string) {
  const map: Record<string, string> = {
    urgent: 'priority_high',
    donations: 'volunteer_activism',
    eligibility: 'event_available',
    system: 'settings',
  }
  return map[type?.toLowerCase()] || 'notifications'
}

function iconStyle(type: string) {
  const map: Record<string, string> = {
    urgent: 'bg-red-100 dark:bg-red-900/20 text-red-600',
    donations: 'bg-primary/10 text-primary',
    eligibility: 'bg-green-100 dark:bg-green-900/20 text-green-600',
    system: 'bg-blue-100 dark:bg-blue-900/20 text-blue-600',
  }
  return map[type?.toLowerCase()] || 'bg-slate-100 dark:bg-slate-800 text-slate-500'
}

function typeTagStyle(type: string) {
  const map: Record<string, string> = {
    urgent: 'bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-400',
    donations: 'bg-primary/10 text-primary',
    eligibility: 'bg-green-100 text-green-700 dark:bg-green-900/30 dark:text-green-400',
    system: 'bg-blue-100 text-blue-700 dark:bg-blue-900/30 dark:text-blue-400',
  }
  return map[type?.toLowerCase()] || 'bg-slate-100 text-slate-500'
}

function timeAgo(dateStr: string) {
  const seconds = Math.floor((Date.now() - new Date(dateStr).getTime()) / 1000)
  if (seconds < 60) return 'Just now'
  if (seconds < 3600) return `${Math.floor(seconds / 60)}m ago`
  if (seconds < 86400) return `${Math.floor(seconds / 3600)}h ago`
  if (seconds < 604800) return `${Math.floor(seconds / 86400)}d ago`
  return new Date(dateStr).toLocaleDateString('en-US', { month: 'short', day: 'numeric' })
}

async function markAllRead() {
  if (!user.value?.id) return
  try {
    const now = new Date().toISOString()
    await query<any>(`
      mutation($userId: uuid!, $readAt: timestamptz!) {
        update_notifications(
          where: {user_id: {_eq: $userId}, read_at: {_is_null: true}}
          _set: {read_at: $readAt}
        ) {
          affected_rows
        }
      }
    `, { userId: user.value.id, readAt: now })
    notifications.value = notifications.value.map(n => ({ ...n, read_at: now }))
  } catch (e) {
    console.error('Mark all read error:', e)
  }
}

async function toggleRead(notif: any) {
  if (notif.read_at) return
  try {
    const now = new Date().toISOString()
    await query<any>(`
      mutation($notifId: uuid!, $readAt: timestamptz!) {
        update_notifications_by_pk(pk_columns: {id: $notifId}, _set: {read_at: $readAt}) {
          id
        }
      }
    `, { notifId: notif.id, readAt: now })
    notif.read_at = now
  } catch (e) {
    console.error('Toggle read error:', e)
  }
}

onMounted(async () => {
  if (!user.value?.id) return
  try {
    const data = await query<any>(`
      query($userId: uuid!) {
        notifications(
          where: {user_id: {_eq: $userId}}
          order_by: {sent_at: desc}
        ) {
          id
          content
          type
          read_at
          sent_at
        }
      }
    `, { userId: user.value.id })
    notifications.value = data.notifications || []
  } catch (e) {
    console.error('Notifications fetch error:', e)
  }
})
</script>

<style scoped>
.list-enter-active,
.list-leave-active {
  transition: all 0.3s ease;
}
.list-enter-from,
.list-leave-to {
  opacity: 0;
  transform: translateY(-10px);
}
</style>
<!-- gogreen-160 -->
