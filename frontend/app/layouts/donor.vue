<template>
  <div class="min-h-screen bg-background-light dark:bg-background-dark font-display text-slate-900 dark:text-slate-100">
    <DonorSidebar />
    <main class="lg:ml-64 min-h-screen flex flex-col">
      <DonorHeader />
      <div class="flex-1 p-6 md:p-8 max-w-5xl mx-auto w-full">
        <NuxtPage />
      </div>
      <footer class="p-8 mt-12 border-t border-slate-200 dark:border-slate-800 text-center">
        <p class="text-xs text-slate-400">© 2026 BloodLink Organization. All rights reserved.</p>
      </footer>
    </main>
  </div>
</template>
