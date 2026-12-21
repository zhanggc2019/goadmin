import type { ActivityDay } from '@/types/activity-log'

export type Metric = Exclude<keyof ActivityDay, 'day'>

// The API returns consecutive UTC dates, including zero-count days and today.
export function summarizeActivity(data: ActivityDay[], period: number) {
  const days = data.slice(-period)
  function metric(key: Metric) {
    const total = days.reduce((sum, day) => sum + day[key], 0)
    return {
      total,
      today: days[days.length - 1]?.[key] ?? 0,
      average: days.length ? total / days.length : 0,
    }
  }
  return { days, metric }
}
