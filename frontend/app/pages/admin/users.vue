<template>
  <div class="space-y-6">
    <!-- Filters -->
    <div class="flex flex-col sm:flex-row items-start sm:items-center gap-4">
      <div class="relative flex-1 max-w-md">
        <span class="material-symbols-outlined absolute left-3 top-1/2 -translate-y-1/2 text-slate-400 text-lg">search</span>
        <input v-model="search" type="text" placeholder="Search by name or email..." class="w-full h-10 pl-10 pr-4 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-sm focus:ring-primary focus:border-primary" />
      </div>
      <select v-model="roleFilter" class="h-10 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 pl-3 pr-8 text-sm focus:ring-primary focus:border-primary">
        <option value="">All Roles</option>
        <option value="donor">Donor</option>
        <option value="blood_bank_staff">Blood Bank Staff</option>
        <option value="hospital_staff">Hospital Staff</option>
        <option value="admin">Admin</option>
      </select>
    </div>

    <!-- Users Table -->
    <div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm overflow-hidden">
      <div class="p-5 border-b border-slate-200 dark:border-slate-800 flex items-center justify-between">
        <div>
          <h3 class="font-bold text-lg">All Users</h3>
          <p class="text-sm text-slate-500 mt-0.5">{{ filteredUsers.length }} users found</p>
        </div>
      </div>
      <div class="overflow-x-auto">
        <table class="w-full text-left border-collapse">
          <thead class="bg-slate-50 dark:bg-slate-800/50 text-slate-500 text-xs font-semibold uppercase tracking-wider">
            <tr>
              <th class="px-6 py-4">Name</th>
              <th class="px-4 py-4">Email</th>
              <th class="px-4 py-4">Role</th>
              <th class="px-4 py-4">Status</th>
              <th class="px-4 py-4">Joined</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100 dark:divide-slate-800 text-sm">
            <tr v-for="user in filteredUsers" :key="user.id" class="hover:bg-slate-50 dark:hover:bg-slate-800/50 transition-colors">
              <td class="px-6 py-4">
                <div class="flex items-center gap-3">
                  <div class="size-8 rounded-full bg-gradient-to-br from-primary to-red-400 flex items-center justify-center text-white font-bold text-xs">
                    {{ (user.full_name || 'U').charAt(0).toUpperCase() }}
                  </div>
                  <span class="font-medium">{{ user.full_name || '—' }}</span>
                </div>
              </td>
              <td class="px-4 py-4 text-slate-500">{{ user.email }}</td>
              <td class="px-4 py-4">
                <span
                  class="px-2.5 py-0.5 rounded-full text-[11px] font-bold uppercase"
                  :class="roleBadge(user.role)"
                >{{ user.role?.replace(/_/g, ' ') }}</span>
              </td>
              <td class="px-4 py-4">
                <span
                  class="px-2.5 py-0.5 rounded-full text-[11px] font-bold uppercase"
                  :class="user.is_approved !== false ? 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-400' : 'bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-400'"
                >{{ user.is_approved !== false ? 'Approved' : 'Pending' }}</span>
              </td>
              <td class="px-4 py-4 text-slate-400 text-xs">{{ formatDate(user.created_at) }}</td>
            </tr>
            <tr v-if="filteredUsers.length === 0">
              <td colspan="5" class="px-6 py-8 text-center text-slate-400">No users match the current filters.</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
definePageMeta({ layout: 'admin', middleware: 'admin-auth' })

const { query: gqlQuery } = useGraphql()

const users = ref<any[]>([])
const search = ref('')
const roleFilter = ref('')

const filteredUsers = computed(() => {
  return users.value.filter((u: any) => {
    const matchesSearch = !search.value || u.full_name?.toLowerCase().includes(search.value.toLowerCase()) || u.email?.toLowerCase().includes(search.value.toLowerCase())
    const matchesRole = !roleFilter.value || u.role === roleFilter.value
    return matchesSearch && matchesRole
  })
})

function roleBadge(role: string) {
  const map: Record<string, string> = {
    admin: 'bg-purple-100 text-purple-700 dark:bg-purple-900/30 dark:text-purple-400',
    donor: 'bg-primary/10 text-primary',
    blood_bank_staff: 'bg-blue-100 text-blue-700 dark:bg-blue-900/30 dark:text-blue-400',
    hospital_staff: 'bg-teal-100 text-teal-700 dark:bg-teal-900/30 dark:text-teal-400',
  }
  return map[role] || 'bg-slate-100 text-slate-500'
}

function formatDate(d: string) {
  if (!d) return '—'
  return new Date(d).toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' })
}

async function fetchUsers() {
  try {
    const data = await gqlQuery<any>(`
      query {
        users(order_by: {created_at: desc}) {
          id full_name email role is_approved created_at
        }
      }
    `)
    users.value = data.users || []
  } catch (e) {
    console.error('Failed to fetch users:', e)
  }
}

onMounted(fetchUsers)
</script>
<!-- gogreen-77 -->
<!-- gogreen-95 -->
