export default defineNuxtRouteMiddleware((to) => {
  const { isLoggedIn, user } = useAuth()

  if (!isLoggedIn.value) {
    return navigateTo('/staff-login')
  }

  if (user.value?.role !== 'blood_bank_staff' && user.value?.role !== 'hospital_staff') {
    return navigateTo('/staff-login')
  }
})
