<template>
  <div class="space-y-8">
    <section>
      <h1 class="text-3xl font-black text-slate-800 dark:text-slate-100 tracking-tight">Settings</h1>
      <p class="text-slate-500 dark:text-slate-400 mt-1">Manage your profile, preferences, and security settings.</p>
    </section>

    <div class="grid grid-cols-1 lg:grid-cols-3 gap-8">
      <div class="lg:col-span-2 space-y-8">
        <section class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm overflow-hidden">
          <div class="px-6 py-4 border-b border-slate-200 dark:border-slate-800">
            <h3 class="font-bold text-slate-800 dark:text-slate-100">Profile Information</h3>
          </div>
          <div class="p-6 space-y-5">
            <div class="flex items-center gap-5 mb-6">
              <div class="w-20 h-20 bg-primary/10 text-primary rounded-full flex items-center justify-center">
                <span class="material-symbols-outlined text-4xl">person</span>
              </div>
              <div>
                <h4 class="font-bold text-slate-800 dark:text-slate-100">{{ form.full_name }}</h4>
                <p class="text-sm text-slate-500">{{ form.email }}</p>
              </div>
            </div>

            <div class="grid grid-cols-1 md:grid-cols-2 gap-5">
              <div>
                <label class="block text-xs font-bold text-slate-600 dark:text-slate-400 uppercase tracking-wider mb-1.5">Full Name</label>
                <input
                  v-model="form.full_name"
                  type="text"
                  class="w-full px-4 py-2.5 rounded-lg border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-800 dark:text-slate-100 text-sm focus:ring-2 focus:ring-primary/30 focus:border-primary outline-none transition-all"
                />
              </div>
              <div>
                <label class="block text-xs font-bold text-slate-600 dark:text-slate-400 uppercase tracking-wider mb-1.5">Email</label>
                <input
                  v-model="form.email"
                  type="email"
                  class="w-full px-4 py-2.5 rounded-lg border border-slate-300 dark:border-slate-700 bg-slate-50 dark:bg-slate-800/50 text-slate-500 text-sm cursor-not-allowed"
                  disabled
                />
              </div>
              <div>
                <label class="block text-xs font-bold text-slate-600 dark:text-slate-400 uppercase tracking-wider mb-1.5">Fayda ID</label>
                <input
                  v-model="form.fayda_id"
                  type="text"
                  class="w-full px-4 py-2.5 rounded-lg border border-slate-300 dark:border-slate-700 bg-slate-50 dark:bg-slate-800/50 text-slate-500 text-sm cursor-not-allowed"
                  disabled
                />
              </div>
              <div>
                <label class="block text-xs font-bold text-slate-600 dark:text-slate-400 uppercase tracking-wider mb-1.5">Blood Type</label>
                <input
                  v-model="form.blood_type"
                  type="text"
                  class="w-full px-4 py-2.5 rounded-lg border border-slate-300 dark:border-slate-700 bg-slate-50 dark:bg-slate-800/50 text-slate-500 text-sm cursor-not-allowed"
                  disabled
                />
              </div>
              <div>
                <label class="block text-xs font-bold text-slate-600 dark:text-slate-400 uppercase tracking-wider mb-1.5">Date of Birth</label>
                <input
                  v-model="form.date_of_birth"
                  type="date"
                  class="w-full px-4 py-2.5 rounded-lg border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-800 dark:text-slate-100 text-sm focus:ring-2 focus:ring-primary/30 focus:border-primary outline-none transition-all"
                />
              </div>
              <div>
                <label class="block text-xs font-bold text-slate-600 dark:text-slate-400 uppercase tracking-wider mb-1.5">Address</label>
                <input
                  v-model="form.address"
                  type="text"
                  class="w-full px-4 py-2.5 rounded-lg border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-800 dark:text-slate-100 text-sm focus:ring-2 focus:ring-primary/30 focus:border-primary outline-none transition-all"
                />
              </div>
            </div>

            <div class="flex justify-end pt-2">
              <button
                class="bg-primary text-white font-bold px-6 py-2.5 rounded-lg text-sm hover:bg-primary/90 transition-colors flex items-center gap-2 disabled:opacity-50"
                :disabled="profileSaving"
                @click="saveProfile"
              >
                <span v-if="profileSaving" class="material-symbols-outlined animate-spin text-lg">progress_activity</span>
                <span v-else class="material-symbols-outlined text-lg">save</span>
                {{ profileSaving ? 'Saving...' : 'Save Changes' }}
              </button>
            </div>
            <p v-if="profileMsg" class="text-sm font-semibold" :class="profileMsgError ? 'text-red-500' : 'text-green-600'">{{ profileMsg }}</p>
          </div>
        </section>

        <section class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm overflow-hidden">
          <div class="px-6 py-4 border-b border-slate-200 dark:border-slate-800">
            <h3 class="font-bold text-slate-800 dark:text-slate-100">Change Password</h3>
          </div>
          <div class="p-6 space-y-5">
            <div>
              <label class="block text-xs font-bold text-slate-600 dark:text-slate-400 uppercase tracking-wider mb-1.5">Current Password</label>
              <input
                v-model="passwordForm.current"
                type="password"
                class="w-full px-4 py-2.5 rounded-lg border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-800 dark:text-slate-100 text-sm focus:ring-2 focus:ring-primary/30 focus:border-primary outline-none transition-all"
                placeholder="Enter current password"
              />
            </div>
            <div class="grid grid-cols-1 md:grid-cols-2 gap-5">
              <div>
                <label class="block text-xs font-bold text-slate-600 dark:text-slate-400 uppercase tracking-wider mb-1.5">New Password</label>
                <input
                  v-model="passwordForm.newPassword"
                  type="password"
                  class="w-full px-4 py-2.5 rounded-lg border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-800 dark:text-slate-100 text-sm focus:ring-2 focus:ring-primary/30 focus:border-primary outline-none transition-all"
                  placeholder="Enter new password"
                />
              </div>
              <div>
                <label class="block text-xs font-bold text-slate-600 dark:text-slate-400 uppercase tracking-wider mb-1.5">Confirm Password</label>
                <input
                  v-model="passwordForm.confirm"
                  type="password"
                  class="w-full px-4 py-2.5 rounded-lg border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-800 dark:text-slate-100 text-sm focus:ring-2 focus:ring-primary/30 focus:border-primary outline-none transition-all"
                  placeholder="Confirm new password"
                />
              </div>
            </div>
            <div class="flex justify-end pt-2">
              <button
                class="bg-slate-800 dark:bg-slate-700 text-white font-bold px-6 py-2.5 rounded-lg text-sm hover:bg-slate-700 dark:hover:bg-slate-600 transition-colors flex items-center gap-2 disabled:opacity-50"
                :disabled="passwordSaving"
                @click="changePassword"
              >
                <span class="material-symbols-outlined text-lg">lock</span>
                {{ passwordSaving ? 'Updating...' : 'Update Password' }}
              </button>
            </div>
            <p v-if="passwordMsg" class="text-sm font-semibold" :class="passwordMsgError ? 'text-red-500' : 'text-green-600'">{{ passwordMsg }}</p>
          </div>
        </section>
      </div>

      <div class="space-y-6">
        <section class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm overflow-hidden">
          <div class="px-6 py-4 border-b border-slate-200 dark:border-slate-800">
            <h3 class="font-bold text-slate-800 dark:text-slate-100">Notification Preferences</h3>
          </div>
          <div class="p-6 space-y-4">
            <div v-for="pref in notifPrefs" :key="pref.key" class="flex items-center justify-between">
              <div>
                <p class="text-sm font-semibold text-slate-700 dark:text-slate-300">{{ pref.label }}</p>
                <p class="text-xs text-slate-400">{{ pref.desc }}</p>
              </div>
              <button
                class="relative inline-flex h-6 w-11 items-center rounded-full transition-colors"
                :class="pref.enabled ? 'bg-primary' : 'bg-slate-300 dark:bg-slate-700'"
                @click="pref.enabled = !pref.enabled"
              >
                <span
                  class="inline-block h-4 w-4 transform rounded-full bg-white transition-transform"
                  :class="pref.enabled ? 'translate-x-6' : 'translate-x-1'"
                ></span>
              </button>
            </div>
          </div>
        </section>

        <section class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm overflow-hidden">
          <div class="px-6 py-4 border-b border-slate-200 dark:border-slate-800">
            <h3 class="font-bold text-slate-800 dark:text-slate-100">Appearance</h3>
          </div>
          <div class="p-6 space-y-4">
            <div class="flex items-center justify-between">
              <div>
                <p class="text-sm font-semibold text-slate-700 dark:text-slate-300">Dark Mode</p>
                <p class="text-xs text-slate-400">Switch between light and dark themes</p>
              </div>
              <button
                class="relative inline-flex h-6 w-11 items-center rounded-full transition-colors"
                :class="colorMode.preference === 'dark' ? 'bg-primary' : 'bg-slate-300 dark:bg-slate-700'"
                @click="colorMode.preference = colorMode.preference === 'dark' ? 'light' : 'dark'"
              >
                <span
                  class="inline-block h-4 w-4 transform rounded-full bg-white transition-transform"
                  :class="colorMode.preference === 'dark' ? 'translate-x-6' : 'translate-x-1'"
                ></span>
              </button>
            </div>
          </div>
        </section>

        <section class="bg-red-50 dark:bg-red-900/10 rounded-xl border border-red-200 dark:border-red-900/30 p-6">
          <h4 class="font-bold text-red-700 dark:text-red-400 text-sm">Danger Zone</h4>
          <p class="text-xs text-red-600/70 dark:text-red-400/70 mt-1">Once deleted, your account cannot be recovered.</p>
          <button class="mt-4 w-full bg-red-600 text-white font-bold py-2 rounded-lg text-sm hover:bg-red-700 transition-colors">
            Delete Account
          </button>
        </section>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
definePageMeta({ layout: 'donor', middleware: 'auth' })

const { user } = useAuth()
const { query } = useGraphql()
const { apiFetch } = useApi()
const colorMode = useColorMode()

const form = reactive({
  full_name: '',
  email: '',
  fayda_id: '',
  blood_type: '',
  date_of_birth: '',
  address: '',
})

const passwordForm = reactive({
  current: '',
  newPassword: '',
  confirm: '',
})

const profileSaving = ref(false)
const profileMsg = ref('')
const profileMsgError = ref(false)
const passwordSaving = ref(false)
const passwordMsg = ref('')
const passwordMsgError = ref(false)

const notifPrefs = reactive([
  { key: 'eligibility', label: 'Eligibility Reminders', desc: 'Get notified when you can donate again', enabled: true },
  { key: 'appointments', label: 'Appointment Alerts', desc: 'Reminders before scheduled donations', enabled: true },
  { key: 'results', label: 'Test Results', desc: 'Notifications when results are ready', enabled: true },
  { key: 'emergency', label: 'Emergency Requests', desc: 'Urgent blood need alerts', enabled: false },
  { key: 'newsletter', label: 'Newsletter', desc: 'Monthly updates and tips', enabled: false },
])

async function saveProfile() {
  if (!user.value?.id) return
  profileSaving.value = true
  profileMsg.value = ''
  try {
    await query<any>(`
      mutation($userId: uuid!, $fullName: String!, $dateOfBirth: date, $address: String) {
        update_users_by_pk(pk_columns: {id: $userId}, _set: {full_name: $fullName}) {
          id
        }
        update_donors(
          where: {user_id: {_eq: $userId}}
          _set: {date_of_birth: $dateOfBirth, address: $address}
        ) {
          affected_rows
        }
      }
    `, {
      userId: user.value.id,
      fullName: form.full_name,
      dateOfBirth: form.date_of_birth || null,
      address: form.address || null,
    })
    profileMsg.value = 'Profile updated successfully!'
    profileMsgError.value = false
  } catch (e: any) {
    profileMsg.value = e.message || 'Failed to update profile'
    profileMsgError.value = true
  } finally {
    profileSaving.value = false
  }
}

async function changePassword() {
  passwordMsg.value = ''
  if (passwordForm.newPassword !== passwordForm.confirm) {
    passwordMsg.value = 'Passwords do not match'
    passwordMsgError.value = true
    return
  }
  if (passwordForm.newPassword.length < 6) {
    passwordMsg.value = 'Password must be at least 6 characters'
    passwordMsgError.value = true
    return
  }
  passwordSaving.value = true
  try {
    await apiFetch('/donors/change-password', {
      method: 'POST',
      body: JSON.stringify({
        current_password: passwordForm.current,
        new_password: passwordForm.newPassword,
      }),
    })
    passwordMsg.value = 'Password updated successfully!'
    passwordMsgError.value = false
    passwordForm.current = ''
    passwordForm.newPassword = ''
    passwordForm.confirm = ''
  } catch (e: any) {
    passwordMsg.value = e.message || 'Failed to update password'
    passwordMsgError.value = true
  } finally {
    passwordSaving.value = false
  }
}

onMounted(async () => {
  if (!user.value?.id) return
  try {
    const data = await query<any>(`
      query($userId: uuid!) {
        users(where: {id: {_eq: $userId}}, limit: 1) {
          full_name
          email
        }
        donors(where: {user_id: {_eq: $userId}}, limit: 1) {
          fayda_id
          blood_type
          date_of_birth
          address
        }
      }
    `, { userId: user.value.id })
    const u = data.users?.[0]
    const d = data.donors?.[0]
    if (u) {
      form.full_name = u.full_name || ''
      form.email = u.email || ''
    }
    if (d) {
      form.fayda_id = d.fayda_id || ''
      form.blood_type = d.blood_type || ''
      form.date_of_birth = d.date_of_birth || ''
      form.address = d.address || ''
    }
  } catch (e) {
    console.error('Settings fetch error:', e)
  }
})
</script>
<!-- gogreen-163 -->
