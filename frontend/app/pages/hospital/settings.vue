<template>
  <div class="max-w-2xl space-y-8">
        <!-- Profile -->
        <div class="bg-white dark:bg-slate-800/50 rounded-xl border border-slate-200 dark:border-slate-700/50 overflow-hidden">
          <div class="p-6 border-b border-slate-200 dark:border-slate-700/50">
            <h2 class="text-lg font-bold flex items-center gap-2">
              <span class="material-symbols-outlined text-primary">person</span>
              Profile Information
            </h2>
          </div>
          <div class="p-6 space-y-6">
            <div class="flex items-center gap-6">
              <div class="size-20 rounded-full bg-primary/10 flex items-center justify-center">
                <span class="material-symbols-outlined text-primary text-4xl">person</span>
              </div>
              <div>
                <h3 class="text-xl font-bold">{{ user?.full_name || 'Staff' }}</h3>
                <p class="text-sm text-slate-500">{{ user?.email || '' }}</p>
                <span class="inline-flex items-center gap-1 mt-2 px-3 py-1 bg-primary/10 text-primary rounded-full text-xs font-bold uppercase">
                  <span class="material-symbols-outlined text-xs">badge</span>
                  Hospital Staff
                </span>
              </div>
            </div>

            <div class="grid grid-cols-1 md:grid-cols-2 gap-4 pt-4 border-t border-slate-100 dark:border-slate-700/50">
              <div>
                <p class="text-xs font-bold text-slate-400 uppercase tracking-wider mb-1">Full Name</p>
                <p class="font-medium">{{ user?.full_name || '—' }}</p>
              </div>
              <div>
                <p class="text-xs font-bold text-slate-400 uppercase tracking-wider mb-1">Email</p>
                <p class="font-medium">{{ user?.email || '—' }}</p>
              </div>
              <div>
                <p class="text-xs font-bold text-slate-400 uppercase tracking-wider mb-1">Role</p>
                <p class="font-medium capitalize">Hospital Staff</p>
              </div>
              <div>
                <p class="text-xs font-bold text-slate-400 uppercase tracking-wider mb-1">Hospital ID</p>
                <p class="font-mono text-sm text-slate-500">{{ user?.workplace_id || '—' }}</p>
              </div>
            </div>
          </div>
        </div>

        <!-- Security -->
        <div class="bg-white dark:bg-slate-800/50 rounded-xl border border-slate-200 dark:border-slate-700/50 overflow-hidden">
          <div class="p-6 border-b border-slate-200 dark:border-slate-700/50">
            <h2 class="text-lg font-bold flex items-center gap-2">
              <span class="material-symbols-outlined text-primary">lock</span>
              Security
            </h2>
          </div>
          <div class="p-6">
            <div class="flex items-center justify-between">
              <div>
                <h3 class="font-bold">Password</h3>
                <p class="text-sm text-slate-500">Change your account password</p>
              </div>
              <NuxtLink
                to="/hospital/change-password"
                class="bg-primary hover:bg-primary/90 text-white px-5 py-2 rounded-lg text-sm font-bold transition-all shadow-sm shadow-primary/20"
              >
                Change Password
              </NuxtLink>
            </div>
          </div>
        </div>

        <!-- Appearance -->
        <div class="bg-white dark:bg-slate-800/50 rounded-xl border border-slate-200 dark:border-slate-700/50 overflow-hidden">
          <div class="p-6 border-b border-slate-200 dark:border-slate-700/50">
            <h2 class="text-lg font-bold flex items-center gap-2">
              <span class="material-symbols-outlined text-primary">palette</span>
              Appearance
            </h2>
          </div>
          <div class="p-6">
            <div class="flex items-center justify-between">
              <div>
                <h3 class="font-bold">Theme</h3>
                <p class="text-sm text-slate-500">Switch between light and dark mode</p>
              </div>
              <button
                class="flex items-center gap-2 px-4 py-2 border border-slate-200 dark:border-slate-700 rounded-lg text-sm font-medium hover:bg-slate-50 dark:hover:bg-slate-800 transition-colors"
                @click="toggleTheme"
              >
                <span class="material-symbols-outlined text-sm">{{ isDark ? 'light_mode' : 'dark_mode' }}</span>
                {{ isDark ? 'Light Mode' : 'Dark Mode' }}
              </button>
            </div>
          </div>
        </div>
  </div>
</template>

<script setup lang="ts">
definePageMeta({ layout: 'hospital', middleware: ['hospital-auth'] })

const { user } = useAuth()
const colorMode = useColorMode()

const isDark = computed(() => colorMode.preference === 'dark')

function toggleTheme() {
  colorMode.preference = isDark.value ? 'light' : 'dark'
}
</script>
<!-- gogreen-181 -->
<!-- gogreen-187 -->
