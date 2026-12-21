import { useState } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import { ArrowRight, ArrowUpRight, Layers, RefreshCw } from 'lucide-react'
import { useAuthStore } from '@/stores/auth-store'
import { getIconByName } from '@/lib/icons'
import { menuService } from '@/lib/menu-service'
import { navigationLinks } from '@/lib/navigation'
import { cn } from '@/lib/utils'
import { Button, buttonVariants } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { Main } from '@/components/layout/main'
import { PageHeader } from '@/components/layout/page-header'
import { Overview } from './components/overview'
import { RecentActivity, RecentLogins } from './components/recent-events'

function Shortcuts({ links }: { links: ReturnType<typeof navigationLinks> }) {
  return (
    <section className='space-y-3'>
      <h2 className='font-semibold'>快捷入口</h2>
      <div className='grid grid-cols-2 gap-3 @lg/main:grid-cols-3 @5xl/main:grid-cols-6'>
        {links.map((link) => {
          const Icon = getIconByName(link.icon ?? '') ?? Layers
          const body = (
            <>
              <Icon
                className='text-muted-foreground size-4 shrink-0'
                strokeWidth={1.7}
              />
              <span className='max-w-full truncate'>{link.title}</span>
              {link.external && (
                <ArrowUpRight className='ms-auto size-3 shrink-0' />
              )}
            </>
          )
          const style =
            'flex min-w-0 items-center gap-2 rounded-lg border bg-card p-3 text-sm font-medium hover:bg-muted transition-colors'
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
    </section>
  )
}

export function Dashboard() {
  const [tab, setTab] = useState('activity')
  const client = useQueryClient()
  const [refreshing, setRefreshing] = useState(false)
  const name = useAuthStore((state) => state.auth.profile?.username)
  const links = navigationLinks(menuService.getCachedMenuData() ?? []).filter(
    (link) => link.url !== '/'
  )
  const activity = menuService.isPathAllowed('/system/activity-logs')
  const login = menuService.isPathAllowed('/system/login-logs')
  const showActivity = activity && (!login || tab === 'activity')
  const shortcuts = links.filter(
    (link) =>
      link.url !== '/system/activity-logs' && link.url !== '/system/login-logs'
  )
  async function refresh() {
    setRefreshing(true)
    try {
      await client.invalidateQueries({
        refetchType: 'active',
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
      <Main className='space-y-4 lg:space-y-6'>
        <h1
          className={cn(
            'text-2xl font-semibold tracking-tight',
            activity && 'sr-only'
          )}
        >
          {activity ? '系统概览' : '欢迎回来' + (name ? '，' + name : '')}
        </h1>
        {activity && <Overview />}
        {(activity || login) && (
          <Tabs
            value={showActivity ? 'activity' : 'login'}
            onValueChange={(v) => setTab(String(v))}
            className='gap-4'
          >
            <div className='flex flex-wrap items-center justify-between gap-2'>
              <TabsList aria-label='最近记录'>
                {activity && (
                  <TabsTrigger value='activity'>最近操作</TabsTrigger>
                )}
                {login && <TabsTrigger value='login'>最近登录</TabsTrigger>}
              </TabsList>
              <div className='flex items-center gap-2'>
                <Button
                  variant='outline'
                  size='icon'
                  className='size-8'
                  aria-label='刷新仪表盘'
                  title='刷新仪表盘'
                  disabled={refreshing}
                  onClick={refresh}
                >
                  <RefreshCw className={refreshing ? 'animate-spin' : ''} />
                </Button>
                <Link
                  className={buttonVariants({ variant: 'outline', size: 'sm' })}
                  to={
                    showActivity
                      ? '/system/activity-logs'
                      : '/system/login-logs'
                  }
                >
                  查看全部 <ArrowRight className='hidden sm:block' />
                </Link>
              </div>
            </div>
            {activity && (
              <TabsContent value='activity'>
                <RecentActivity />
              </TabsContent>
            )}
            {login && (
              <TabsContent value='login'>
                <RecentLogins />
              </TabsContent>
            )}
          </Tabs>
        )}
        {shortcuts.length > 0 && <Shortcuts links={shortcuts} />}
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
