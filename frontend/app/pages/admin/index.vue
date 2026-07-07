<template>
  <div class="space-y-8">
    <!-- Stats Grid -->
    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-6">
      <div v-for="stat in statsCards" :key="stat.label" class="bg-white dark:bg-slate-900 p-6 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm">
        <div class="flex items-center justify-between">
          <div>
            <p class="text-sm font-medium text-slate-500">{{ stat.label }}</p>
            <h3 class="text-3xl font-bold mt-1">{{ stat.value }}</h3>
            <p v-if="stat.sub" class="text-xs text-slate-400 mt-1">{{ stat.sub }}</p>
          </div>
          <div class="size-12 rounded-xl flex items-center justify-center" :class="stat.bgClass">
            <span class="material-symbols-outlined text-2xl" :class="stat.iconClass">{{ stat.icon }}</span>
          </div>
        </div>
      </div>
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
      <!-- Recent Users -->
      <div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm overflow-hidden">
        <div class="p-5 border-b border-slate-200 dark:border-slate-800 flex items-center justify-between">
          <h3 class="font-bold text-lg">Recent Users</h3>
          <NuxtLink to="/admin/users" class="text-sm text-primary font-medium hover:underline">View All →</NuxtLink>
        </div>
        <div class="divide-y divide-slate-100 dark:divide-slate-800">
          <div v-for="u in recentUsers" :key="u.id" class="p-4 flex items-center gap-3 hover:bg-slate-50 dark:hover:bg-slate-800/50 transition-colors">
            <div class="size-10 rounded-full flex items-center justify-center font-bold text-sm"
                 :class="roleColor(u.role)">
              {{ u.full_name?.charAt(0)?.toUpperCase() || '?' }}
            </div>
            <div class="flex-1 min-w-0">
              <p class="text-sm font-semibold truncate">{{ u.full_name }}</p>
              <p class="text-xs text-slate-400 truncate">{{ u.email }}</p>
            </div>
            <span class="px-2.5 py-0.5 rounded-full text-[11px] font-bold uppercase tracking-tight" :class="roleBadge(u.role)">
              {{ u.role.replace(/_/g, ' ') }}
            </span>
          </div>
          <div v-if="recentUsers.length === 0" class="p-8 text-center text-slate-400 text-sm">No users found.</div>
        </div>
      </div>

      <!-- Pending Approvals -->
      <div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm overflow-hidden">
        <div class="p-5 border-b border-slate-200 dark:border-slate-800 flex items-center justify-between">
          <h3 class="font-bold text-lg">Pending Approvals</h3>
          <NuxtLink to="/admin/approvals" class="text-sm text-primary font-medium hover:underline">View All →</NuxtLink>
        </div>
        <div class="divide-y divide-slate-100 dark:divide-slate-800">
          <div v-for="a in pendingApprovals" :key="a.id" class="p-4 flex items-center gap-3 hover:bg-slate-50 dark:hover:bg-slate-800/50 transition-colors">
            <div class="size-10 rounded-full bg-amber-100 dark:bg-amber-900/30 flex items-center justify-center">
              <span class="material-symbols-outlined text-amber-600">hourglass_top</span>
            </div>
            <div class="flex-1 min-w-0">
              <p class="text-sm font-semibold truncate">{{ a.user?.full_name || 'Unknown' }}</p>
              <p class="text-xs text-slate-400">{{ a.user?.email }}</p>
            </div>
            <span class="px-2.5 py-0.5 rounded-full text-[11px] font-bold uppercase bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-400">
              {{ a.role_requested?.replace(/_/g, ' ') || 'pending' }}
            </span>
          </div>
          <div v-if="pendingApprovals.length === 0" class="p-8 text-center text-slate-400 text-sm">No pending approvals.</div>
        </div>
      </div>
    </div>

    <!-- Inventory Overview -->
    <div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm overflow-hidden">
      <div class="p-5 border-b border-slate-200 dark:border-slate-800 flex items-center justify-between">
        <h3 class="font-bold text-lg">Blood Inventory Overview</h3>
        <NuxtLink to="/admin/inventory" class="text-sm text-primary font-medium hover:underline">Full Inventory →</NuxtLink>
      </div>
      <div class="p-6 grid grid-cols-2 sm:grid-cols-4 lg:grid-cols-8 gap-4">
        <div v-for="bt in bloodTypes" :key="bt" class="text-center p-4 rounded-xl border border-slate-200 dark:border-slate-800">
          <div class="size-12 mx-auto rounded-xl bg-primary/10 flex items-center justify-center mb-2">
            <span class="text-primary font-bold text-lg">{{ bt }}</span>
          </div>
          <p class="text-2xl font-bold">{{ inventoryMap[bt] || 0 }}</p>
          <p class="text-xs text-slate-400">units</p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
definePageMeta({ layout: 'admin', middleware: 'admin-auth' })

const { query } = useGraphql()

const bloodTypes = ['A+', 'A-', 'B+', 'B-', 'O+', 'O-', 'AB+', 'AB-']
const recentUsers = ref<any[]>([])
const pendingApprovals = ref<any[]>([])
const inventoryMap = ref<Record<string, number>>({})
const stats = ref({ users: 0, donors: 0, bloodBanks: 0, hospitals: 0 })

const statsCards = computed(() => [
  { label: 'Total Users', value: stats.value.users, icon: 'group', bgClass: 'bg-blue-100 dark:bg-blue-900/30', iconClass: 'text-blue-600', sub: 'All registered users' },
  { label: 'Active Donors', value: stats.value.donors, icon: 'volunteer_activism', bgClass: 'bg-primary/10', iconClass: 'text-primary', sub: 'Registered donors' },
  { label: 'Blood Banks', value: stats.value.bloodBanks, icon: 'local_hospital', bgClass: 'bg-emerald-100 dark:bg-emerald-900/30', iconClass: 'text-emerald-600', sub: 'Active centers' },
  { label: 'Hospitals', value: stats.value.hospitals, icon: 'apartment', bgClass: 'bg-purple-100 dark:bg-purple-900/30', iconClass: 'text-purple-600', sub: 'Registered hospitals' },
])

function roleColor(role: string) {
  const m: Record<string, string> = {
    admin: 'bg-purple-100 text-purple-600',
    donor: 'bg-blue-100 text-blue-600',
    blood_bank_staff: 'bg-emerald-100 text-emerald-600',
    hospital_staff: 'bg-amber-100 text-amber-600',
  }
  return m[role] || 'bg-slate-100 text-slate-600'
}

function roleBadge(role: string) {
  const m: Record<string, string> = {
    admin: 'bg-purple-100 text-purple-700 dark:bg-purple-900/30 dark:text-purple-400',
    donor: 'bg-blue-100 text-blue-700 dark:bg-blue-900/30 dark:text-blue-400',
    blood_bank_staff: 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-400',
    hospital_staff: 'bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-400',
  }
  return m[role] || 'bg-slate-100 text-slate-700'
}

onMounted(async () => {
  try {
    const data = await query<any>(`
      query {
        users(order_by: {created_at: desc}, limit: 5) {
          id full_name email role created_at
        }
        users_aggregate { aggregate { count } }
        donors_aggregate { aggregate { count } }
        blood_banks_aggregate { aggregate { count } }
        hospitals_aggregate { aggregate { count } }
        approval_requests(where: {status: {_eq: "pending"}}, limit: 5) {
          id role_requested status submitted_at
          user { full_name email }
        }
        blood_inventory {
          blood_type quantity
        }
      }
    `)
    recentUsers.value = data.users || []
    stats.value.users = data.users_aggregate?.aggregate?.count || 0
    stats.value.donors = data.donors_aggregate?.aggregate?.count || 0
    stats.value.bloodBanks = data.blood_banks_aggregate?.aggregate?.count || 0
    stats.value.hospitals = data.hospitals_aggregate?.aggregate?.count || 0
    pendingApprovals.value = data.approval_requests || []

    const inv: Record<string, number> = {}
    for (const r of (data.blood_inventory || [])) {
      inv[r.blood_type] = (inv[r.blood_type] || 0) + (r.quantity || 0)
    }
    inventoryMap.value = inv
  } catch (e) {
    console.error('Dashboard fetch error:', e)
  }
})
</script>
<!-- gogreen-153 -->
