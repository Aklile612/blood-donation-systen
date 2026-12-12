<template>
  <div class="landing relative min-h-screen bg-black font-display text-white antialiased">
    <!-- Hero 3D layers (fixed): a background field and the main cell -->
    <ClientOnly>
      <!-- background: small cells drifting behind the headline -->
      <div class="pointer-events-none fixed inset-0 z-0" aria-hidden="true">
        <BloodField3D />
      </div>
      <!-- foreground: the main cell, in front of the type -->
      <div class="pointer-events-none fixed inset-0 z-20" aria-hidden="true">
        <BloodCell3D />
      </div>
    </ClientOnly>

    <!-- Top bar -->
    <header class="fixed inset-x-0 top-0 z-40">
      <div class="flex items-center justify-between px-6 py-6 md:px-10">
        <NuxtLink to="/" class="select-none text-lg font-light uppercase tracking-[0.35em] text-white">
          Bloodlink<sup class="ml-0.5 text-[0.6em] tracking-normal text-white/60">&copy;</sup>
        </NuxtLink>
        <button
          type="button"
          aria-label="Open menu"
          class="flex h-10 w-10 flex-col items-center justify-center gap-[6px] text-white transition-opacity hover:opacity-70"
          @click="menuOpen = true"
        >
          <span class="h-px w-7 bg-white"></span>
          <span class="h-px w-7 bg-white"></span>
        </button>
      </div>
    </header>

    <!-- Menu overlay -->
    <Transition name="menu">
      <div v-if="menuOpen" class="fixed inset-0 z-50 flex flex-col bg-black">
        <div class="flex items-center justify-between px-6 py-6 md:px-10">
          <span class="text-lg font-light uppercase tracking-[0.35em]">Bloodlink<sup class="ml-0.5 text-[0.6em] tracking-normal text-white/60">&copy;</sup></span>
          <button type="button" aria-label="Close menu" class="flex h-10 w-10 items-center justify-center text-3xl font-thin leading-none text-white transition-opacity hover:opacity-70" @click="menuOpen = false">&times;</button>
        </div>
        <nav class="flex flex-1 flex-col justify-center gap-2 px-6 md:px-10">
          <a v-for="link in menuLinks" :key="link.href" :href="link.href" class="group flex items-baseline gap-4 py-2 text-5xl font-extralight uppercase tracking-tight text-white/80 transition-colors hover:text-white sm:text-6xl md:text-7xl" @click="menuOpen = false">
            <span class="text-sm font-light tracking-widest text-primary">{{ link.index }}</span>
            {{ link.label }}
          </a>
        </nav>
        <div class="flex flex-col gap-4 px-6 py-8 md:flex-row md:items-center md:justify-between md:px-10">
          <NuxtLink to="/login" class="text-sm font-light uppercase tracking-[0.25em] text-white/60 transition-colors hover:text-white" @click="menuOpen = false">Sign in</NuxtLink>
          <NuxtLink to="/register" class="text-sm font-light uppercase tracking-[0.25em] text-white/60 transition-colors hover:text-white" @click="menuOpen = false">Become a donor</NuxtLink>
        </div>
      </div>
    </Transition>

    <!-- Hero -->
    <section class="relative z-10 flex h-screen flex-col justify-center overflow-hidden px-6 md:px-10">
      <h1 class="select-none text-[clamp(3.5rem,14vw,13rem)] font-extralight uppercase leading-[0.82] tracking-tight text-white">
        <span class="block">Blood</span>
        <span class="block">Donation</span>
      </h1>

      <!-- bottom row -->
      <div class="pointer-events-none absolute inset-x-0 bottom-0 flex flex-col gap-8 px-6 pb-10 md:flex-row md:items-end md:justify-between md:px-10">
        <NuxtLink
          to="/register"
          class="group pointer-events-auto inline-flex w-fit items-center gap-3 rounded-full border border-white/25 bg-black/50 px-6 py-3.5 backdrop-blur-sm text-sm font-light uppercase tracking-[0.2em] text-white transition-colors hover:bg-white hover:text-black"
        >
          <span class="text-primary transition-transform duration-300 group-hover:translate-x-1 group-hover:text-black">&rarr;</span>
          Join the mission
        </NuxtLink>
        <p class="max-w-xs text-sm font-light leading-relaxed text-white/60 md:text-right">
          Making every donation count<br />toward a healthier future.
        </p>
      </div>
    </section>

    <!-- Statement + stats -->
    <section id="why" class="relative z-30 border-t border-white/10 bg-black px-6 py-24 md:px-10 md:py-32">
      <div class="mx-auto max-w-5xl">
        <p class="max-w-3xl text-3xl font-extralight leading-snug tracking-tight text-white sm:text-4xl md:text-5xl">
          Someone needs blood every two seconds. BloodLink connects donors, blood banks, and hospitals so the right unit reaches the right patient in time.
        </p>
        <div class="mt-16 grid grid-cols-2 gap-x-8 gap-y-12 md:grid-cols-4">
          <div v-for="s in stats" :key="s.label">
            <div class="text-4xl font-thin tracking-tight text-white md:text-5xl">{{ s.value }}</div>
            <div class="mt-2 text-xs font-light uppercase tracking-[0.2em] text-white/50">{{ s.label }}</div>
          </div>
        </div>
      </div>
    </section>

    <!-- Journey of a unit: pinned, scroll-driven flight through a vessel -->
    <section id="journey" ref="journeyEl" class="relative z-30 h-[420vh] border-t border-white/10 bg-black">
      <div class="sticky top-0 h-screen overflow-hidden">
        <div class="absolute inset-0" aria-hidden="true">
          <BloodJourney3D :progress="journeyProgress" />
        </div>
        <div class="pointer-events-none absolute inset-0 bg-[radial-gradient(ellipse_at_center,transparent_35%,rgba(0,0,0,0.8)_100%)]"></div>
        <div class="pointer-events-none absolute inset-x-0 top-0 h-48 bg-gradient-to-b from-black/80 to-transparent"></div>
        <div class="pointer-events-none absolute inset-x-0 bottom-0 h-2/3 bg-gradient-to-t from-black/90 via-black/45 to-transparent"></div>

        <div class="pointer-events-none absolute inset-x-0 top-0 px-6 pt-24 md:px-10">
          <h2 class="text-sm font-light uppercase tracking-[0.3em] text-white/60">The journey of a unit</h2>
          <p class="mt-3 max-w-xs text-sm font-light leading-relaxed text-white/40">Scroll to follow one donation from your arm to a patient's bedside.</p>
        </div>

        <div class="pointer-events-none absolute inset-x-0 bottom-0 px-6 pb-10 md:px-10 md:pb-14">
          <Transition name="stage" mode="out-in">
            <div :key="stage" class="max-w-xl">
              <div class="text-sm font-light tracking-[0.2em]" :style="{ color: journey[stage]!.color }">0{{ stage + 1 }} / 05</div>
              <h3 class="mt-3 text-6xl font-extralight uppercase leading-none tracking-tight text-white md:text-8xl">{{ journey[stage]!.title }}</h3>
              <p class="mt-4 max-w-md text-base font-light leading-relaxed text-white/60">{{ journey[stage]!.body }}</p>
            </div>
          </Transition>
          <ol class="mt-10 grid grid-cols-5 gap-3">
            <li v-for="(s, i) in journey" :key="s.title">
              <div class="h-px w-full bg-white/15">
                <div class="h-px" :style="{ width: segmentFill(i) + '%', background: s.color, boxShadow: `0 0 8px ${s.color}` }"></div>
              </div>
              <div class="mt-3 text-[10px] uppercase tracking-[0.2em] transition-colors duration-300 md:text-xs" :class="i === stage ? 'text-white' : 'text-white/35'">{{ s.title }}</div>
            </li>
          </ol>
        </div>
      </div>
    </section>

    <!-- How it works -->
    <section id="how" class="relative z-30 border-t border-white/10 bg-black px-6 py-24 md:px-10 md:py-32">
      <div class="mx-auto max-w-5xl">
        <h2 class="text-sm font-light uppercase tracking-[0.3em] text-white/50">How it works</h2>
        <div class="mt-12 divide-y divide-white/10 border-y border-white/10">
          <div v-for="(step, i) in steps" :key="step.title" class="grid grid-cols-1 gap-4 py-8 md:grid-cols-[6rem_1fr_2fr] md:items-baseline md:gap-8">
            <div class="text-2xl font-thin text-primary">0{{ i + 1 }}</div>
            <h3 class="text-2xl font-extralight tracking-tight text-white md:text-3xl">{{ step.title }}</h3>
            <p class="font-light leading-relaxed text-white/60">{{ step.body }}</p>
          </div>
        </div>
      </div>
    </section>

    <!-- For everyone -->
    <section id="roles" class="relative z-30 border-t border-white/10 bg-black px-6 py-24 md:px-10 md:py-32">
      <div class="mx-auto max-w-5xl">
        <h2 class="text-sm font-light uppercase tracking-[0.3em] text-white/50">Built for everyone in the chain</h2>
        <div class="mt-12 grid gap-px overflow-hidden rounded-sm bg-white/10 md:grid-cols-3">
          <div v-for="role in roles" :key="role.title" class="bg-black p-8">
            <span class="material-symbols-outlined text-3xl text-primary">{{ role.icon }}</span>
            <h3 class="mt-6 text-2xl font-extralight tracking-tight text-white">{{ role.title }}</h3>
            <ul class="mt-5 space-y-3">
              <li v-for="item in role.items" :key="item" class="flex items-start gap-3 text-sm font-light leading-relaxed text-white/60">
                <span class="mt-2 h-px w-4 flex-shrink-0 bg-primary"></span>
                <span>{{ item }}</span>
              </li>
            </ul>
          </div>
        </div>
      </div>
    </section>

    <!-- CTA with 3D drop -->
    <section class="relative z-30 border-t border-white/10 bg-black px-6 py-20 md:px-10 md:py-28">
      <div class="mx-auto grid max-w-5xl items-center gap-8 md:grid-cols-2 md:gap-12">
        <div class="relative h-[26rem] md:order-last md:h-[34rem]" aria-hidden="true">
          <BloodDrop3D />
        </div>
        <div class="text-center md:text-left">
          <p class="text-4xl font-extralight leading-tight tracking-tight text-white sm:text-5xl md:text-6xl">
            One donation can save up to <span class="whitespace-nowrap text-primary">three lives.</span>
          </p>
          <p class="mx-auto mt-6 max-w-sm text-sm font-light leading-relaxed text-white/50 md:mx-0">
            A single unit is separated into red cells, plasma, and platelets, and each can go to a different patient.
          </p>
          <NuxtLink
            to="/register"
            class="group mt-10 inline-flex items-center gap-3 rounded-full border border-white/25 px-8 py-4 text-sm font-light uppercase tracking-[0.2em] text-white transition-colors hover:bg-white hover:text-black"
          >
            <span class="text-primary transition-transform duration-300 group-hover:translate-x-1 group-hover:text-black">&rarr;</span>
            Become a donor
          </NuxtLink>
        </div>
      </div>
    </section>

    <!-- Footer -->
    <footer class="relative z-30 border-t border-white/10 bg-black px-6 py-10 md:px-10">
      <div class="mx-auto flex max-w-5xl flex-col items-center justify-between gap-6 md:flex-row">
        <span class="text-base font-light uppercase tracking-[0.35em]">Bloodlink<sup class="ml-0.5 text-[0.6em] tracking-normal text-white/60">&copy;</sup></span>
        <div class="flex items-center gap-8 text-xs font-light uppercase tracking-[0.2em] text-white/50">
          <NuxtLink to="/login" class="transition-colors hover:text-white">Sign in</NuxtLink>
          <NuxtLink to="/register" class="transition-colors hover:text-white">Register</NuxtLink>
          <NuxtLink to="/staff-login" class="transition-colors hover:text-white">Staff</NuxtLink>
        </div>
        <p class="text-xs font-light text-white/40">&copy; {{ new Date().getFullYear() }} BloodLink</p>
      </div>
    </footer>
  </div>
</template>

<script setup lang="ts">
definePageMeta({ layout: false })
useHead({ bodyAttrs: { class: 'bg-black' } })

const menuOpen = ref(false)

const menuLinks = [
  { index: '01', label: 'Why donate', href: '#why' },
  { index: '02', label: 'How it works', href: '#how' },
  { index: '03', label: 'For organizations', href: '#roles' },
]

const stats = [
  { value: '12,480', label: 'Registered donors' },
  { value: '38', label: 'Partner blood banks' },
  { value: '21,900', label: 'Units delivered' },
  { value: '< 30 min', label: 'Avg. request match' },
]

const journey = [
  { title: 'Donate', color: '#e53847', body: 'A donor gives one unit, about 450 ml, at a partner blood bank.' },
  { title: 'Screen', color: '#ff8a8a', body: 'Every unit is tested for blood type and infections before anyone can use it.' },
  { title: 'Store', color: '#7aa2ff', body: 'Safe units are refrigerated and tracked in inventory by type and expiry.' },
  { title: 'Match', color: '#f2b84b', body: 'A hospital requests a type and urgency, and the right unit is matched.' },
  { title: 'Transfuse', color: '#ff3b4f', body: 'The unit reaches the patient, and the transfusion is recorded against it.' },
]

// how far through the pinned journey section the reader has scrolled (0..1)
const journeyEl = ref<HTMLElement | null>(null)
const journeyProgress = ref(0)
const stage = computed(() => Math.min(4, Math.floor(journeyProgress.value * 5)))
const segmentFill = (i: number) => Math.min(1, Math.max(0, journeyProgress.value * 5 - i)) * 100
const updateJourney = () => {
  const el = journeyEl.value
  if (!el) return
  const r = el.getBoundingClientRect()
  const total = r.height - window.innerHeight
  journeyProgress.value = total > 0 ? Math.min(1, Math.max(0, -r.top / total)) : 0
}
onMounted(() => {
  updateJourney()
  window.addEventListener('scroll', updateJourney, { passive: true })
  window.addEventListener('resize', updateJourney)
})

const steps = [
  { title: 'Register and check eligibility', body: 'Create your profile and answer a few health questions to see if you can donate today.' },
  { title: 'Book an appointment', body: 'Pick a blood bank and a time that suits you. We handle the reminders.' },
  { title: 'Donate and track your impact', body: 'Give blood, then follow your test results, history, and the lives your donations support.' },
]

const roles = [
  { icon: 'volunteer_activism', title: 'Donors', items: ['Check eligibility and book appointments', 'Track donation history and test results', 'Earn achievements and reminders'] },
  { icon: 'local_hospital', title: 'Hospitals', items: ['Request blood by type and urgency', 'Record transfusions against each unit', 'Watch inventory and request history'] },
  { icon: 'inventory_2', title: 'Blood banks', items: ['Manage donors, health checks, appointments', 'Track inventory and flag unsafe units', 'Fulfil hospital requests in order'] },
]

onBeforeUnmount(() => {
  window.removeEventListener('scroll', updateJourney)
  window.removeEventListener('resize', updateJourney)
  if (import.meta.client) document.body.classList.remove('bg-black')
})
</script>

<style scoped>
.menu-enter-active,
.menu-leave-active { transition: opacity 0.4s ease, transform 0.4s ease; }
.menu-enter-from,
.menu-leave-to { opacity: 0; transform: translateY(-1rem); }

.stage-enter-active,
.stage-leave-active { transition: opacity 0.35s ease, transform 0.35s ease, filter 0.35s ease; }
.stage-enter-from { opacity: 0; transform: translateY(12px); filter: blur(6px); }
.stage-leave-to { opacity: 0; transform: translateY(-12px); filter: blur(6px); }

@media (prefers-reduced-motion: reduce) {
  .stage-enter-active,
  .stage-leave-active { transition: opacity 0.2s ease; }
  .stage-enter-from,
  .stage-leave-to { transform: none; filter: none; }
  .menu-enter-active,
  .menu-leave-active { transition: opacity 0.2s ease; }
  .menu-enter-from,
  .menu-leave-to { transform: none; }
}
</style>
