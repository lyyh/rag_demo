import { ApiClient } from '@/api/client'
import { useAuthStore } from '@/stores/auth'

export function useApi() {
  const auth = useAuthStore()
  return new ApiClient(() => auth.token)
}
