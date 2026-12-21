import z from 'zod'
import { createFileRoute } from '@tanstack/react-router'
import { ActivityLogs } from '@/features/system/activity-logs'

const searchSchema = z.object({
  page: z.number().int().min(1).max(10000000).optional().catch(1),
  pageSize: z.number().int().min(1).max(100).optional().catch(10),
  keyword: z.string().max(100).optional().catch(''),
  method: z
    .enum(['GET', 'POST', 'PUT', 'PATCH', 'DELETE'])
    .optional()
    .catch(undefined),
  result: z.enum(['success', 'failed', 'denied']).optional().catch(undefined),
  audit: z.boolean().optional().catch(undefined),
  start: z.iso.date().optional().catch(undefined),
  end: z.iso.date().optional().catch(undefined),
})

export const Route = createFileRoute('/_authenticated/system/activity-logs')({
  validateSearch: searchSchema,
  component: ActivityLogs,
})
