import type { ActivityDay } from '@/types/activity-log'
import { Activity, ShieldCheck, TriangleAlert, ShieldOff } from 'lucide-react'
import {
  Area,
  AreaChart,
  CartesianGrid,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts'
import { cn } from '@/lib/utils'
import { Card } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { useActivitySummary } from '@/features/system/activity-logs/use-activity'

const metrics = [
  ['total', '操作总数', Activity, 'bg-secondary text-primary'],
  [
    'audited',
    '审计事件',
    ShieldCheck,
    'bg-violet-500/10 text-violet-600 dark:text-violet-300',
  ],
  [
    'failed',
    '失败请求',
    TriangleAlert,
    'bg-orange-500/10 text-orange-600 dark:text-orange-300',
  ],
  [
    'denied',
    '访问拒绝',
    ShieldOff,
    'bg-rose-500/10 text-rose-600 dark:text-rose-300',
  ],
] as const

function Trend({ days }: { days: ActivityDay[] }) {
  return (
    <Card className='min-w-0 gap-4 p-5 shadow-xs lg:col-span-2'>
      <div className='flex flex-wrap items-center justify-between gap-2'>
        <div>
          <h2 className='font-semibold'>操作趋势</h2>
          <p className='text-muted-foreground mt-1 text-xs'>
            按 UTC 自然日统计
          </p>
        </div>
        <div className='text-muted-foreground flex gap-4 text-xs'>
          <span className='flex items-center gap-1.5'>
            <i className='bg-chart-1 size-2 rounded-full' />
            全部操作
          </span>
          <span className='flex items-center gap-1.5'>
            <i className='bg-chart-2 size-2 rounded-full' />
            审计事件
          </span>
        </div>
      </div>
      <div className='relative min-h-56 flex-1 text-xs'>
        <ResponsiveContainer
          width='100%'
          height='100%'
          className='absolute! inset-0'
        >
          <AreaChart
            data={days}
            margin={{ top: 12, right: 12, bottom: 0, left: 0 }}
          >
            <defs>
              <linearGradient id='activityFill' x1='0' x2='0' y1='0' y2='1'>
                <stop
                  offset='0%'
                  stopColor='var(--chart-1)'
                  stopOpacity={0.23}
                />
                <stop
                  offset='100%'
                  stopColor='var(--chart-1)'
                  stopOpacity={0.01}
                />
              </linearGradient>
            </defs>
            <CartesianGrid
              vertical={false}
              stroke='var(--border)'
              strokeDasharray='4 4'
            />
            <XAxis
              dataKey='day'
              tickFormatter={(value) =>
                String(value).slice(5).replace('-', '/')
              }
              minTickGap={20}
              axisLine={false}
              tickLine={false}
              tickMargin={10}
              stroke='var(--muted-foreground)'
            />
            <YAxis
              axisLine={false}
              tickLine={false}
              allowDecimals={false}
              width={36}
              tickMargin={10}
              stroke='var(--muted-foreground)'
            />
            <Tooltip
              contentStyle={{
                background: 'var(--popover)',
                border: '1px solid var(--border)',
                borderRadius: 10,
              }}
            />
            <Area
              type='monotone'
              dataKey='total'
              name='全部操作'
              stroke='var(--chart-1)'
              strokeWidth={2.5}
              fill='url(#activityFill)'
              isAnimationActive={false}
            />
            <Area
              type='monotone'
              dataKey='audited'
              name='审计事件'
              stroke='var(--chart-2)'
              strokeWidth={2}
              strokeDasharray='5 4'
              fill='none'
              isAnimationActive={false}
            />
          </AreaChart>
        </ResponsiveContainer>
        {!days.some((d) => d.total) && (
          <span className='text-muted-foreground absolute inset-0 grid place-items-center'>
            所选时段内暂无操作
          </span>
        )}
      </div>
    </Card>
  )
}

export function Overview({ period }: { period: number }) {
  const { data, isLoading, isError } = useActivitySummary()
  if (isLoading) return <Skeleton className='h-96 lg:col-span-3' />
  if (isError || !data)
    return (
      <Card className='text-muted-foreground justify-center p-6 text-sm lg:col-span-2'>
        活动统计加载失败，请刷新重试。
      </Card>
    )
  const days = data.slice(-period)
  return (
    <>
      <div className='grid grid-cols-2 gap-3 lg:col-span-3 lg:grid-cols-4 lg:gap-5'>
        {metrics.map(([key, label, Icon, tint]) => {
          const count = days.reduce((n, day) => n + day[key], 0)
          return (
            <Card key={key} className='gap-2 p-4 shadow-xs md:px-5'>
              <div className='text-muted-foreground flex items-center justify-between gap-1 text-sm'>
                {label}
                <div
                  className={cn(
                    'grid size-8 place-items-center rounded-lg',
                    tint
                  )}
                >
                  <Icon className='size-[17px]' />
                </div>
              </div>
              <div className='flex flex-wrap items-baseline gap-x-3 gap-y-1'>
                <strong className='text-3xl font-semibold tracking-tight tabular-nums'>
                  {count.toLocaleString()}
                </strong>
                <span className='text-muted-foreground text-xs'>
                  今日 {days[days.length - 1]?.[key] ?? 0}
                </span>
              </div>
            </Card>
          )
        })}
      </div>
      <Trend days={days} />
    </>
  )
}
