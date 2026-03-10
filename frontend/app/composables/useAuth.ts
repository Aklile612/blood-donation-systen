interface User {
  id: string
  full_name: string
  email: string
  role: string
  first_login: boolean
  workplace_id?: string
}


function decodeJwtPayload(token: string): Record<string, any> | null {
  try {
    const parts = token.split('.')
    if (parts.length !== 3) return null
    const payload = parts[1]!
    const json = atob(payload.replace(/-/g, '+').replace(/_/g, '/'))
    return JSON.parse(json)
  } catch {
    return null
  }
}


function userFromJwt(token: string): User | null {
  const payload = decodeJwtPayload(token)
  if (!payload || !payload.sub) return null

  const hasuraClaims = payload['https://hasura.io/jwt/claims'] as Record<string, any> | undefined
  return {
    id: payload.sub as string,
    full_name: (payload.full_name || '') as string,
    email: (payload.email || '') as string,
    role: (hasuraClaims?.['x-hasura-default-role'] || 'donor') as string,
    first_login: false,
    workplace_id: (hasuraClaims?.['x-hasura-workplace-id'] || '') as string,
  }
}

export const useAuth = () => {
  const token = useCookie<string | null>('auth_token', { default: () => null, maxAge: 60 * 60 * 24 * 7 })

  const user = useState<User | null>('auth_user', () => {
    if (token.value) {
      return userFromJwt(token.value)
    }
    return null
  })

  if (token.value && !user.value) {
    user.value = userFromJwt(token.value)
  }

  const config = useRuntimeConfig()

  const isLoggedIn = computed(() => !!token.value && !!user.value)
  const userRole = computed(() => user.value?.role || '')

  const login = async (email: string, password: string) => {
    const res = await $fetch<{ token: string; user: User }>(`${config.public.apiBase}/login`, {
      method: 'POST',
      body: { email, password },
    })
    token.value = res.token
    // Use the user from the response, but also ensure we can decode from token as fallback
    user.value = res.user || userFromJwt(res.token)
    return res
  }

  const loginStaff = async (email: string, password: string) => {
    const res = await $fetch<{ token: string; first_login: boolean; role: string; workplace_id: string }>(`${config.public.apiBase}/login/staff`, {
      method: 'POST',
      body: { email, password },
    })
    token.value = res.token
    const decoded = userFromJwt(res.token)
    if (decoded) {
      decoded.first_login = res.first_login
      decoded.workplace_id = res.workplace_id
    }
    user.value = decoded
    return res
  }

  const register = async (data: {
    full_name: string
    email: string
    password: string
    fayda_id: string
    blood_type: string
    date_of_birth: string
    address?: string
    last_donation_date?: string
  }) => {
    const res = await $fetch<{ token: string; user: User }>(`${config.public.apiBase}/register`, {
      method: 'POST',
      body: data,
    })
    token.value = res.token
    user.value = res.user || userFromJwt(res.token)
    return res
  }

  const logout = () => {
    token.value = null
    user.value = null
    navigateTo('/login')
  }

  return {
    token,
    user,
    isLoggedIn,
    userRole,
    login,
    loginStaff,
    register,
    logout,
  }
}
