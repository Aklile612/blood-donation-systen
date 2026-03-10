<template>
  <div class="space-y-8">
    <!-- Header Cards -->
    <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
      <div class="bg-white dark:bg-slate-900 p-6 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm">
        <div class="flex justify-between items-start mb-2">
          <p class="text-sm font-medium text-slate-500 uppercase tracking-wider">Total Today</p>
          <span class="material-symbols-outlined text-slate-400">history</span>
        </div>
        <p class="text-4xl font-bold">{{ stats.total }}</p>
      </div>
      <div class="bg-white dark:bg-slate-900 p-6 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm border-l-4 border-l-primary">
        <div class="flex justify-between items-start mb-2">
          <p class="text-sm font-medium text-slate-500 uppercase tracking-wider">Unread</p>
          <span class="material-symbols-outlined text-primary">mark_email_unread</span>
        </div>
        <p class="text-4xl font-bold text-primary">{{ stats.unread }}</p>
      </div>
      <div class="bg-white dark:bg-slate-900 p-6 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm">
        <div class="flex justify-between items-start mb-2">
          <p class="text-sm font-medium text-slate-500 uppercase tracking-wider">Read</p>
          <span class="material-symbols-outlined text-slate-400">mark_email_read</span>
        </div>
        <p class="text-4xl font-bold">{{ stats.read }}</p>
      </div>
    </div>

    <!-- Actions -->
    <div class="flex items-center justify-between">
      <div class="flex gap-2">
        <button
          class="px-4 py-2 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-lg text-sm font-medium flex items-center gap-2 hover:bg-slate-50 transition-colors"
          :class="filter === '' ? 'ring-2 ring-primary text-primary' : ''"
          @click="filter = ''"
        >
          All Notifications
        </button>
        <button
          class="px-4 py-2 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-lg text-sm font-medium flex items-center gap-2 hover:bg-slate-50 transition-colors"
          :class="filter === 'unread' ? 'ring-2 ring-primary text-primary' : ''"
          @click="filter = 'unread'"
        >
          Unread
        </button>
      </div>
      <button
        v-if="stats.unread > 0"
        class="text-sm font-bold text-primary hover:underline"
        @click="markAllRead"
      >
        Mark All as Read
      </button>
    </div>

    <!-- Notification List -->
    <div class="space-y-4">
      <div
        v-for="n in filteredNotifications"
        :key="n.id"
        class="rounded-xl shadow-sm p-5 flex items-start gap-4 transition-all hover:shadow-md"
        :class="n.read_at
          ? 'bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 opacity-70'
          : 'bg-primary/5 dark:bg-primary/10 border border-primary/20'"
      >
        <div
          class="p-2 rounded-lg"
          :class="n.read_at ? 'bg-slate-100 dark:bg-slate-800 text-slate-600' : 'bg-primary text-white'"
        >
          <span class="material-symbols-outlined">{{ n.read_at ? 'notifications' : 'notifications_active' }}</span>
        </div>
        <div class="flex-1 space-y-1">
          <div class="flex justify-between items-start">
            <div>
              <h3 class="font-bold">{{ n.type || 'Notification' }}</h3>
              <p class="text-xs text-slate-500 font-medium uppercase tracking-wide">{{ formatDate(n.sent_at) }}</p>
            </div>
            <span
              v-if="!n.read_at"
              class="bg-primary/10 text-primary px-2.5 py-1 rounded text-[10px] font-bold uppercase"
            >
              New
            </span>
          </div>
          <p class="text-sm text-slate-700 dark:text-slate-300">{{ n.content }}</p>
          <div v-if="!n.read_at" class="flex items-center gap-3 pt-3">
            <button
              class="px-4 py-1.5 bg-white dark:bg-slate-800 border border-primary text-primary text-xs font-bold rounded-lg hover:bg-primary/5 transition-all"
              @click="markRead(n.id)"
            >
              Mark as Read
            </button>
          </div>
        </div>
      </div>
      <div v-if="filteredNotifications.length === 0" class="text-center py-12 text-slate-400">
        <span class="material-symbols-outlined text-5xl mb-4">notifications_off</span>
        <p class="font-medium">No notifications found.</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
definePageMeta({ layout: 'staff', middleware: 'staff-auth' })

const { user } = useAuth()
const { query } = useGraphql()

const filter = ref('')
const stats = ref({ total: 0, unread: 0, read: 0 })
const notifications = ref<any[]>([])

const filteredNotifications = computed(() => {
  if (filter.value === 'unread') return notifications.value.filter((n: any) => !n.read_at)
  return notifications.value
})

function formatDate(d: string) {
  if (!d) return ''
  return new Date(d).toLocaleString('en-US', { month: 'short', day: 'numeric', hour: 'numeric', minute: '2-digit' })
}

async function markRead(id: string) {
  try {
    const now = new Date().toISOString()
    await query(`
      mutation($id: uuid!, $readAt: timestamptz!) {
        update_notifications_by_pk(pk_columns: {id: $id}, _set: {read_at: $readAt}) { id }
      }
    `, { id, readAt: now })
    const n = notifications.value.find((n: any) => n.id === id)
    if (n) n.read_at = now
    stats.value.unread = Math.max(0, stats.value.unread - 1)
    stats.value.read += 1
  } catch (e) {
    console.error('Mark read error:', e)
  }
}

async function markAllRead() {
  try {
    const now = new Date().toISOString()
    await query(`
      mutation($userId: uuid!, $readAt: timestamptz!) {
        update_notifications(where: {user_id: {_eq: $userId}, read_at: {_is_null: true}}, _set: {read_at: $readAt}) {
          affected_rows
        }
      }
    `, { userId: user.value?.id, readAt: now })
    notifications.value.forEach((n: any) => { if (!n.read_at) n.read_at = now })
    stats.value.read += stats.value.unread
    stats.value.unread = 0
  } catch (e) {
    console.error('Mark all read error:', e)
  }
}

onMounted(async () => {
  if (!user.value?.id) return
  try {
    const data = await query<any>(`
      query($userId: uuid!) {
        notifications(where: {user_id: {_eq: $userId}}, order_by: {sent_at: desc}, limit: 50) {
          id
          type
          content
          read_at
          sent_at
        }
        total: notifications_aggregate(where: {user_id: {_eq: $userId}}) {
          aggregate { count }
        }
        unread: notifications_aggregate(where: {user_id: {_eq: $userId}, read_at: {_is_null: true}}) {
          aggregate { count }
        }
      }
    `, { userId: user.value.id })

    notifications.value = data.notifications || []
    const total = data.total?.aggregate?.count ?? 0
    const unread = data.unread?.aggregate?.count ?? 0
    stats.value = { total, unread, read: total - unread }
  } catch (e) {
    console.error('Notifications fetch error:', e)
  }
})
</script>
