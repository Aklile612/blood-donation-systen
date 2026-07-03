<template>
  <header class="sticky top-0 z-30 bg-white/80 dark:bg-slate-900/80 backdrop-blur-md border-b border-slate-200 dark:border-slate-800 px-4 md:px-8 py-4 flex items-center justify-between">
    <div class="flex items-center gap-3">
      <button class="lg:hidden p-2 text-slate-500 hover:bg-slate-100 dark:hover:bg-white/5 rounded-lg" @click="mobileOpen = true">
        <span class="material-symbols-outlined">menu</span>
      </button>
      <h2 class="text-xl font-bold text-slate-800 dark:text-slate-100 hidden sm:block">{{ pageTitle }}</h2>
    </div>
    <div class="flex items-center gap-4">
      <div class="hidden md:flex items-center gap-2 bg-emerald-100 dark:bg-emerald-900/30 px-4 py-2 rounded-lg">
        <span class="material-symbols-outlined text-emerald-600 text-sm">shield</span>
        <span class="text-xs font-bold text-emerald-700 dark:text-emerald-400 uppercase tracking-wider">Admin</span>
      </div>
      <NuxtLink to="/admin/emergency" class="relative p-2 rounded-lg hover:bg-primary/5 text-slate-600 transition-colors">
        <span class="material-symbols-outlined">notifications</span>
      </NuxtLink>
      <div class="h-8 w-px bg-slate-200 dark:bg-slate-700"></div>
      <div class="flex items-center gap-3">
        <div class="text-right hidden sm:block">
          <p class="text-sm font-semibold">{{ user?.full_name || 'Admin' }}</p>
          <p class="text-xs text-slate-500">System Administrator</p>
        </div>
        <div class="w-10 h-10 rounded-full bg-primary/10 flex items-center justify-center text-primary font-bold text-sm">
          {{ userInitial }}
        </div>
      </div>
    </div>
  </header>
</template>

<script setup lang="ts">
const route = useRoute()
const { user } = useAuth()

const mobileOpen = useState<boolean>('admin_sidebar_open', () => false)

const userInitial = computed(() => user.value?.full_name?.charAt(0)?.toUpperCase() || 'A')

const pageTitles: Record<string, string> = {
  '/admin': 'Dashboard Overview',
  '/admin/approvals': 'Staff & Hospital Approvals',
  '/admin/users': 'User Management',
  '/admin/inventory': 'Blood Inventory Monitoring',
  '/admin/emergency': 'Emergency Notifications',
  '/admin/reports': 'Reports & Analytics',
  '/admin/settings': 'Settings',
}

const pageTitle = computed(() => pageTitles[route.path] || 'Admin Portal')
</script>
<!-- gogreen-136 -->
