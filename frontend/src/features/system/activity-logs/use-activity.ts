import { useQuery } from '@tanstack/react-query'
import { getActivityLogs, getActivitySummary } from '@/services/activityLogApi'
import type { ActivityFilter } from '@/types/activity-log'
import { useAuthStore } from '@/stores/auth-store'

export function useActivity(params: ActivityFilter) {
  const user = useAuthStore((state) => state.auth.profile?.id)
  return useQuery({
    queryKey: ['activity-logs', user, params],
    queryFn: () => getActivityLogs(params),
    retry: false,
  })
}

export function useActivitySummary() {
  const user = useAuthStore((state) => state.auth.profile?.id)
  return useQuery({
    queryKey: ['activity-summary', user],
    queryFn: getActivitySummary,
    retry: false,
  })
}
