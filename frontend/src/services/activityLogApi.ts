import { apiClient } from '@/services/config'
import type {
  ActivityDay,
  ActivityFilter,
  ActivityPage,
} from '@/types/activity-log'
import { buildSearchParams } from '@/lib/query-params'

const path = '/api/v1/system/activity-logs'

export async function getActivityLogs(
  params: ActivityFilter
): Promise<ActivityPage> {
  const response = await apiClient.get(path + '?' + buildSearchParams(params))
  return response.data.data
}

export async function getActivitySummary(): Promise<ActivityDay[]> {
  const response = await apiClient.get(path + '/summary')
  return response.data.data
}
