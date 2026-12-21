import z from 'zod'
import { createFileRoute } from '@tanstack/react-router'
import { LoginLogs } from '@/features/system/login-logs'

const loginLogsSearchSchema = z.object({
  page: z.number().optional().catch(1),
  pageSize: z.number().optional().catch(10),
  email: z.string().optional().catch(''),
  status: z
    .preprocess(
      (value) => (Array.isArray(value) ? value[0] : value),
      z.enum(['success', 'failed']).optional()
    )
    .catch(undefined),
  source: z.enum(['shadmin', 'github', 'google']).optional().catch(undefined),
})

export const Route = createFileRoute('/_authenticated/system/login-logs')({
  validateSearch: loginLogsSearchSchema,
  component: LoginLogs,
})
