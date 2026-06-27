<template>
  <aside
    class="w-72 bg-white dark:bg-slate-900 border-r border-slate-200 dark:border-slate-800 flex flex-col fixed h-full z-50 transition-transform duration-300"
    :class="mobileOpen ? 'translate-x-0' : '-translate-x-full lg:translate-x-0'"
  >
    <div class="p-6 flex items-center gap-3 border-b border-slate-100 dark:border-slate-800">
      <div class="bg-primary rounded-lg p-1.5 text-white">
        <span class="material-symbols-outlined text-2xl block">bloodtype</span>
      </div>
      <h2 class="text-xl font-bold tracking-tight text-primary">BloodLink</h2>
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
          ? 'bg-primary text-white shadow-lg shadow-primary/20'
          : 'text-slate-600 dark:text-slate-400 hover:bg-slate-50 dark:hover:bg-slate-800 hover:text-primary'"
        @click="mobileOpen = false"
      >
        <span class="material-symbols-outlined">{{ item.icon }}</span>
        <span class="font-medium text-sm">{{ item.label }}</span>
      </NuxtLink>
    </nav>

    <div class="p-4 border-t border-slate-100 dark:border-slate-800 space-y-1">
      <NuxtLink
        to="/admin/settings"
        class="flex items-center gap-3 px-3 py-2.5 rounded-lg transition-colors"
        :class="isActive('/admin/settings')
          ? 'bg-primary text-white shadow-lg shadow-primary/20'
          : 'text-slate-600 dark:text-slate-400 hover:bg-slate-50 dark:hover:bg-slate-800 hover:text-primary'"
        @click="mobileOpen = false"
      >
        <span class="material-symbols-outlined">settings</span>
        <span class="font-medium text-sm">Settings</span>
      </NuxtLink>
      <button
        class="flex items-center gap-3 px-3 py-2.5 rounded-lg text-slate-600 dark:text-slate-400 hover:bg-slate-50 dark:hover:bg-slate-800 hover:text-primary transition-colors w-full"
        @click="handleLogout"
      >
        <span class="material-symbols-outlined">logout</span>
        <span class="font-medium text-sm">Logout</span>
      </button>
    </div>

    <div class="px-6 py-4 border-t border-slate-100 dark:border-slate-800 mt-auto bg-slate-50/50 dark:bg-slate-800/50">
      <div class="flex items-center gap-3">
        <div class="size-10 rounded-full bg-primary/10 flex items-center justify-center text-primary font-bold text-sm">
          {{ userInitial }}
        </div>
        <div class="flex flex-col">
          <span class="text-sm font-semibold">{{ user?.full_name || 'Admin' }}</span>
          <span class="text-xs text-slate-500">System Administrator</span>
        </div>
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

const mobileOpen = useState<boolean>('admin_sidebar_open', () => false)

const userInitial = computed(() => user.value?.full_name?.charAt(0)?.toUpperCase() || 'A')

const navItems = [
  { path: '/admin', icon: 'dashboard', label: 'Dashboard' },
  { path: '/admin/approvals', icon: 'verified_user', label: 'Staff & Hospital Approvals' },
  { path: '/admin/users', icon: 'group', label: 'User Management' },
  { path: '/admin/inventory', icon: 'inventory_2', label: 'Blood Inventory' },
  { path: '/admin/emergency', icon: 'notification_important', label: 'Emergency Notifications' },
  { path: '/admin/reports', icon: 'bar_chart', label: 'Reports & Analytics' },
]

const isActive = (path: string) => {
  if (path === '/admin') return route.path === '/admin'
  return route.path.startsWith(path)
}

function handleLogout() {
  logout()
  navigateTo('/staff-login')
}
</script>
<!-- gogreen-35 -->
<!-- gogreen-112 -->
