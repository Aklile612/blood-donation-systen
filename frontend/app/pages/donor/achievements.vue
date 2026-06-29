<template>
  <div class="space-y-8">
    <section>
      <h1 class="text-3xl font-black text-slate-800 dark:text-slate-100 tracking-tight">Achievements</h1>
      <p class="text-slate-500 dark:text-slate-400 mt-1">Celebrate your milestones and earn badges for every donation.</p>
    </section>

    <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
      <div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm p-5 flex items-center gap-4">
        <div class="w-12 h-12 bg-yellow-100 dark:bg-yellow-900/20 text-yellow-600 rounded-full flex items-center justify-center">
          <span class="material-symbols-outlined fill-icon text-2xl">emoji_events</span>
        </div>
        <div>
          <p class="text-xs text-slate-500 font-semibold uppercase tracking-wider">Current Tier</p>
          <p class="text-xl font-black text-slate-800 dark:text-slate-100">{{ currentTier.name }}</p>
        </div>
      </div>
      <div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm p-5 flex items-center gap-4">
        <div class="w-12 h-12 bg-primary/10 text-primary rounded-full flex items-center justify-center">
          <span class="material-symbols-outlined fill-icon text-2xl">favorite</span>
        </div>
        <div>
          <p class="text-xs text-slate-500 font-semibold uppercase tracking-wider">Total Donations</p>
          <p class="text-xl font-black text-slate-800 dark:text-slate-100">{{ totalDonations }}</p>
        </div>
      </div>
      <div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm p-5 flex items-center gap-4">
        <div class="w-12 h-12 bg-green-100 dark:bg-green-900/20 text-green-600 rounded-full flex items-center justify-center">
          <span class="material-symbols-outlined fill-icon text-2xl">military_tech</span>
        </div>
        <div>
          <p class="text-xs text-slate-500 font-semibold uppercase tracking-wider">Badges Earned</p>
          <p class="text-xl font-black text-slate-800 dark:text-slate-100">{{ earnedBadges.length }} / {{ badges.length }}</p>
        </div>
      </div>
    </div>

    <section class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm p-6">
      <h3 class="font-bold text-slate-800 dark:text-slate-100 mb-2">Next Tier Progress</h3>
      <p class="text-sm text-slate-500 mb-4">
        {{ donationsToNext > 0 ? `${donationsToNext} more donation${donationsToNext > 1 ? 's' : ''} to reach ${nextTier.name}` : 'You have reached the highest tier!' }}
      </p>
      <div class="w-full bg-slate-100 dark:bg-slate-800 rounded-full h-4 overflow-hidden">
        <div
          class="h-full rounded-full transition-all duration-500"
          :class="currentTier.color"
          :style="{ width: `${tierProgress}%` }"
        ></div>
      </div>
      <div class="flex justify-between mt-2">
        <span v-for="tier in tiers" :key="tier.name" class="text-[10px] font-bold text-slate-400 uppercase tracking-wider">
          {{ tier.name }} ({{ tier.min }})
        </span>
      </div>
    </section>

    <section>
      <h3 class="text-lg font-bold text-slate-800 dark:text-slate-100 mb-4">Badge Gallery</h3>
      <div class="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-4">
        <div
          v-for="badge in badges"
          :key="badge.id"
          class="relative rounded-xl border p-6 flex flex-col items-center text-center transition-all"
          :class="isBadgeEarned(badge) ? 'bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-800 shadow-sm' : 'bg-slate-50 dark:bg-slate-900/50 border-slate-200/50 dark:border-slate-800/50 opacity-50'"
        >
          <div
            v-if="isBadgeEarned(badge)"
            class="absolute -top-2 -right-2 w-6 h-6 bg-green-500 text-white rounded-full flex items-center justify-center"
          >
            <span class="material-symbols-outlined text-sm">check</span>
          </div>
          <div
            class="w-16 h-16 rounded-full flex items-center justify-center mb-3"
            :class="isBadgeEarned(badge) ? badge.bgColor : 'bg-slate-200 dark:bg-slate-700'"
          >
            <span
              class="material-symbols-outlined text-3xl"
              :class="isBadgeEarned(badge) ? badge.iconColor : 'text-slate-400'"
            >
              {{ badge.icon }}
            </span>
          </div>
          <h5 class="font-bold text-sm text-slate-800 dark:text-slate-100">{{ badge.name }}</h5>
          <p class="text-[11px] text-slate-500 mt-1">{{ badge.description }}</p>
          <span
            class="mt-2 text-[10px] font-bold uppercase tracking-wider px-2 py-0.5 rounded-full"
            :class="isBadgeEarned(badge) ? 'bg-green-100 text-green-700 dark:bg-green-900/30 dark:text-green-400' : 'bg-slate-200 text-slate-500 dark:bg-slate-700 dark:text-slate-400'"
          >
            {{ isBadgeEarned(badge) ? 'Earned' : `${badge.requirement} donations` }}
          </span>
        </div>
      </div>
    </section>

    <section class="bg-gradient-to-br from-primary to-red-700 rounded-xl p-8 text-white flex items-center gap-6">
      <div class="w-16 h-16 bg-white/20 rounded-xl flex items-center justify-center shrink-0">
        <span class="material-symbols-outlined text-4xl">share</span>
      </div>
      <div class="flex-1">
        <h4 class="text-xl font-bold">Share Your Impact</h4>
        <p class="text-white/80 text-sm mt-1">Let others know about your contributions and inspire them to donate!</p>
      </div>
      <button class="bg-white text-primary font-bold px-6 py-2.5 rounded-lg text-sm hover:bg-slate-100 transition-colors shrink-0">
        Share Now
      </button>
    </section>
  </div>
</template>

<script setup lang="ts">
definePageMeta({ layout: 'donor', middleware: 'auth' })

const { user } = useAuth()
const { query } = useGraphql()

const totalDonations = ref(0)

const tiers = [
  { name: 'Bronze', min: 0, max: 5, color: 'bg-amber-600' },
  { name: 'Silver', min: 5, max: 15, color: 'bg-slate-400' },
  { name: 'Gold', min: 15, max: 30, color: 'bg-yellow-500' },
  { name: 'Platinum', min: 30, max: 50, color: 'bg-cyan-500' },
  { name: 'Diamond', min: 50, max: Infinity, color: 'bg-purple-500' },
]

const badges = [
  { id: 1, name: 'First Drop', description: 'Complete your first donation', icon: 'water_drop', bgColor: 'bg-blue-100 dark:bg-blue-900/20', iconColor: 'text-blue-600', requirement: 1 },
  { id: 2, name: 'Helping Hand', description: 'Donate 3 times', icon: 'waving_hand', bgColor: 'bg-green-100 dark:bg-green-900/20', iconColor: 'text-green-600', requirement: 3 },
  { id: 3, name: 'Lifesaver', description: 'Donate 5 times', icon: 'favorite', bgColor: 'bg-primary/10', iconColor: 'text-primary', requirement: 5 },
  { id: 4, name: 'Blood Hero', description: 'Donate 10 times', icon: 'shield', bgColor: 'bg-yellow-100 dark:bg-yellow-900/20', iconColor: 'text-yellow-600', requirement: 10 },
  { id: 5, name: 'Champion', description: 'Donate 15 times', icon: 'emoji_events', bgColor: 'bg-orange-100 dark:bg-orange-900/20', iconColor: 'text-orange-600', requirement: 15 },
  { id: 6, name: 'Guardian Angel', description: 'Donate 25 times', icon: 'volunteer_activism', bgColor: 'bg-purple-100 dark:bg-purple-900/20', iconColor: 'text-purple-600', requirement: 25 },
  { id: 7, name: 'Legend', description: 'Donate 40 times', icon: 'military_tech', bgColor: 'bg-cyan-100 dark:bg-cyan-900/20', iconColor: 'text-cyan-600', requirement: 40 },
  { id: 8, name: 'Immortal', description: 'Donate 50 times', icon: 'star', bgColor: 'bg-pink-100 dark:bg-pink-900/20', iconColor: 'text-pink-600', requirement: 50 },
]

const currentTier = computed(() => {
  for (let i = tiers.length - 1; i >= 0; i--) {
    if (totalDonations.value >= tiers[i]!.min) return tiers[i]!
  }
  return tiers[0]!
})

const nextTier = computed(() => {
  const idx = tiers.indexOf(currentTier.value)
  return idx < tiers.length - 1 ? tiers[idx + 1]! : tiers[tiers.length - 1]!
})

const donationsToNext = computed(() => {
  if (currentTier.value === tiers[tiers.length - 1]) return 0
  return nextTier.value!.min - totalDonations.value
})

const tierProgress = computed(() => {
  const maxTier = tiers[tiers.length - 1]!.min
  return Math.min(100, (totalDonations.value / maxTier) * 100)
})

const earnedBadges = computed(() => badges.filter(b => totalDonations.value >= b.requirement))

function isBadgeEarned(badge: any) {
  return totalDonations.value >= badge.requirement
}

onMounted(async () => {
  if (!user.value?.id) return
  try {
    const data = await query<any>(`
      query($userId: uuid!) {
        donations_aggregate(where: {donor: {user_id: {_eq: $userId}}, status: {_eq: "approved"}}) {
          aggregate { count }
        }
      }
    `, { userId: user.value.id })
    totalDonations.value = data.donations_aggregate?.aggregate?.count || 0
  } catch (e) {
    console.error('Achievements fetch error:', e)
  }
})
</script>
<!-- gogreen-120 -->
