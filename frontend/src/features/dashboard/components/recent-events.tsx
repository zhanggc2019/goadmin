import { format } from 'date-fns'
import { CircleCheck, CircleX } from 'lucide-react'
import { userSourceLabel } from '@/constants/user-source'
import { Badge } from '@/components/ui/badge'
import { Skeleton } from '@/components/ui/skeleton'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { eventLabel, resultLabel } from '@/features/system/activity-logs/labels'
import { useActivity } from '@/features/system/activity-logs/use-activity'
import { useLoginLogs } from '@/features/system/login-logs/hooks/use-login-logs'

type EventRow = {
  id: string
  title: string
  detail: string
  ip: string
  result: string
  failed: boolean
  time: Date
  audit?: boolean
}

function Events({
  login = false,
  loading,
  error,
  rows,
}: {
  login?: boolean
  loading: boolean
  error: boolean
  rows: EventRow[]
}) {
  if (loading) return <Skeleton className='h-60' />
  return (
    <div className='overflow-hidden rounded-lg border'>
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>{login ? '登录账号' : '操作'}</TableHead>
            <TableHead className='hidden @lg/main:table-cell'>
              {login ? '登录方式' : '操作人'}
            </TableHead>
            <TableHead>结果</TableHead>
            <TableHead className='hidden @2xl/main:table-cell'>
              IP 地址
            </TableHead>
            <TableHead className='text-end'>时间</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {rows.map((row) => (
            <TableRow key={row.id}>
              <TableCell className='w-2/5 max-w-0 pe-1 @lg/main:w-1/4'>
                <div className='flex items-center gap-2 font-medium'>
                  <span className='truncate' title={row.title}>
                    {row.title}
                  </span>
                  {row.audit && (
                    <Badge
                      variant='outline'
                      className='text-muted-foreground hidden @lg/main:inline-flex'
                    >
                      审计
                    </Badge>
                  )}
                </div>
                <div className='text-muted-foreground mt-1 truncate text-xs @lg/main:hidden'>
                  {row.detail}
                </div>
              </TableCell>
              <TableCell className='hidden max-w-48 truncate @lg/main:table-cell'>
                {row.detail}
              </TableCell>
              <TableCell className='px-1 @lg/main:px-4'>
                <Badge variant='outline' className='gap-1.5 font-normal'>
                  {row.failed ? (
                    <CircleX className='text-destructive' />
                  ) : (
                    <CircleCheck className='fill-emerald-500 text-white' />
                  )}
                  {row.result}
                </Badge>
              </TableCell>
              <TableCell className='text-muted-foreground hidden tabular-nums @2xl/main:table-cell'>
                {row.ip}
              </TableCell>
              <TableCell className='text-muted-foreground ps-0 text-end text-xs tabular-nums @lg/main:text-sm'>
                <time dateTime={row.time.toISOString()}>
                  {format(row.time, 'MM-dd HH:mm')}
                </time>
              </TableCell>
            </TableRow>
          ))}
          {!rows.length && (
            <TableRow>
              <TableCell
                colSpan={5}
                className='text-muted-foreground h-32 text-center'
              >
                {error ? '加载失败，请刷新重试' : '暂无记录'}
              </TableCell>
            </TableRow>
          )}
        </TableBody>
      </Table>
    </div>
  )
}

export function RecentActivity() {
  const query = useActivity({ page: 1, page_size: 5 })
  return (
    <Events
      loading={query.isLoading}
      error={query.isError}
      rows={(query.data?.list ?? []).map((e) => ({
        id: e.id,
        title: eventLabel(e),
        detail: e.actor_name || '未认证',
        ip: e.ip,
        result: resultLabel(e.status),
        failed: e.status >= 400,
        time: new Date(e.occurred_at),
        audit: e.audit,
      }))}
    />
  )
}

export function RecentLogins() {
  const query = useLoginLogs({ page: 1, page_size: 5 })
  return (
    <Events
      login
      loading={query.isLoading}
      error={query.isError}
      rows={(query.data?.list ?? []).map((e) => ({
        id: e.id,
        title: e.email || '未识别账号',
        detail: [userSourceLabel(e.source), e.browser]
          .filter(Boolean)
          .join(' · '),
        ip: e.login_ip,
        result: e.status === 'success' ? '成功' : '失败',
        failed: e.status !== 'success',
        time: new Date(e.login_time),
      }))}
    />
  )
}
