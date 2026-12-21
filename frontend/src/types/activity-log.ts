export type ActivityLog = {
  id: string
  occurred_at: string
  actor_id: string
  actor_name: string
  method: string
  route: string
  source: string
  target_id: string
  ip: string
  status: number
  duration_ms: number
  audit: boolean
}

export type ActivityDay = {
  day: string
  total: number
  audited: number
  failed: number
  denied: number
}

export type ActivityFilter = {
  page?: number
  page_size?: number
  keyword?: string
  method?: string
  result?: 'success' | 'failed' | 'denied'
  audit?: boolean
  start_time?: string
  end_time?: string
}

export type ActivityPage = {
  list: ActivityLog[]
  page: number
  page_size: number
  total: number
  total_pages: number
}
