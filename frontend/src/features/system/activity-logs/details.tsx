import { format } from 'date-fns'
import type { ActivityLog } from '@/types/activity-log'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogTrigger,
  DialogContent,
  DialogTitle,
  DialogDescription,
} from '@/components/ui/dialog'
import { eventLabel, resultLabel } from './labels'

export function Details({ event }: { event: ActivityLog }) {
  const fields = [
    ['事件 ID', event.id],
    [
      '操作时间',
      format(new Date(event.occurred_at), 'yyyy-MM-dd HH:mm:ss.SSS'),
    ],
    ['操作人', event.actor_name || '未认证'],
    ['用户 ID', event.actor_id],
    ['对象 ID', event.target_id],
    ['客户端标识', event.source === 'mcp' ? 'MCP' : 'API'],
    ['来源 IP', event.ip],
    ['请求', event.method + ' ' + event.route],
    ['结果', resultLabel(event.status) + ' · HTTP ' + event.status],
    ['耗时', event.duration_ms + ' ms'],
  ]
  return (
    <Dialog>
      <DialogTrigger
        render={
          <Button variant='link' size='sm'>
            详情
          </Button>
        }
      />
      <DialogContent>
        <DialogTitle>{eventLabel(event)}</DialogTitle>
        <DialogDescription>
          {event.audit ? '审计事件' : '常规操作'} · 时间以本地时区显示
        </DialogDescription>
        <dl className='grid grid-cols-[5rem_1fr] gap-x-4 text-sm'>
          {fields.map(([name, value]) => (
            <div
              key={name}
              className='col-span-2 grid grid-cols-subgrid border-t py-3'
            >
              <dt className='text-muted-foreground'>{name}</dt>
              <dd className='break-all'>{value || '—'}</dd>
            </div>
          ))}
        </dl>
      </DialogContent>
    </Dialog>
  )
}
