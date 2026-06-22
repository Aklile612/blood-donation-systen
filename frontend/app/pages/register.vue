<template>
  <div class="bg-background-light dark:bg-background-dark min-h-screen font-display text-slate-900 dark:text-slate-100 flex flex-col">
    <header class="flex items-center justify-between border-b border-primary/10 px-6 md:px-10 py-4 bg-white dark:bg-background-dark/50 backdrop-blur-md sticky top-0 z-50">
      <div class="flex items-center gap-4 text-primary">
        <div class="bg-primary rounded-lg p-1.5 text-white">
          <span class="material-symbols-outlined text-2xl">bloodtype</span>
        </div>
        <h2 class="text-lg font-bold tracking-tight">BloodLink</h2>
      </div>
      <NuxtLink to="/login" class="flex min-w-[84px] cursor-pointer items-center justify-center rounded-lg h-10 px-6 bg-primary text-white text-sm font-bold hover:bg-primary/90 transition-all">
        Login
      </NuxtLink>
    </header>

    <main class="flex-grow flex items-center justify-center p-6 md:p-12">
      <div class="w-full max-w-2xl bg-white dark:bg-slate-900 rounded-xl shadow-xl border border-primary/5 overflow-hidden">
        <div class="p-8 md:p-12">
          <div class="mb-10">
            <h1 class="text-3xl font-black text-slate-900 dark:text-slate-100 tracking-tight">Donor Registration</h1>
            <p class="mt-2 text-slate-500 dark:text-slate-400">Fill in your details to join. Your account will be approved by an administrator.</p>
          </div>

          <div v-if="error" class="mb-4 p-3 bg-red-50 border border-red-200 rounded-lg text-sm text-red-600 font-medium">
            {{ error }}
          </div>

          <div v-if="success" class="mb-4 p-3 bg-emerald-50 border border-emerald-200 rounded-lg text-sm text-emerald-600 font-medium">
            Registration successful! Redirecting...
          </div>

          <form class="space-y-6" @submit.prevent="handleRegister">
            <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
              <div class="col-span-full">
                <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-2">Full Name</label>
                <input
                  v-model="form.full_name"
                type="text"
                autocomplete="name"
                required
                placeholder="John Doe"
                aria-label="Full name"
                class="w-full h-12 px-4 rounded-lg border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-slate-100 focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all"
                />
              </div>

              <div>
                <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-2">Email Address</label>
                <input
                  v-model="form.email"
                  type="email"
                  required
                  placeholder="name@example.com"
                  class="w-full h-12 px-4 rounded-lg border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-slate-100 focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all"
                />
              </div>

              <div>
                <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-2">Phone Number</label>
                <input
                  v-model="form.phone_number"
                  type="tel"
                  required
                  placeholder="+251..."
                  class="w-full h-12 px-4 rounded-lg border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-slate-100 focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all"
                />
              </div>

              <div>
                <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-2">Fayda ID</label>
                <input
                  v-model="form.fayda_id"
                  type="text"
                  required
                  placeholder="ID Number"
                  class="w-full h-12 px-4 rounded-lg border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-slate-100 focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all"
                />
              </div>

              <div class="col-span-full">
                <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-2">Password</label>
                <div class="relative">
                  <input
                  v-model="form.password"
                  :type="showPassword ? 'text' : 'password'"
                  required
                  minlength="6"
                  placeholder="Create a strong password"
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
                <div class="mt-3 flex gap-1">
                  <div class="h-1.5 flex-1 rounded-full" :class="passwordStrength >= 1 ? 'bg-primary' : 'bg-slate-200 dark:bg-slate-700'"></div>
                  <div class="h-1.5 flex-1 rounded-full" :class="passwordStrength >= 2 ? 'bg-primary' : 'bg-slate-200 dark:bg-slate-700'"></div>
                  <div class="h-1.5 flex-1 rounded-full" :class="passwordStrength >= 3 ? 'bg-primary' : 'bg-slate-200 dark:bg-slate-700'"></div>
                  <div class="h-1.5 flex-1 rounded-full" :class="passwordStrength >= 4 ? 'bg-primary' : 'bg-slate-200 dark:bg-slate-700'"></div>
                </div>
                <p class="text-xs mt-1 text-slate-500 font-medium">Password strength: {{ strengthLabel }}</p>
              </div>

              <div>
                <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-2">Blood Type</label>
                <select
                  v-model="form.blood_type"
                  required
                  class="w-full h-12 px-4 rounded-lg border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-slate-100 focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all"
                >
                  <option value="">Select Type</option>
                  <option value="A+">A+</option>
                  <option value="A-">A-</option>
                  <option value="B+">B+</option>
                  <option value="B-">B-</option>
                  <option value="O+">O+</option>
                  <option value="O-">O-</option>
                  <option value="AB+">AB+</option>
                  <option value="AB-">AB-</option>
                </select>
              </div>

              <div>
                <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-2">Date of Birth</label>
                <input
                  v-model="form.date_of_birth"
                  type="date"
                  required
                  class="w-full h-12 px-4 rounded-lg border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-slate-100 focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all"
                />
              </div>

              <div class="col-span-full">
                <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-2">Residential Address</label>
                <textarea
                  v-model="form.address"
                  placeholder="Enter your full address"
                  rows="2"
                  class="w-full px-4 py-3 rounded-lg border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-slate-100 focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all"
                ></textarea>
              </div>

              <div class="col-span-full">
                <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-2">Last Donation Date (optional)</label>
                <input
                  v-model="form.last_donation_date"
                  type="date"
                  class="w-full h-12 px-4 rounded-lg border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-slate-100 focus:ring-2 focus:ring-primary/20 focus:border-primary transition-all"
                />
              </div>
            </div>

            <div class="pt-6 flex flex-col gap-4">
              <button
                type="submit"
                :disabled="loading"
                class="w-full h-14 bg-primary text-white font-bold rounded-lg hover:bg-primary/90 shadow-lg shadow-primary/20 transition-all text-lg disabled:opacity-50"
              >
                <span v-if="loading" class="inline-block w-5 h-5 border-2 border-white border-t-transparent rounded-full animate-spin mr-2"></span>
                {{ loading ? 'Registering...' : 'Register as Donor' }}
              </button>
               <p class="text-center text-sm text-slate-500">
              Already have an account?
              <NuxtLink to="/login" class="text-primary font-bold hover:underline">Login</NuxtLink>
            </p>
            </div>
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

const { register: registerUser } = useAuth()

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
  const labels = ['Too short', 'Weak', 'Moderate', 'Strong', 'Very Strong']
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
<!-- gogreen-9 -->
<!-- gogreen-100 -->
