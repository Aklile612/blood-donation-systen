<template>
  <aside
    class="w-72 bg-white dark:bg-background-dark border-r border-slate-200 dark:border-slate-800 flex flex-col fixed h-full z-50 transition-transform duration-300"
    :class="mobileOpen ? 'translate-x-0' : '-translate-x-full lg:translate-x-0'"
  >
    <div class="p-6 flex items-center gap-3">
      <div class="bg-primary text-white p-2 rounded-lg">
        <span class="material-symbols-outlined block">water_drop</span>
      </div>
      <h2 class="text-xl font-bold tracking-tight text-primary">BloodLink</h2>
      <button class="ml-auto lg:hidden text-slate-400 hover:text-primary" @click="mobileOpen = false">
        <span class="material-symbols-outlined">close</span>
      </button>
    </div>

    <nav class="flex-1 px-4 space-y-2 mt-4 overflow-y-auto">
      <NuxtLink
        v-for="item in navItems"
        :key="item.path"
        :to="item.path"
        class="flex items-center gap-3 px-4 py-3 rounded-lg transition-colors"
        :class="isActive(item.path)
          ? 'active-nav'
          : 'text-slate-600 dark:text-slate-400 hover:bg-slate-50 dark:hover:bg-white/5'"
        @click="mobileOpen = false"
      >
        <span class="material-symbols-outlined" :class="isActive(item.path) ? 'text-primary' : ''">{{ item.icon }}</span>
        <span class="font-medium text-sm">{{ item.label }}</span>
      </NuxtLink>

      <div class="pt-4">
        <NuxtLink
          to="/donor/settings"
          class="flex items-center gap-3 px-4 py-3 rounded-lg transition-colors"
          :class="isActive('/donor/settings')
            ? 'active-nav'
            : 'text-slate-600 dark:text-slate-400 hover:bg-slate-50 dark:hover:bg-white/5'"
          @click="mobileOpen = false"
        >
          <span class="material-symbols-outlined" :class="isActive('/donor/settings') ? 'text-primary' : ''">person</span>
          <span class="font-medium text-sm">Settings / Profile</span>
        </NuxtLink>
      </div>
    </nav>

    <div class="p-4 mt-auto border-t border-slate-100 dark:border-slate-800">
      <div class="flex items-center gap-3 p-2">
        <div class="size-10 rounded-full bg-primary/10 flex items-center justify-center overflow-hidden border border-primary/20 text-primary font-bold">
          {{ userInitial }}
        </div>
        <div class="flex flex-col flex-1 min-w-0">
          <span class="text-sm font-semibold truncate">{{ user?.full_name || 'Donor' }}</span>
          <span class="text-xs text-primary font-medium">Blood Donor ({{ donorBloodType || '—' }})</span>
        </div>
        <button class="text-slate-400 hover:text-primary shrink-0" @click="logout">
          <span class="material-symbols-outlined text-xl">logout</span>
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
