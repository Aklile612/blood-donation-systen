export const useApi = () => {
  const config = useRuntimeConfig()
  const { token } = useAuth()

  const apiFetch = async <T = any>(endpoint: string, options: any = {}): Promise<T> => {
    const headers: Record<string, string> = {
      'Content-Type': 'application/json',
      ...options.headers,
    }

    if (token.value) {
      headers['Authorization'] = `Bearer ${token.value}`
    }

    return await $fetch<T>(`${config.public.apiBase}${endpoint}`, {
      ...options,
      headers,
    })
  }

  return { apiFetch }
}
<!-- gogreen-137 -->
