<template>
  <div class="bg-background-light dark:bg-background-dark min-h-screen font-display text-slate-900 dark:text-slate-100 flex flex-col">
    <header class="flex items-center justify-between border-b border-primary/10 px-6 md:px-10 py-4 bg-white dark:bg-background-dark/50 backdrop-blur-md sticky top-0 z-50">
      <div class="flex items-center gap-4 text-primary">
        <div class="bg-primary rounded-lg p-1.5 text-white">
          <span class="material-symbols-outlined text-2xl">bloodtype</span>
        </div>
        <h2 class="text-lg font-bold tracking-tight">BloodLink</h2>
      </div>
      <NuxtLink to="/register" class="flex min-w-[84px] cursor-pointer items-center justify-center rounded-lg h-10 px-6 bg-primary text-white text-sm font-bold hover:bg-primary/90 transition-all">
        Register
      </NuxtLink>
    </header>

    <main class="flex-grow flex items-center justify-center p-6 md:p-12">
      <div class="w-full max-w-md bg-white dark:bg-slate-900 rounded-xl shadow-xl border border-primary/5 overflow-hidden">
        <div class="p-8 md:p-10">
          <div class="mb-8">
            <h1 class="text-3xl font-black text-slate-900 dark:text-slate-100 tracking-tight">Welcome Back</h1>
            <p class="mt-2 text-slate-500 dark:text-slate-400">Sign in to your donor account.</p>
          </div>

          <div v-if="error" class="mb-4 p-3 bg-red-50 border border-red-200 rounded-lg text-sm text-red-600 font-medium">
            {{ error }}
          </div>

          <form class="space-y-6" @submit.prevent="handleLogin">
            <div>
              <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-2">Email Address</label>
              <input
                v-model="form.email"
                type="email"
                autocomplete="email"
                required
                placeholder="name@example.com"
                aria-label="Email address"
                class="w-full h-12 px-4 rounded-lg border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-slate-100 focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all"
              />
            </div>

            <div>
              <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-2">Password</label>
              <div class="relative">
                <input
                  v-model="form.password"
                  :type="showPassword ? 'text' : 'password'"
                  autocomplete="current-password"
                  required
                  placeholder="Enter your password"
                  aria-label="Password"
                  class="w-full h-12 pl-4 pr-12 rounded-lg border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-slate-100 focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all"
                />
                <button
                  type="button"
                  class="absolute right-3 top-1/2 -translate-y-1/2 text-slate-400 hover:text-primary"
                  @click="showPassword = !showPassword"
                >
                  <span class="material-symbols-outlined">{{ showPassword ? 'visibility_off' : 'visibility' }}</span>
                </button>
              </div>
            </div>

            <div class="pt-2">
              <button
                type="submit"
                :disabled="loading"
                class="w-full h-14 bg-primary text-white font-bold rounded-lg hover:bg-primary/90 shadow-lg shadow-primary/20 transition-all text-lg disabled:opacity-50"
              >
                <span v-if="loading" class="inline-block w-5 h-5 border-2 border-white border-t-transparent rounded-full animate-spin mr-2"></span>
                {{ loading ? 'Signing in...' : 'Sign In' }}
              </button>
            </div>

            <p class="text-center text-sm text-slate-500">
              Don't have an account?
              <NuxtLink to="/register" class="text-primary font-bold hover:underline">Register here</NuxtLink>
            </p>
            <p class="text-center text-sm text-slate-500 mt-2">
              Staff?
              <NuxtLink to="/staff-login" class="text-primary font-bold hover:underline">Staff Login</NuxtLink>
            </p>
          </form>
        </div>
      </div>
    </main>

    <footer class="py-8 px-10 border-t border-primary/5 bg-white dark:bg-background-dark/50 text-center">
      <p class="text-slate-400 text-sm font-medium">&copy; {{ new Date().getFullYear() }} Blood Donation System. All rights reserved.</p>
    </footer>
  </div>
</template>

<script setup lang="ts">
definePageMeta({ layout: false })

const { login } = useAuth()

const form = reactive({ email: '', password: '' })
const showPassword = ref(false)
const loading = ref(false)
const error = ref('')

const handleLogin = async () => {
  loading.value = true
  error.value = ''
  try {
    const res = await login(form.email, form.password)
    if (res.user.role === 'donor') {
      navigateTo('/donor')
    } else if (res.user.role === 'blood_bank_staff') {
      navigateTo('/staff')
    } else if (res.user.role === 'hospital_staff') {
      navigateTo('/hospital')
    } else if (res.user.role === 'admin') {
      navigateTo('/admin')
    } else {
      navigateTo('/donor')
    }
  } catch (e: any) {
    error.value = e?.data?.error || e?.message || 'Login failed. Please check your credentials.'
  } finally {
    loading.value = false
  }
}
</script>
<!-- gogreen-162 -->
