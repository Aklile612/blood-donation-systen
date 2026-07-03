<template>
  <aside
    class="w-64 bg-white dark:bg-background-dark border-r border-primary/10 flex flex-col fixed h-full z-50 transition-transform duration-300"
    :class="mobileOpen ? 'translate-x-0' : '-translate-x-full lg:translate-x-0'"
  >
    <div class="p-6 flex items-center gap-3">
      <div class="bg-primary rounded-lg p-1.5 text-white">
        <span class="material-symbols-outlined text-2xl block">bloodtype</span>
      </div>
      <h2 class="text-xl font-bold tracking-tight text-primary">BloodLink</h2>
      <button class="ml-auto lg:hidden text-slate-400 hover:text-primary" @click="mobileOpen = false">
        <span class="material-symbols-outlined">close</span>
      </button>
    </div>

    <nav class="flex-1 px-4 space-y-1 mt-4 overflow-y-auto scrollbar-hide" style="-ms-overflow-style: none; scrollbar-width: none;">
      <NuxtLink
        v-for="item in navItems"
        :key="item.path"
        :to="item.path"
        class="flex items-center gap-3 px-4 py-3 rounded-lg transition-colors group"
        :class="isActive(item.path)
          ? 'bg-primary/10 text-primary border-r-[3px] border-primary'
          : 'text-slate-600 dark:text-slate-400 hover:bg-primary/5 hover:text-primary'"
        @click="mobileOpen = false"
      >
        <span class="material-symbols-outlined">{{ item.icon }}</span>
        <span class="font-medium">{{ item.label }}</span>
      </NuxtLink>

      <NuxtLink
        to="/donor/settings"
        class="flex items-center gap-3 px-4 py-3 rounded-lg transition-colors mt-8 group"
        :class="isActive('/donor/settings')
          ? 'bg-primary/10 text-primary border-r-[3px] border-primary'
          : 'text-slate-600 dark:text-slate-400 hover:bg-primary/5 hover:text-primary'"
        @click="mobileOpen = false"
      >
        <span class="material-symbols-outlined">settings</span>
        <span class="font-medium">Settings</span>
      </NuxtLink>
    </nav>

    <div class="p-4 mt-auto border-t border-primary/5">
      <div class="flex items-center gap-3 px-2 py-3">
        <div class="w-10 h-10 rounded-full bg-slate-200 dark:bg-slate-700 flex items-center justify-center overflow-hidden text-primary font-bold text-sm">
          {{ userInitial }}
        </div>
        <div class="flex flex-col flex-1 min-w-0">
          <span class="text-sm font-bold truncate">{{ user?.full_name || 'Donor' }}</span>
          <span class="text-xs text-slate-500">{{ donorBloodType || '—' }} Donor</span>
        </div>
        <button class="ml-auto text-slate-400 hover:text-primary shrink-0" @click="logout">
          <span class="material-symbols-outlined text-sm">logout</span>
        </button>
      </div>
    </div>
  </aside>

  <div
    v-if="mobileOpen"
    class="fixed inset-0 bg-black/40 z-40 lg:hidden"
    @click="mobileOpen = false"
  ></div>
</template>

<script setup lang="ts">
const route = useRoute()
const { user, logout } = useAuth()

const donorBloodType = useState<string>('donor_blood_type', () => '')
const mobileOpen = useState<boolean>('sidebar_open', () => false)

const userInitial = computed(() => {
  return user.value?.full_name?.charAt(0)?.toUpperCase() || 'D'
})

const navItems = [
  { path: '/donor', icon: 'dashboard', label: 'Dashboard' },
  { path: '/donor/history', icon: 'history', label: 'Donations' },
  { path: '/donor/eligibility', icon: 'verified_user', label: 'Eligibility' },
  { path: '/donor/test-results', icon: 'lab_panel', label: 'Test Results' },
  { path: '/donor/appointments', icon: 'calendar_today', label: 'Appointments' },
  { path: '/donor/notifications', icon: 'notifications', label: 'Notifications' },
  { path: '/donor/achievements', icon: 'emoji_events', label: 'Achievements' },
]

const isActive = (path: string) => {
  if (path === '/donor') return route.path === '/donor'
  return route.path.startsWith(path)
}
</script>
<!-- gogreen-140 -->
