<template>
  <div class="auth-page flex min-h-screen flex-col bg-background-dark font-display text-white">
    <header class="flex items-center justify-between px-6 py-6 md:px-10">
      <NuxtLink to="/" class="text-lg font-light uppercase tracking-[0.35em] text-white">
        Bloodlink<sup class="ml-0.5 text-[0.6em] tracking-normal text-white/60">&copy;</sup>
      </NuxtLink>
      <nav class="flex items-center gap-6 md:gap-8">
        <NuxtLink to="/" class="hidden text-sm font-light uppercase tracking-[0.2em] text-white/60 transition-colors hover:text-white sm:block">Home</NuxtLink>
        <NuxtLink to="/login" class="text-sm font-light uppercase tracking-[0.2em] text-white/60 transition-colors hover:text-white">Donor login</NuxtLink>
      </nav>
    </header>

    <main class="flex flex-1 items-center justify-center px-6 py-10">
      <div class="w-full max-w-md">
        <div class="mb-10">
          <h1 class="text-5xl font-extralight uppercase tracking-tight text-white">Staff access</h1>
          <p class="mt-4 text-sm font-light text-white/50">Sign in to the blood bank, hospital, or admin dashboard.</p>
        </div>

        <div v-if="error" class="mb-6 rounded-lg border border-red-500/30 bg-red-500/10 px-4 py-3 text-sm font-medium text-red-300">
          {{ error }}
        </div>

        <form class="space-y-6" @submit.prevent="handleLogin">
          <div>
            <label class="mb-2 block text-xs font-medium uppercase tracking-[0.15em] text-white/40">Email address</label>
            <input
              v-model="form.email"
              type="email"
              required
              autocomplete="email"
              placeholder="staff@bloodbank.org"
              class="h-12 w-full rounded-lg border border-white/10 bg-white/[0.03] px-4 text-white outline-none transition placeholder:text-white/25 focus:border-primary focus:ring-2 focus:ring-primary/20"
            />
          </div>

          <div>
            <label class="mb-2 block text-xs font-medium uppercase tracking-[0.15em] text-white/40">Password</label>
            <div class="relative">
              <input
                v-model="form.password"
                :type="showPassword ? 'text' : 'password'"
                autocomplete="current-password"
                required
                placeholder="Enter your password"
                class="h-12 w-full rounded-lg border border-white/10 bg-white/[0.03] pl-4 pr-12 text-white outline-none transition placeholder:text-white/25 focus:border-primary focus:ring-2 focus:ring-primary/20"
              />
              <button type="button" class="absolute right-3 top-1/2 -translate-y-1/2 text-white/40 transition-colors hover:text-primary" @click="showPassword = !showPassword">
                <span class="material-symbols-outlined">{{ showPassword ? 'visibility_off' : 'visibility' }}</span>
              </button>
            </div>
          </div>

          <div class="flex items-center justify-between">
            <label class="flex cursor-pointer items-center gap-2 text-sm font-light text-white/50">
              <input type="checkbox" class="h-4 w-4 rounded border-white/20 bg-white/[0.03] text-primary focus:ring-primary/30" />
              Keep me signed in
            </label>
            <a class="cursor-pointer text-sm font-light text-primary transition-colors hover:text-white">Forgot password?</a>
          </div>

          <button
            type="submit"
            :disabled="loading"
            class="flex h-14 w-full items-center justify-center rounded-xl bg-primary text-sm font-semibold uppercase tracking-[0.15em] text-white shadow-xl shadow-primary/30 transition hover:bg-primary/90 disabled:opacity-50"
          >
            <span v-if="loading" class="mr-2 inline-block h-5 w-5 animate-spin rounded-full border-2 border-white border-t-transparent"></span>
            {{ loading ? 'Signing in' : 'Sign in' }}
          </button>

          <p class="flex items-center justify-center gap-2 pt-2 text-xs font-light text-white/35">
            <span class="material-symbols-outlined text-sm">lock</span>
            Encrypted session
          </p>
        </form>
      </div>
    </main>

    <footer class="border-t border-white/10 px-6 py-8 text-center md:px-10">
      <p class="text-xs font-light tracking-wide text-white/40">&copy; {{ new Date().getFullYear() }} BloodLink. All rights reserved.</p>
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
