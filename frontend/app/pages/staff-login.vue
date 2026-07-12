<template>
  <div class="bg-background-light dark:bg-background-dark min-h-screen font-display text-slate-900 dark:text-slate-100 flex flex-col">
    
    <header class="w-full border-b border-primary/10 bg-white/80 dark:bg-background-dark/80 backdrop-blur-md sticky top-0 z-50">
      <div class="max-w-7xl mx-auto px-6 h-16 flex items-center justify-between">
        <div class="flex items-center gap-4 text-primary">
        <div class="bg-primary rounded-lg p-1.5 text-white">
          <span class="material-symbols-outlined text-2xl">bloodtype</span>
        </div>
        <h2 class="text-lg font-bold tracking-tight">BloodLink</h2>
      </div>
        <nav class="hidden md:flex items-center gap-8">
          <NuxtLink to="/" class="text-sm font-medium hover:text-primary transition-colors">Home</NuxtLink>
          <NuxtLink to="/login" class="text-sm font-medium hover:text-primary transition-colors">Donor Login</NuxtLink>
          <NuxtLink to="/register" class="bg-primary text-white px-5 py-2 rounded-lg text-sm font-bold hover:bg-primary/90 transition-all shadow-sm shadow-primary/20">Register</NuxtLink>
        </nav>
      </div>
    </header>

    
    <main class="flex-grow flex items-center justify-center p-6 md:p-12 bg-slate-50 dark:bg-background-dark">
      <div class="w-full max-w-[480px] bg-white dark:bg-slate-900 rounded-xl shadow-xl border border-primary/5 overflow-hidden">
        <div class="p-8 md:p-10">
        
        <div class="text-center mb-8">
          <h2 class="text-3xl font-black text-slate-900 dark:text-white mb-2">Staff & Admin Login</h2>
          <p class="text-slate-500 dark:text-slate-400 text-sm leading-relaxed">
            Enter your email and password to access the platform dashboard.
          </p>
        </div>

        <div v-if="error" class="mb-4 p-3 bg-red-50 border border-red-200 rounded-lg text-sm text-red-600 font-medium">
          {{ error }}
        </div>

        
        <form class="space-y-6" @submit.prevent="handleLogin">
          
          <div class="space-y-2">
            <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300">Email Address</label>
            <div class="relative">
              <span class="material-symbols-outlined absolute left-4 top-1/2 -translate-y-1/2 text-slate-400">mail</span>
              <input
                v-model="form.email"
                type="email"
                required
                placeholder="staff@bloodbank.org"
                autocomplete="email"
                class="w-full pl-12 pr-4 h-12 rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-white focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all outline-none"
              />
            </div>
          </div>

          
          <div class="space-y-2">
            <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300">Password</label>
            <div class="relative">
              <span class="material-symbols-outlined absolute left-4 top-1/2 -translate-y-1/2 text-slate-400">lock</span>
              <input
                v-model="form.password"
                :type="showPassword ? 'text' : 'password'"
                autocomplete="current-password"
                required
                placeholder="••••••••"
                class="w-full pl-12 pr-12 h-12 rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-white focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all outline-none"
              />
              <button
                type="button"
                class="absolute right-4 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 transition-colors"
                @click="showPassword = !showPassword"
              >
                <span class="material-symbols-outlined">{{ showPassword ? 'visibility_off' : 'visibility' }}</span>
              </button>
            </div>
          </div>

          
          <div class="flex items-center justify-between">
            <label class="flex items-center gap-2 cursor-pointer group">
              <input type="checkbox" class="rounded border-slate-300 text-primary focus:ring-primary/20" />
              <span class="text-xs font-medium text-slate-500 group-hover:text-slate-700 dark:text-slate-400">Keep me logged in</span>
            </label>
            <a class="text-xs font-bold text-primary hover:underline cursor-pointer">Forgot Password?</a>
          </div>

          
          <button
            type="submit"
            :disabled="loading"
            class="w-full h-12 bg-primary text-white rounded-lg font-bold text-base hover:bg-primary/90 transition-all shadow-lg shadow-primary/25 active:scale-[0.98] disabled:opacity-50"
          >
            <span v-if="loading" class="inline-block w-5 h-5 border-2 border-white border-t-transparent rounded-full animate-spin mr-2"></span>
            {{ loading ? 'Signing in...' : 'Secure Login' }}
          </button>
        </form>

        
        <div class="mt-8 flex items-center justify-center gap-2 text-slate-400 dark:text-slate-500">
          <span class="material-symbols-outlined text-sm">verified_user</span>
          <span class="text-[10px] uppercase tracking-widest font-bold">End-to-End Encrypted Session</span>
        </div>
        </div>
      </div>
    </main>

    
    <footer class="w-full py-8 border-t border-slate-100 dark:border-slate-800 bg-white dark:bg-background-dark">
      <div class="max-w-7xl mx-auto px-6 flex flex-col md:flex-row items-center justify-between gap-4">
        <p class="text-sm text-slate-400">&copy; {{ new Date().getFullYear() }} Blood Bank System. All rights reserved.</p>
        <div class="flex items-center gap-6">
          <a class="text-xs text-slate-400 hover:text-primary transition-colors cursor-pointer">Privacy Policy</a>
          <a class="text-xs text-slate-400 hover:text-primary transition-colors cursor-pointer">Terms of Service</a>
          <a class="text-xs text-slate-400 hover:text-primary transition-colors cursor-pointer">Security Standards</a>
        </div>
      </div>
    </footer>
  </div>
</template>

<script setup lang="ts">
definePageMeta({ layout: false })

const { loginStaff } = useAuth()

const form = reactive({ email: '', password: '' })
const showPassword = ref(false)
const loading = ref(false)
const error = ref('')

const handleLogin = async () => {
  loading.value = true
  error.value = ''
  try {
    const res = await loginStaff(form.email, form.password)
    if (res.first_login) {
      navigateTo('/staff/change-password')
    } else if (res.role === 'admin') {
      navigateTo('/admin')
    } else if (res.role === 'blood_bank_staff') {
      navigateTo('/staff')
    } else if (res.role === 'hospital_staff') {
      navigateTo('/hospital')
    } else {
      navigateTo('/staff')
    }
  } catch (e: any) {
    error.value = e?.data?.error || e?.message || 'Login failed. Please check your credentials.'
  } finally {
    loading.value = false
  }
}
</script>
<!-- gogreen-177 -->
