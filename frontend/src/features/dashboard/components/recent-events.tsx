import { format } from 'date-fns'
import { Link } from '@tanstack/react-router'
import { ArrowUpRight, ShieldCheck, Activity, Monitor } from 'lucide-react'
import { cn } from '@/lib/utils'
import { userSourceLabel } from '@/constants/user-source'
import { Card } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { eventLabel, resultLabel } from '@/features/system/activity-logs/labels'
import { useActivity } from '@/features/system/activity-logs/use-activity'
import { useLoginLogs } from '@/features/system/login-logs/hooks/use-login-logs'

function Events({
  title,
  to,
  loading,
  error,
  children,
}: {
  title: string
  to: string
  loading: boolean
  error: boolean
  children: React.ReactNode[]
}) {
  return (
    <Card className='min-w-0 gap-2 p-5 shadow-xs'>
      <div className='flex items-center justify-between'>
        <h2 className='font-semibold'>{title}</h2>
        <Link
          className='text-primary inline-flex items-center gap-1 text-xs hover:underline'
          to={to}
        >
          查看全部
          <ArrowUpRight className='size-3.5' />
        </Link>
      </div>
      {loading ? (
        <Skeleton className='h-40' />
      ) : children.length ? (
        <ul className='divide-y'>{children}</ul>
      ) : (
        <p className='text-muted-foreground grid min-h-28 place-items-center text-sm'>
          {error ? '加载失败，请刷新重试' : '暂无记录'}
        </p>
      )}
    </Card>
  )
}

function EventRow({
  icon,
  title,
  detail,
  result,
  failed,
  time,
}: {
  icon: React.ReactNode
  title: string
  detail: string
  result: string
  failed: boolean
  time: Date
}) {
  return (
    <li className='flex items-center gap-3 py-3 last:pb-0'>
      <div className='bg-muted text-muted-foreground grid size-9 shrink-0 place-items-center rounded-full [&>svg]:size-4'>
        {icon}
      </div>
      <div className='min-w-0 flex-1'>
        <div className='truncate text-sm font-medium'>{title}</div>
        <div className='text-muted-foreground mt-0.5 truncate text-xs'>
          {detail}
        </div>
      </div>
      <div className='text-end text-xs'>
        <span
          className={cn(
            failed
              ? 'text-destructive'
              : 'text-emerald-700 dark:text-emerald-400'
          )}
        >
          {result}
        </span>
        <div className='text-muted-foreground mt-1 tabular-nums'>
          {format(time, 'MM-dd HH:mm')}
        </div>
      </div>
    </li>
  )
}

export function RecentActivity() {
  const query = useActivity({ page: 1, page_size: 5 })
  return (
    <Events
      title='最近操作'
      to='/system/activity-logs'
      loading={query.isLoading}
      error={query.isError}
    >
      {(query.data?.list ?? []).map((e) => (
        <EventRow
          key={e.id}
          icon={e.audit ? <ShieldCheck /> : <Activity />}
          title={eventLabel(e)}
          detail={[e.actor_name || '未认证', e.ip].join(' · ')}
          result={resultLabel(e.status)}
          failed={e.status >= 400}
          time={new Date(e.occurred_at)}
        />
      ))}
    </Events>
  )
}

export function RecentLogins() {
  const query = useLoginLogs({ page: 1, page_size: 5 })
  return (
    <Events
      title='最近登录'
      to='/system/login-logs'
      loading={query.isLoading}
      error={query.isError}
    >
      {(query.data?.list ?? []).map((e) => (
        <EventRow
          key={e.id}
          icon={<Monitor />}
          title={e.email || '未识别账号'}
          detail={[userSourceLabel(e.source), e.browser, e.login_ip]
            .filter(Boolean)
            .join(' · ')}
          result={e.status === 'success' ? '成功' : '失败'}
          failed={e.status !== 'success'}
          time={new Date(e.login_time)}
        />
      ))}
    </Events>
  )
}
