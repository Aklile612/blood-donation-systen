<template>
  <div class="bg-background-light dark:bg-background-dark min-h-screen font-display text-slate-900 dark:text-slate-100 flex flex-col">
    
    <header class="w-full bg-white dark:bg-background-dark border-b border-slate-200 dark:border-slate-800 px-6 py-3 flex items-center justify-between sticky top-0 z-50">
      <div class="flex items-center gap-3">
        <div class="bg-primary p-1.5 rounded-lg text-white">
          <span class="material-symbols-outlined block text-2xl">bloodtype</span>
        </div>
        <h2 class="text-slate-900 dark:text-slate-100 text-lg font-bold leading-tight tracking-tight">Blood Bank System</h2>
      </div>
      
      <div class="flex items-center gap-4">
        <div class="text-right hidden sm:block">
          <p class="text-sm font-bold text-slate-900 dark:text-slate-100">{{ user?.full_name || 'Staff' }}</p>
          <p class="text-xs text-slate-500">Medical Staff</p>
        </div>
        <div class="rounded-full h-10 w-10 bg-primary/10 border-2 border-primary/20 flex items-center justify-center text-primary font-bold">
          {{ user?.full_name?.charAt(0)?.toUpperCase() || 'S' }}
        </div>
      </div>
    </header>

    <main class="flex-grow flex flex-col items-center justify-start py-12 px-4">
      
      <div v-if="success" class="w-full max-w-[450px] mb-6">
        <div class="flex items-center justify-between gap-4 rounded-xl border border-emerald-100 bg-emerald-50 dark:bg-emerald-900/20 dark:border-emerald-900/30 p-4 shadow-sm">
          <div class="flex items-center gap-3">
            <span class="material-symbols-outlined text-emerald-600 dark:text-emerald-400">check_circle</span>
            <div>
              <p class="text-emerald-900 dark:text-emerald-300 text-sm font-bold leading-tight">Password updated successfully</p>
            </div>
          </div>
          <button class="text-emerald-700 dark:text-emerald-400 hover:bg-emerald-100 dark:hover:bg-emerald-800/40 p-1 rounded-full transition-colors" @click="success = false">
            <span class="material-symbols-outlined text-lg">close</span>
          </button>
        </div>
      </div>

      
      <div class="w-full max-w-[450px] bg-white dark:bg-slate-900 rounded-xl shadow-xl border border-slate-200 dark:border-slate-800 overflow-hidden">
        <div class="p-8">
          <div class="mb-8">
            <h1 class="text-2xl font-bold text-slate-900 dark:text-slate-100 mb-2">Change Password</h1>
            <p class="text-slate-500 dark:text-slate-400 text-sm">
              {{ isFirstLogin ? 'Welcome! Please set a new password to secure your account.' : 'Set a strong password to secure your account.' }}
            </p>
          </div>

          <div v-if="error" class="mb-4 p-3 bg-red-50 border border-red-200 rounded-lg text-sm text-red-600 font-medium">
            {{ error }}
          </div>

          <form class="space-y-6" @submit.prevent="handleChangePassword">
            
            <div v-if="!isFirstLogin" class="flex flex-col gap-2">
              <label class="text-sm font-semibold text-slate-700 dark:text-slate-300">Current Password</label>
              <div class="relative group">
                <input
                  v-model="form.currentPassword"
                  :type="showCurrent ? 'text' : 'password'"
                  placeholder="Enter current password"
                  class="w-full bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-lg py-3 px-4 pr-12 focus:ring-2 focus:ring-primary/20 focus:border-primary outline-none transition-all text-slate-900 dark:text-slate-100"
                />
                <button type="button" class="absolute right-3 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-600 dark:hover:text-slate-200" @click="showCurrent = !showCurrent">
                  <span class="material-symbols-outlined">{{ showCurrent ? 'visibility_off' : 'visibility' }}</span>
                </button>
              </div>
            </div>

           
            <div class="flex flex-col gap-2">
              <label class="text-sm font-semibold text-slate-700 dark:text-slate-300">New Password</label>
              <div class="relative group">
                <input
                  v-model="form.newPassword"
                  :type="showNew ? 'text' : 'password'"
                  required
                  placeholder="Enter new password"
                  class="w-full bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-lg py-3 px-4 pr-12 focus:ring-2 focus:ring-primary/20 focus:border-primary outline-none transition-all text-slate-900 dark:text-slate-100"
                />
                <button type="button" class="absolute right-3 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-600 dark:hover:text-slate-200" @click="showNew = !showNew">
                  <span class="material-symbols-outlined">{{ showNew ? 'visibility_off' : 'visibility' }}</span>
                </button>
              </div>
              <!-- Password Strength Indicator -->
              <div v-if="form.newPassword" class="mt-2">
                <div class="flex justify-between items-center mb-1">
                  <span class="text-[10px] uppercase tracking-wider font-bold text-slate-400">Strength: {{ strengthLabel }}</span>
                  <span class="text-[10px] font-bold" :class="strengthColor">{{ strengthPercent }}%</span>
                </div>
                <div class="h-1.5 w-full bg-slate-100 dark:bg-slate-800 rounded-full overflow-hidden">
                  <div
                    class="h-full bg-gradient-to-r from-red-500 via-amber-500 to-emerald-500 rounded-full transition-all"
                    :style="{ width: `${strengthPercent}%` }"
                  ></div>
                </div>
              </div>
            </div>

            <!-- Confirm New Password -->
            <div class="flex flex-col gap-2">
              <label class="text-sm font-semibold text-slate-700 dark:text-slate-300">Confirm New Password</label>
              <div class="relative group">
                <input
                  v-model="form.confirmPassword"
                  :type="showConfirm ? 'text' : 'password'"
                  required
                  placeholder="Re-type new password"
                  class="w-full bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-lg py-3 px-4 pr-12 focus:ring-2 focus:ring-primary/20 focus:border-primary outline-none transition-all text-slate-900 dark:text-slate-100"
                />
                <button type="button" class="absolute right-3 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-600 dark:hover:text-slate-200" @click="showConfirm = !showConfirm">
                  <span class="material-symbols-outlined">{{ showConfirm ? 'visibility_off' : 'visibility' }}</span>
                </button>
              </div>
              <p v-if="form.confirmPassword && form.confirmPassword !== form.newPassword" class="text-xs text-red-500 mt-1">Passwords do not match</p>
            </div>

            <div class="pt-4 flex flex-col gap-3">
              <button
                type="submit"
                :disabled="loading || form.newPassword !== form.confirmPassword || !form.newPassword"
                class="w-full bg-primary hover:bg-primary/90 text-white font-bold py-3 px-6 rounded-lg shadow-md shadow-primary/20 transition-all flex items-center justify-center gap-2 disabled:opacity-50"
              >
                <span class="material-symbols-outlined text-lg">enhanced_encryption</span>
                {{ loading ? 'Updating...' : 'Update Password' }}
              </button>
              <button
                v-if="!isFirstLogin"
                type="button"
                class="w-full bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 text-slate-600 dark:text-slate-400 font-semibold py-3 px-6 rounded-lg transition-all"
                @click="navigateTo('/staff')"
              >
                Cancel
              </button>
            </div>
          </form>
        </div>

        <!-- Security Info Footer inside card -->
        <div class="bg-slate-50 dark:bg-slate-800/50 px-8 py-4 border-t border-slate-100 dark:border-slate-800">
          <div class="flex items-start gap-3">
            <span class="material-symbols-outlined text-slate-400 text-sm mt-0.5">info</span>
            <p class="text-[11px] text-slate-500 dark:text-slate-400 leading-relaxed">
              For better security, use at least 12 characters including numbers, symbols, and both upper and lowercase letters. Do not reuse old passwords.
            </p>
          </div>
        </div>
      </div>
    </main>

    <!-- Footer -->
    <footer class="w-full py-6 px-8 mt-auto border-t border-slate-200 dark:border-slate-800 text-center">
      <p class="text-sm text-slate-500 dark:text-slate-500">© 2026 Blood Bank System • Secure Staff Portal</p>
    </footer>
  </div>
</template>

<script setup lang="ts">
definePageMeta({ layout: false, middleware: 'staff-auth' })

const { user } = useAuth()
const { apiFetch } = useApi()

const isFirstLogin = computed(() => user.value?.first_login ?? false)

const form = reactive({ currentPassword: '', newPassword: '', confirmPassword: '' })
const showCurrent = ref(false)
const showNew = ref(false)
const showConfirm = ref(false)
const loading = ref(false)
const error = ref('')
const success = ref(false)

const strengthPercent = computed(() => {
  const p = form.newPassword
  if (!p) return 0
  let score = 0
  if (p.length >= 8) score += 25
  if (p.length >= 12) score += 15
  if (/[A-Z]/.test(p)) score += 15
  if (/[a-z]/.test(p)) score += 10
  if (/[0-9]/.test(p)) score += 15
  if (/[^A-Za-z0-9]/.test(p)) score += 20
  return Math.min(100, score)
})

const strengthLabel = computed(() => {
  if (strengthPercent.value >= 80) return 'Strong'
  if (strengthPercent.value >= 50) return 'Moderate'
  if (strengthPercent.value >= 25) return 'Weak'
  return 'Very Weak'
})

const strengthColor = computed(() => {
  if (strengthPercent.value >= 80) return 'text-emerald-500'
  if (strengthPercent.value >= 50) return 'text-amber-500'
  return 'text-red-500'
})

const handleChangePassword = async () => {
  if (form.newPassword !== form.confirmPassword) return
  loading.value = true
  error.value = ''
  success.value = false
  try {
    await apiFetch('/staff/change-password', {
      method: 'POST',
      body: { new_password: form.newPassword },
    })
    success.value = true
    form.currentPassword = ''
    form.newPassword = ''
    form.confirmPassword = ''
    if (isFirstLogin.value && user.value) {
      user.value.first_login = false
    }
    setTimeout(() => {
      navigateTo('/staff')
    }, 1500)
  } catch (e: any) {
    error.value = e?.data?.error || e?.message || 'Failed to update password.'
  } finally {
    loading.value = false
  }
}
</script>
