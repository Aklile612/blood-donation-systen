<template>
  <div class="space-y-6">
   
    <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
      <div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 p-5 shadow-sm flex items-center gap-4">
        <div class="size-12 rounded-xl bg-red-100 dark:bg-red-900/30 flex items-center justify-center">
          <span class="material-symbols-outlined text-red-600 text-2xl">campaign</span>
        </div>
        <div>
          <p class="text-2xl font-extrabold">{{ sentNotifications.length }}</p>
          <p class="text-sm text-slate-500">Notifications Sent</p>
        </div>
      </div>
      <div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 p-5 shadow-sm flex items-center gap-4">
        <div class="size-12 rounded-xl bg-amber-100 dark:bg-amber-900/30 flex items-center justify-center">
          <span class="material-symbols-outlined text-amber-600 text-2xl">group</span>
        </div>
        <div>
          <p class="text-2xl font-extrabold">{{ totalDonors }}</p>
          <p class="text-sm text-slate-500">Total Donors</p>
        </div>
      </div>
      <div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 p-5 shadow-sm flex items-center gap-4">
        <div class="size-12 rounded-xl bg-primary/10 flex items-center justify-center">
          <span class="material-symbols-outlined text-primary text-2xl">water_drop</span>
        </div>
        <div>
          <p class="text-2xl font-extrabold">8</p>
          <p class="text-sm text-slate-500">Blood Types</p>
        </div>
      </div>
    </div>

    <!-- Send Emergency Notification -->
    <div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm overflow-hidden">
      <div class="p-5 border-b border-slate-200 dark:border-slate-800 flex items-center gap-3">
        <div class="size-10 rounded-lg bg-red-100 dark:bg-red-900/30 flex items-center justify-center">
          <span class="material-symbols-outlined text-red-600">notifications_active</span>
        </div>
        <div>
          <h3 class="font-bold text-lg">Send Emergency Notification</h3>
          <p class="text-sm text-slate-500">Notify all eligible donors of a specific blood type</p>
        </div>
      </div>
      <form class="p-6 space-y-5" @submit.prevent="sendNotification">
        <div class="grid grid-cols-1 md:grid-cols-2 gap-5">
          <div class="space-y-2">
            <label class="text-sm font-semibold text-slate-700 dark:text-slate-300">Blood Type</label>
            <select v-model="form.blood_type" class="w-full h-11 rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 pl-3 text-sm focus:ring-primary focus:border-primary" required>
              <option value="" disabled>Select blood type</option>
              <option v-for="bt in bloodTypes" :key="bt" :value="bt">{{ bt }}</option>
            </select>
          </div>
          <div class="space-y-2 flex items-end">
            <div v-if="form.blood_type" class="p-3 rounded-lg bg-primary/5 border border-primary/20 w-full">
              <p class="text-sm text-slate-600 dark:text-slate-300">
                This will notify <span class="font-bold text-primary">all donors</span> with blood type
                <span class="font-bold text-primary">{{ form.blood_type }}</span>
              </p>
            </div>
          </div>
        </div>
        <div class="space-y-2">
          <label class="text-sm font-semibold text-slate-700 dark:text-slate-300">Emergency Message</label>
          <textarea
            v-model="form.message"
            rows="4"
            class="w-full rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 p-3 text-sm focus:ring-primary focus:border-primary resize-none"
            placeholder="Describe the emergency and urgency of the blood request..."
            required
          ></textarea>
        </div>
        <div v-if="resultMsg" :class="resultError ? 'bg-red-50 border-red-200 text-red-700' : 'bg-emerald-50 border-emerald-200 text-emerald-700'" class="p-3 rounded-lg border text-sm font-medium flex items-center gap-2">
          <span class="material-symbols-outlined text-base">{{ resultError ? 'error' : 'check_circle' }}</span>
          {{ resultMsg }}
        </div>
        <button
          type="submit"
          :disabled="sending"
          class="bg-red-600 hover:bg-red-700 text-white py-2.5 px-6 rounded-lg font-semibold transition-all shadow-md shadow-red-600/20 disabled:opacity-50 flex items-center gap-2"
        >
          <span class="material-symbols-outlined text-lg">send</span>
          {{ sending ? 'Sending...' : 'Send Emergency Alert' }}
        </button>
      </form>
    </div>

    <!-- Recent Notifications -->
    <div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm overflow-hidden">
      <div class="p-5 border-b border-slate-200 dark:border-slate-800">
        <h3 class="font-bold text-lg">Recent Notifications</h3>
        <p class="text-sm text-slate-500 mt-0.5">Latest notifications sent to donors</p>
      </div>
      <div class="overflow-x-auto">
        <table class="w-full text-left border-collapse">
          <thead class="bg-slate-50 dark:bg-slate-800/50 text-slate-500 text-xs font-semibold uppercase tracking-wider">
            <tr>
              <th class="px-6 py-4">Message</th>
              <th class="px-4 py-4">Recipient</th>
              <th class="px-4 py-4">Status</th>
              <th class="px-4 py-4">Date</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100 dark:divide-slate-800 text-sm">
            <tr v-for="n in sentNotifications" :key="n.id" class="hover:bg-slate-50 dark:hover:bg-slate-800/50 transition-colors">
              <td class="px-6 py-4 max-w-xs truncate">{{ n.content }}</td>
              <td class="px-4 py-4 text-slate-500">{{ n.user?.full_name || n.user?.email || '—' }}</td>
              <td class="px-4 py-4">
                <span
                  class="px-2.5 py-0.5 rounded-full text-[11px] font-bold uppercase"
                  :class="n.read_at ? 'bg-slate-100 text-slate-500' : 'bg-blue-100 text-blue-700 dark:bg-blue-900/30 dark:text-blue-400'"
                >{{ n.read_at ? 'Read' : 'Unread' }}</span>
              </td>
              <td class="px-4 py-4 text-slate-400 text-xs">{{ formatDate(n.sent_at) }}</td>
            </tr>
            <tr v-if="sentNotifications.length === 0">
              <td colspan="4" class="px-6 py-8 text-center text-slate-400">No notifications sent yet.</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
definePageMeta({ layout: 'admin', middleware: 'admin-auth' })

const { query: gqlQuery } = useGraphql()
const { apiFetch } = useApi()

const bloodTypes = ['A+', 'A-', 'B+', 'B-', 'AB+', 'AB-', 'O+', 'O-']
const form = ref({ blood_type: '', message: '' })
const sending = ref(false)
const resultMsg = ref('')
const resultError = ref(false)
const sentNotifications = ref<any[]>([])
const totalDonors = ref(0)

function formatDate(d: string) {
  if (!d) return '—'
  return new Date(d).toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric', hour: '2-digit', minute: '2-digit' })
}

async function sendNotification() {
  sending.value = true; resultMsg.value = ''; resultError.value = false
  try {
    const res = await apiFetch<any>('/admin/emergency-notification', {
      method: 'POST',
      body: { blood_type: form.value.blood_type, message: form.value.message }
    })
    resultMsg.value = `${res.message}. Sent to ${res.sent_to || 0} donor(s).`
    form.value = { blood_type: '', message: '' }
    fetchNotifications()
  } catch (e: any) {
    resultError.value = true
    resultMsg.value = e?.data?.error || e?.message || 'Failed to send notification'
  } finally { sending.value = false }
}

async function fetchNotifications() {
  try {
    const data = await gqlQuery<any>(`
      query {
        notifications(order_by: {sent_at: desc}, limit: 50) {
          id content read_at sent_at
          user { full_name email }
        }
        donors_aggregate {
          aggregate { count }
        }
      }
    `)
    sentNotifications.value = data.notifications || []
    totalDonors.value = data.donors_aggregate?.aggregate?.count || 0
  } catch (e) {
    console.error('Failed to fetch notifications:', e)
  }
}

onMounted(fetchNotifications)
</script>
<!-- gogreen-166 -->
<!-- gogreen-175 -->
