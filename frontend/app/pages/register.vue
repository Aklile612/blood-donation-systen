<template>
  <div class="auth-page flex min-h-screen flex-col bg-background-dark font-display text-white">
    <header class="flex items-center justify-between px-6 py-6 md:px-10">
      <NuxtLink to="/" class="text-lg font-light uppercase tracking-[0.35em] text-white">
        Bloodlink<sup class="ml-0.5 text-[0.6em] tracking-normal text-white/60">&copy;</sup>
      </NuxtLink>
      <NuxtLink to="/login" class="text-sm font-light uppercase tracking-[0.2em] text-white/60 transition-colors hover:text-white">
        Sign in
      </NuxtLink>
    </header>

    <main class="flex flex-1 items-center justify-center px-6 py-10">
      <div class="w-full max-w-2xl">
        <div class="mb-10">
          <h1 class="text-5xl font-extralight uppercase tracking-tight text-white">Become a donor</h1>
          <p class="mt-4 text-sm font-light text-white/50">Create your account. An administrator reviews new donors before approval.</p>
        </div>

        <div v-if="error" class="mb-6 rounded-lg border border-red-500/30 bg-red-500/10 px-4 py-3 text-sm font-medium text-red-300">
          {{ error }}
        </div>
        <div v-if="success" class="mb-6 rounded-lg border border-emerald-500/30 bg-emerald-500/10 px-4 py-3 text-sm font-medium text-emerald-300">
          Registration successful. Redirecting…
        </div>

        <form class="space-y-6" @submit.prevent="handleRegister">
          <div class="grid grid-cols-1 gap-6 md:grid-cols-2">
            <div class="md:col-span-2">
              <label class="mb-2 block text-xs font-medium uppercase tracking-[0.15em] text-white/40">Full name</label>
              <input v-model="form.full_name" type="text" autocomplete="name" required placeholder="John Doe" aria-label="Full name" :class="fieldClass" />
            </div>

            <div>
              <label class="mb-2 block text-xs font-medium uppercase tracking-[0.15em] text-white/40">Email address</label>
              <input v-model="form.email" type="email" required placeholder="name@example.com" :class="fieldClass" />
            </div>

            <div>
              <label class="mb-2 block text-xs font-medium uppercase tracking-[0.15em] text-white/40">Phone number</label>
              <input v-model="form.phone_number" type="tel" required placeholder="+251…" :class="fieldClass" />
            </div>

            <div>
              <label class="mb-2 block text-xs font-medium uppercase tracking-[0.15em] text-white/40">Fayda ID</label>
              <input v-model="form.fayda_id" type="text" required placeholder="ID number" :class="fieldClass" />
            </div>

            <div>
              <label class="mb-2 block text-xs font-medium uppercase tracking-[0.15em] text-white/40">Blood type</label>
              <select v-model="form.blood_type" required :class="fieldClass">
                <option value="" class="bg-background-dark">Select type</option>
                <option v-for="bt in bloodTypes" :key="bt" :value="bt" class="bg-background-dark">{{ bt }}</option>
              </select>
            </div>

            <div class="md:col-span-2">
              <label class="mb-2 block text-xs font-medium uppercase tracking-[0.15em] text-white/40">Password</label>
              <div class="relative">
                <input
                  v-model="form.password"
                  :type="showPassword ? 'text' : 'password'"
                  required
                  minlength="6"
                  placeholder="Create a strong password"
                  :class="[fieldClass, 'pr-12']"
                />
                <button type="button" class="absolute right-3 top-1/2 -translate-y-1/2 text-white/40 transition-colors hover:text-primary" @click="showPassword = !showPassword">
                  <span class="material-symbols-outlined">{{ showPassword ? 'visibility_off' : 'visibility' }}</span>
                </button>
              </div>
              <div class="mt-3 flex gap-1.5">
                <div v-for="n in 4" :key="n" class="h-1 flex-1 rounded-full transition-colors" :class="passwordStrength >= n ? 'bg-primary' : 'bg-white/10'"></div>
              </div>
              <p class="mt-2 text-xs font-light text-white/40">Password strength: {{ strengthLabel }}</p>
            </div>

            <div>
              <label class="mb-2 block text-xs font-medium uppercase tracking-[0.15em] text-white/40">Date of birth</label>
              <input v-model="form.date_of_birth" type="date" required :class="fieldClass" />
            </div>

            <div>
              <label class="mb-2 block text-xs font-medium uppercase tracking-[0.15em] text-white/40">Last donation date <span class="normal-case tracking-normal text-white/25">(optional)</span></label>
              <input v-model="form.last_donation_date" type="date" :class="fieldClass" />
            </div>

            <div class="md:col-span-2">
              <label class="mb-2 block text-xs font-medium uppercase tracking-[0.15em] text-white/40">Residential address</label>
              <textarea v-model="form.address" rows="2" placeholder="Enter your full address" :class="[fieldClass, 'h-auto py-3']"></textarea>
            </div>
          </div>

          <button
            type="submit"
            :disabled="loading"
            class="flex h-14 w-full items-center justify-center rounded-xl bg-primary text-sm font-semibold uppercase tracking-[0.15em] text-white shadow-xl shadow-primary/30 transition hover:bg-primary/90 disabled:opacity-50"
          >
            <span v-if="loading" class="mr-2 inline-block h-5 w-5 animate-spin rounded-full border-2 border-white border-t-transparent"></span>
            {{ loading ? 'Registering' : 'Register as donor' }}
          </button>

          <p class="pt-2 text-center text-sm font-light text-white/50">
            Already have an account?
            <NuxtLink to="/login" class="text-primary transition-colors hover:text-white">Sign in</NuxtLink>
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

const { register: registerUser } = useAuth()

const fieldClass =
  'h-12 w-full rounded-lg border border-white/10 bg-white/[0.03] px-4 text-white outline-none transition placeholder:text-white/25 focus:border-primary focus:ring-2 focus:ring-primary/20'

const bloodTypes = ['A+', 'A-', 'B+', 'B-', 'O+', 'O-', 'AB+', 'AB-']

const form = reactive({
  full_name: '',
  email: '',
  password: '',
  phone_number: '',
  fayda_id: '',
  blood_type: '',
  date_of_birth: '',
  address: '',
  last_donation_date: '',
})

const showPassword = ref(false)
const loading = ref(false)
const error = ref('')
const success = ref(false)

const passwordStrength = computed(() => {
  let score = 0
  if (form.password.length >= 6) score++
  if (form.password.length >= 10) score++
  if (/[A-Z]/.test(form.password)) score++
  if (/[0-9!@#$%]/.test(form.password)) score++
  return score
})

const strengthLabel = computed(() => {
  const labels = ['Too short', 'Weak', 'Moderate', 'Strong', 'Very strong']
  return labels[passwordStrength.value]
})

const handleRegister = async () => {
  loading.value = true
  error.value = ''
  try {
    await registerUser({
      full_name: form.full_name,
      email: form.email,
      password: form.password,
      phone_number: form.phone_number,
      fayda_id: form.fayda_id,
      blood_type: form.blood_type,
      date_of_birth: form.date_of_birth,
      address: form.address || undefined,
      last_donation_date: form.last_donation_date || undefined,
    })
    success.value = true
    setTimeout(() => navigateTo('/donor'), 1000)
  } catch (e: any) {
    error.value = e?.data?.error || e?.message || 'Registration failed.'
  } finally {
    loading.value = false
  }
}
</script>
