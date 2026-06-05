export default defineNuxtRouteMiddleware((to) => {
  const { isLoggedIn, user } = useAuth()

  if (!isLoggedIn.value) {
    return navigateTo('/staff-login')
  }

  if (user.value?.role !== 'admin') {
    return navigateTo('/staff-login')
  }
})
<!-- gogreen-11 -->
<!-- gogreen-26 -->
