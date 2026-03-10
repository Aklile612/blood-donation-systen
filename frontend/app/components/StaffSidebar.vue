<template>
  <aside
    class="w-64 bg-white dark:bg-slate-900 border-r border-primary/10 flex flex-col fixed h-full z-50 transition-transform duration-300"
    :class="mobileOpen ? 'translate-x-0' : '-translate-x-full lg:translate-x-0'"
  >
    <div class="p-6 flex items-center gap-3">
      <div class="size-10 bg-primary rounded-lg flex items-center justify-center text-white">
        <span class="material-symbols-outlined text-2xl">bloodtype</span>
      </div>
      <div>
        <h1 class="font-bold text-lg leading-tight">BloodBank</h1>
        <p class="text-xs text-primary font-medium uppercase tracking-wider">Staff Portal</p>
      </div>
      <button class="ml-auto lg:hidden text-slate-400 hover:text-primary" @click="mobileOpen = false">
        <span class="material-symbols-outlined">close</span>
      </button>
    </div>

    <nav class="flex-1 px-4 py-4 space-y-1 overflow-y-auto scrollbar-hide" style="-ms-overflow-style: none; scrollbar-width: none;">
      <NuxtLink
        v-for="item in navItems"
        :key="item.path"
        :to="item.path"
        class="flex items-center gap-3 px-3 py-2.5 rounded-lg transition-colors group"
        :class="isActive(item.path)
          ? 'bg-primary/10 text-primary border-r-[3px] border-primary'
          : 'text-slate-600 dark:text-slate-400 hover:bg-primary/5 hover:text-primary'"
        @click="mobileOpen = false"
      >
        <span class="material-symbols-outlined">{{ item.icon }}</span>
        <span class="font-medium text-sm">{{ item.label }}</span>
      </NuxtLink>
    </nav>

    <div class="p-4 border-t border-primary/5 space-y-1">
      <NuxtLink
        to="/staff/settings"
        class="flex items-center gap-3 px-3 py-2.5 rounded-lg transition-colors"
        :class="isActive('/staff/settings')
          ? 'bg-primary/10 text-primary border-r-[3px] border-primary'
          : 'text-slate-600 dark:text-slate-400 hover:bg-primary/5 hover:text-primary'"
        @click="mobileOpen = false"
      >
        <span class="material-symbols-outlined">settings</span>
        <span class="font-medium text-sm">Settings</span>
      </NuxtLink>
      <button
        class="flex items-center gap-3 px-3 py-2.5 rounded-lg text-slate-600 dark:text-slate-400 hover:bg-primary/5 hover:text-primary transition-colors w-full"
        @click="logout"
      >
        <span class="material-symbols-outlined">logout</span>
        <span class="font-medium text-sm">Logout</span>
      </button>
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

const mobileOpen = useState<boolean>('staff_sidebar_open', () => false)

const navItems = [
  { path: '/staff', icon: 'dashboard', label: 'Dashboard' },
  { path: '/staff/donors', icon: 'group', label: 'Donor Management' },
  { path: '/staff/inventory', icon: 'inventory_2', label: 'Blood Inventory' },
  { path: '/staff/appointments', icon: 'calendar_today', label: 'Appointments' },
  { path: '/staff/health-checks', icon: 'stethoscope', label: 'Health Checks' },
  { path: '/staff/flagged-units', icon: 'flag', label: 'Flagged Units' },
  { path: '/staff/notifications', icon: 'notifications', label: 'Notifications' },
]

const isActive = (path: string) => {
  if (path === '/staff') return route.path === '/staff'
  return route.path.startsWith(path)
}
</script>
