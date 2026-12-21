import { useState } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import { ArrowUpRight, Layers, RefreshCw } from 'lucide-react'
import { useAuthStore } from '@/stores/auth-store'
import { getIconByName } from '@/lib/icons'
import { menuService } from '@/lib/menu-service'
import { navigationLinks } from '@/lib/navigation'
import { cn } from '@/lib/utils'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { Main } from '@/components/layout/main'
import { PageHeader } from '@/components/layout/page-header'
import { Overview } from './components/overview'
import { RecentActivity, RecentLogins } from './components/recent-events'

function Shortcuts({
  links,
  compact,
}: {
  links: ReturnType<typeof navigationLinks>
  compact: boolean
}) {
  return (
    <Card className='gap-4 p-5 shadow-xs'>
      <h2 className='font-semibold'>快捷入口</h2>
      <div
        className={cn(
          'grid gap-2',
          compact ? 'grid-cols-2' : 'grid-cols-2 sm:grid-cols-3 lg:grid-cols-4'
        )}
      >
        {links.map((link) => {
          const Icon = getIconByName(link.icon ?? '') ?? Layers
          const body = (
            <>
              <Icon className='text-primary size-5' strokeWidth={1.7} />
              <span className='max-w-full truncate'>{link.title}</span>
              {link.external && (
                <ArrowUpRight className='absolute end-2 top-2 size-3' />
              )}
            </>
          )
          const style =
            'relative flex min-w-0 flex-col items-center justify-center gap-2 rounded-lg bg-workspace py-3 px-1 text-[13px] hover:bg-secondary hover:text-primary transition-colors'
          return link.external ? (
            <a
              key={link.url}
              href={link.url}
              target='_blank'
              rel='noopener noreferrer'
              className={style}
            >
              {body}
            </a>
          ) : (
            <Link key={link.url} to={link.url} className={style}>
              {body}
            </Link>
          )
        })}
      </div>
    </Card>
  )
}

export function Dashboard() {
  const [period, setPeriod] = useState(7)
  const client = useQueryClient()
  const [refreshing, setRefreshing] = useState(false)
  const name = useAuthStore((state) => state.auth.profile?.username)
  const links = navigationLinks(menuService.getCachedMenuData() ?? []).filter(
    (link) => link.url !== '/'
  )
  const activity = menuService.isPathAllowed('/system/activity-logs')
  const login = menuService.isPathAllowed('/system/login-logs')
  const shortcuts = links.filter(
    (link) =>
      !activity ||
      !['/system/activity-logs', '/system/login-logs'].includes(link.url)
  )
  async function refresh() {
    setRefreshing(true)
    try {
      await client.refetchQueries({
        type: 'active',
        predicate: (q) =>
          ['activity-summary', 'activity-logs', 'login-logs'].includes(
            String(q.queryKey[0])
          ),
      })
    } finally {
      setRefreshing(false)
    }
  }
  return (
    <>
      <PageHeader fixed />
      <Main className='space-y-5'>
        <div className='flex flex-wrap items-center justify-between gap-3'>
          <div>
            <h1 className='text-2xl font-semibold tracking-tight'>
              {activity ? '系统概览' : '工作台'}
            </h1>
            <p className='text-muted-foreground mt-1 text-sm'>
              欢迎回来{name ? '，' + name : ''}
            </p>
          </div>
          <div className='flex items-center gap-2'>
            {activity && (
              <Tabs value={period} onValueChange={(v) => setPeriod(Number(v))}>
                <TabsList aria-label='统计周期' className='bg-card border'>
                  <TabsTrigger
                    value={7}
                    className='data-active:bg-secondary data-active:text-primary'
                  >
                    近 7 天
                  </TabsTrigger>
                  <TabsTrigger
                    value={30}
                    className='data-active:bg-secondary data-active:text-primary'
                  >
                    近 30 天
                  </TabsTrigger>
                </TabsList>
              </Tabs>
            )}
            {(activity || login) && (
              <Button
                variant='outline'
                size='icon'
                aria-label='刷新仪表盘'
                disabled={refreshing}
                onClick={refresh}
              >
                <RefreshCw className={refreshing ? 'animate-spin' : ''} />
              </Button>
            )}
          </div>
        </div>
        <div className={cn('grid gap-5', activity && 'lg:grid-cols-3')}>
          {activity && <Overview period={period} />}
          {shortcuts.length > 0 && (
            <Shortcuts links={shortcuts} compact={activity} />
          )}
        </div>
        <div
          className={cn('grid gap-5', activity && login && 'lg:grid-cols-2')}
        >
          {activity && <RecentActivity />}
          {login && <RecentLogins />}
        </div>
        {!links.length && !activity && !login && (
          <Card className='items-start p-6 text-sm'>
            <p>当前账号还没有可用菜单，请联系管理员分配角色。</p>
            <Link to='/settings' className='text-primary'>
              个人设置
            </Link>
          </Card>
        )}
      </Main>
    </>
  )
}
