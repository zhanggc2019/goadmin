import { useState } from 'react'
import type { ActivityDay } from '@/types/activity-log'
import {
  Activity,
  ShieldCheck,
  TriangleAlert,
  ShieldOff,
  ChartArea,
} from 'lucide-react'
import {
  Area,
  AreaChart,
  CartesianGrid,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Card,
  CardHeader,
  CardDescription,
  CardTitle,
  CardFooter,
  CardContent,
  CardAction,
} from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { useActivitySummary } from '@/features/system/activity-logs/use-activity'
import { summarizeActivity } from '../summary'

const metrics = [
  ['total', '操作总数', Activity],
  ['audited', '审计事件', ShieldCheck],
  ['failed', '失败请求', TriangleAlert],
  ['denied', '访问拒绝', ShieldOff],
] as const
const series = [
  { key: 'total', label: '全部操作', color: 'var(--chart-1)' },
  { key: 'audited', label: '审计事件', color: 'var(--chart-2)' },
] as const

function Trend({ days }: { days: ActivityDay[] }) {
  if (!days.some((day) => day.total)) {
    return (
      <div className='text-muted-foreground flex h-full flex-col items-center justify-center gap-3 text-sm'>
        <ChartArea className='size-7' strokeWidth={1.5} />
        所选时段内暂无操作
      </div>
    )
  }
  return (
    <ResponsiveContainer width='100%' height='100%'>
      <AreaChart
        data={days}
        margin={{ top: 10, right: 18, bottom: 0, left: 0 }}
      >
        <defs>
          {series.map(({ key, color }) => (
            <linearGradient
              key={key}
              id={key + 'Fill'}
              x1='0'
              x2='0'
              y1='0'
              y2='1'
            >
              <stop offset='0%' stopColor={color} stopOpacity={0.35} />
              <stop offset='100%' stopColor={color} stopOpacity={0.025} />
            </linearGradient>
          ))}
        </defs>
        <CartesianGrid vertical={false} stroke='var(--border)' />
        <XAxis
          dataKey='day'
          tickFormatter={(value) => String(value).slice(5).replace('-', '/')}
          minTickGap={28}
          axisLine={false}
          tickLine={false}
          tickMargin={10}
          stroke='var(--muted-foreground)'
        />
        <YAxis
          axisLine={false}
          tickLine={false}
          allowDecimals={false}
          width='auto'
          tickMargin={10}
          stroke='var(--muted-foreground)'
        />
        <Tooltip
          cursor={{ stroke: 'var(--muted-foreground)', strokeDasharray: '3 3' }}
          contentStyle={{
            background: 'var(--popover)',
            border: '1px solid var(--border)',
            borderRadius: 8,
            boxShadow: 'var(--shadow-sm)',
          }}
          labelStyle={{ fontWeight: 500, marginBottom: 4 }}
        />
        {series.map(({ key, label, color }) => (
          <Area
            key={key}
            type='monotone'
            dataKey={key}
            name={label}
            stroke={color}
            strokeWidth={2}
            fill={'url(#' + key + 'Fill)'}
            isAnimationActive={false}
          />
        ))}
      </AreaChart>
    </ResponsiveContainer>
  )
}

export function Overview() {
  const [period, setPeriod] = useState(30)
  const { data, isLoading, isError } = useActivitySummary()
  if (isLoading)
    return (
      <div className='grid grid-cols-2 gap-4 @4xl/main:grid-cols-4' aria-busy>
        {metrics.map(([key]) => (
          <Skeleton key={key} className='h-40 rounded-xl' />
        ))}
        <Skeleton className='col-span-full h-80 rounded-xl' />
      </div>
    )
  if (isError || !data)
    return (
      <Card className='text-muted-foreground items-center text-sm' role='alert'>
        活动统计加载失败，请刷新重试。
      </Card>
    )
  const { days, metric } = summarizeActivity(data, period)
  return (
    <>
      <section
        className='grid grid-cols-2 gap-3 @lg/main:gap-4 @4xl/main:grid-cols-4'
        aria-label={'近 ' + period + ' 天统计'}
      >
        {metrics.map(([key, label, Icon]) => {
          const { total, today, average } = metric(key)
          return (
            <Card
              key={key}
              className='from-primary/[0.035] to-card dark:bg-card min-w-0 gap-4 bg-linear-to-t py-4 shadow-xs @lg/main:py-5 dark:bg-none'
            >
              <CardHeader className='gap-2 px-4 @lg/main:px-5'>
                <CardDescription className='text-[13px] @lg/main:text-sm'>
                  {label}
                  <span className='text-muted-foreground/80 ms-1.5 hidden text-xs @4xl/main:inline'>
                    · {period} 天
                  </span>
                </CardDescription>
                <CardAction>
                  <Icon className='text-muted-foreground size-4' />
                </CardAction>
                <CardTitle className='col-span-full text-2xl tracking-tight break-all tabular-nums @lg/main:text-3xl'>
                  {total.toLocaleString()}
                </CardTitle>
              </CardHeader>
              <CardFooter className='text-muted-foreground flex flex-wrap gap-x-2 gap-y-1 px-4 text-xs tabular-nums @lg/main:px-5'>
                <Badge
                  variant='outline'
                  className='bg-background/60 rounded-full px-2'
                >
                  今日 {today.toLocaleString()}
                </Badge>
                <span>
                  日均{' '}
                  {average.toLocaleString('zh-CN', {
                    maximumFractionDigits: 1,
                  })}
                </span>
              </CardFooter>
            </Card>
          )
        })}
      </section>
      <Card className='min-w-0 gap-4 py-5 shadow-xs'>
        <CardHeader className='flex flex-wrap items-center justify-between gap-3 px-4 @lg/main:px-5'>
          <div className='space-y-1.5'>
            <CardTitle>操作趋势</CardTitle>
            <CardDescription className='text-xs @lg/main:text-sm'>
              近 {period} 天的操作与审计事件 · UTC
            </CardDescription>
          </div>
          <div
            className='inline-flex rounded-lg border p-0.5 shadow-xs'
            role='group'
            aria-label='统计周期'
          >
            {[7, 14, 30].map((value) => (
              <Button
                key={value}
                size='sm'
                variant='ghost'
                className='aria-pressed:bg-muted h-7 px-3 text-xs'
                aria-pressed={period === value}
                onClick={() => setPeriod(value)}
              >
                近 {value} 天
              </Button>
            ))}
          </div>
        </CardHeader>
        <CardContent className='h-52 min-w-0 px-2 text-xs @lg/main:h-60 @lg/main:px-4'>
          <Trend days={days} />
        </CardContent>
        <CardFooter className='justify-center gap-5 text-xs'>
          {series.map(({ key, label, color }) => (
            <span key={key} className='flex items-center gap-1.5'>
              <i
                className='size-2.5 rounded-[3px]'
                style={{ background: color }}
              />
              {label}
            </span>
          ))}
        </CardFooter>
      </Card>
    </>
  )
}
