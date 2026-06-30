<template>
  <div class="space-y-6">
    <!-- Profile Section -->
    <div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm overflow-hidden">
      <div class="p-5 border-b border-slate-200 dark:border-slate-800 flex items-center gap-3">
        <div class="size-10 rounded-lg bg-primary/10 flex items-center justify-center">
          <span class="material-symbols-outlined text-primary">person</span>
        </div>
        <div>
          <h3 class="font-bold text-lg">Admin Profile</h3>
          <p class="text-sm text-slate-500">Your account information</p>
        </div>
      </div>
      <div class="p-6">
        <div class="grid grid-cols-1 md:grid-cols-2 gap-6 max-w-2xl">
          <div class="space-y-1">
            <label class="text-xs font-semibold text-slate-400 uppercase tracking-wider">Full Name</label>
            <p class="text-sm font-medium">{{ user?.full_name || '—' }}</p>
          </div>
          <div class="space-y-1">
            <label class="text-xs font-semibold text-slate-400 uppercase tracking-wider">Email</label>
            <p class="text-sm font-medium">{{ user?.email || '—' }}</p>
          </div>
          <div class="space-y-1">
            <label class="text-xs font-semibold text-slate-400 uppercase tracking-wider">Role</label>
            <span class="px-2.5 py-0.5 rounded-full text-[11px] font-bold uppercase bg-purple-100 text-purple-700 dark:bg-purple-900/30 dark:text-purple-400">{{ user?.role }}</span>
          </div>
          <div class="space-y-1">
            <label class="text-xs font-semibold text-slate-400 uppercase tracking-wider">Account Status</label>
            <span class="px-2.5 py-0.5 rounded-full text-[11px] font-bold uppercase bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-400">Active</span>
          </div>
        </div>
      </div>
    </div>

    <!-- Change Password -->
    <div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm overflow-hidden">
      <div class="p-5 border-b border-slate-200 dark:border-slate-800 flex items-center gap-3">
        <div class="size-10 rounded-lg bg-amber-100 dark:bg-amber-900/30 flex items-center justify-center">
          <span class="material-symbols-outlined text-amber-600">lock</span>
        </div>
        <div>
          <h3 class="font-bold text-lg">Change Password</h3>
          <p class="text-sm text-slate-500">Update your admin password</p>
        </div>
      </div>
      <form class="p-6 space-y-4 max-w-md" @submit.prevent="changePassword">
        <div class="space-y-2">
          <label class="text-sm font-semibold text-slate-700 dark:text-slate-300">Current Password</label>
          <input v-model="pwForm.current_password" type="password" class="w-full h-10 rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 pl-3 text-sm focus:ring-primary focus:border-primary" required />
        </div>
        <div class="space-y-2">
          <label class="text-sm font-semibold text-slate-700 dark:text-slate-300">New Password</label>
          <input v-model="pwForm.new_password" type="password" class="w-full h-10 rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 pl-3 text-sm focus:ring-primary focus:border-primary" required />
        </div>
        <div class="space-y-2">
          <label class="text-sm font-semibold text-slate-700 dark:text-slate-300">Confirm New Password</label>
          <input v-model="pwForm.confirm_password" type="password" class="w-full h-10 rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 pl-3 text-sm focus:ring-primary focus:border-primary" required />
        </div>
        <p v-if="pwMsg" :class="pwError ? 'text-red-500' : 'text-emerald-600'" class="text-sm font-medium">{{ pwMsg }}</p>
        <button type="submit" :disabled="pwLoading" class="bg-primary hover:bg-primary/90 text-white py-2.5 px-6 rounded-lg font-semibold transition-all shadow-md shadow-primary/20 disabled:opacity-50">
          {{ pwLoading ? 'Updating...' : 'Update Password' }}
        </button>
      </form>
    </div>

    <!-- System Info -->
    <div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm overflow-hidden">
      <div class="p-5 border-b border-slate-200 dark:border-slate-800 flex items-center gap-3">
        <div class="size-10 rounded-lg bg-blue-100 dark:bg-blue-900/30 flex items-center justify-center">
          <span class="material-symbols-outlined text-blue-600">info</span>
        </div>
        <div>
          <h3 class="font-bold text-lg">System Information</h3>
          <p class="text-sm text-slate-500">Blood donation platform details</p>
        </div>
      </div>
      <div class="p-6 grid grid-cols-1 sm:grid-cols-3 gap-6">
        <div class="space-y-1">
          <label class="text-xs font-semibold text-slate-400 uppercase tracking-wider">Platform Version</label>
          <p class="text-sm font-medium">1.0.0</p>
        </div>
        <div class="space-y-1">
          <label class="text-xs font-semibold text-slate-400 uppercase tracking-wider">Backend</label>
          <p class="text-sm font-medium">Go (Gin) + Hasura</p>
        </div>
        <div class="space-y-1">
          <label class="text-xs font-semibold text-slate-400 uppercase tracking-wider">Frontend</label>
          <p class="text-sm font-medium">Nuxt 3 + TailwindCSS</p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
definePageMeta({ layout: 'admin', middleware: 'admin-auth' })

const { user } = useAuth()
const { apiFetch } = useApi()

const pwForm = ref({ current_password: '', new_password: '', confirm_password: '' })
const pwLoading = ref(false)
const pwMsg = ref('')
const pwError = ref(false)

function formatDate(d: string) {
  if (!d) return '—'
  return new Date(d).toLocaleDateString('en-US', { month: 'long', day: 'numeric', year: 'numeric' })
}

async function changePassword() {
  pwMsg.value = ''; pwError.value = false
  if (pwForm.value.new_password !== pwForm.value.confirm_password) {
    pwError.value = true; pwMsg.value = 'Passwords do not match'; return
  }
  if (pwForm.value.new_password.length < 6) {
    pwError.value = true; pwMsg.value = 'Password must be at least 6 characters'; return
  }
  pwLoading.value = true
  try {
    const res = await apiFetch<any>('/staff/change-password', {
      method: 'POST',
      body: {
        current_password: pwForm.value.current_password,
        new_password: pwForm.value.new_password,
      }
    })
    pwMsg.value = res.message || 'Password updated successfully'
    pwForm.value = { current_password: '', new_password: '', confirm_password: '' }
  } catch (e: any) {
    pwError.value = true
    pwMsg.value = e?.data?.error || e?.message || 'Failed to update password'
  } finally { pwLoading.value = false }
}
</script>
<!-- gogreen-122 -->
