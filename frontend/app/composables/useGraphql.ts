export const useGraphql = () => {
  const config = useRuntimeConfig()
  const { token } = useAuth()

  const query = async <T = any>(gql: string, variables: Record<string, any> = {}): Promise<T> => {
    const headers: Record<string, string> = {
      'Content-Type': 'application/json',
    }

    if (token.value) {
      headers['Authorization'] = `Bearer ${token.value}`
    }

    const res = await $fetch<{ data: T; errors?: any[] }>(config.public.hasuraUrl as string, {
      method: 'POST',
      headers,
      body: { query: gql, variables },
    })

    if (res.errors && res.errors.length > 0) {
      throw new Error(res.errors[0].message)
    }

    return res.data
  }

  return { query }
}
<!-- gogreen-53 -->
<!-- gogreen-101 -->
