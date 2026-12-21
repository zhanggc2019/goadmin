import { format } from 'date-fns'
import type { ColumnDef } from '@tanstack/react-table'
import type { ActivityLog } from '@/types/activity-log'
import { ShieldCheck } from 'lucide-react'
import { cn } from '@/lib/utils'
import { Badge } from '@/components/ui/badge'
import { Details } from './details'
import { eventLabel, resultLabel } from './labels'

export const columns: ColumnDef<ActivityLog>[] = [
  {
    accessorKey: 'occurred_at',
    header: '操作时间',
    cell: ({ row }) => (
      <span className='text-muted-foreground tabular-nums'>
        {format(new Date(row.original.occurred_at), 'yyyy-MM-dd HH:mm:ss')}
      </span>
    ),
  },
  {
    accessorKey: 'actor_name',
    header: '操作人',
    cell: ({ row }) => (
      <span className='block max-w-40 truncate font-medium'>
        {row.original.actor_name || '未认证'}
      </span>
    ),
  },
  {
    accessorKey: 'route',
    header: '操作',
    cell: ({ row }) => (
      <div className='flex items-center gap-2'>
        {eventLabel(row.original)}
        {row.original.source === 'mcp' && <Badge variant='outline'>MCP</Badge>}
        {row.original.audit && (
          <Badge variant='secondary'>
            <ShieldCheck />
            审计
          </Badge>
        )}
      </div>
    ),
  },
  { accessorKey: 'ip', header: '来源 IP' },
  {
    accessorKey: 'status',
    header: '结果',
    cell: ({ row }) => (
      <span
        className={cn(
          'inline-flex items-center gap-1.5 text-xs font-medium',
          row.original.status < 400
            ? 'text-emerald-700 dark:text-emerald-400'
            : 'text-destructive'
        )}
      >
        <span className='size-1.5 rounded-full bg-current' />
        {resultLabel(row.original.status)} · {row.original.status}
      </span>
    ),
  },
  {
    accessorKey: 'duration_ms',
    header: '耗时',
    cell: ({ row }) => row.original.duration_ms + ' ms',
  },
  {
    id: 'detail',
    header: '',
    cell: ({ row }) => <Details event={row.original} />,
  },
]
