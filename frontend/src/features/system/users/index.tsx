import { getRouteApi } from '@tanstack/react-router'
import type { NavigateFn } from '@/hooks/use-table-url-state'
import { Skeleton } from '@/components/ui/skeleton'
import { Main } from '@/components/layout/main'
import { PageHeader } from '@/components/layout/page-header'
import { PageHeading } from '@/components/layout/page-heading'
import { UsersDialogs } from './components/users-dialogs'
import { UsersPrimaryButtons } from './components/users-primary-buttons'
import { UsersProvider } from './components/users-provider'
import { UsersTable } from './components/users-table'
import { useUsers } from './hooks/use-users'

const route = getRouteApi('/_authenticated/system/user')

export function Users() {
  const search = route.useSearch()
  const navigate = route.useNavigate()

  const queryParams = {
    page: search.page || 1,
    page_size: search.pageSize || 10,
    keyword: search.username || undefined,
    status: search.status
      ? Array.isArray(search.status)
        ? search.status.join(',')
        : search.status
      : undefined,
  }

  const { data: usersData, isLoading, error } = useUsers(queryParams)

  const navigateWrapper: NavigateFn = ({ search: searchUpdate, replace }) => {
    navigate({ search: searchUpdate, replace })
  }

  return (
    <UsersProvider>
      <PageHeader fixed />

      <Main className='flex flex-1 flex-col gap-5 lg:gap-6'>
        <PageHeading
          title='用户管理'
          description='管理用户账号、状态和角色分配。'
        >
          <UsersPrimaryButtons />
        </PageHeading>
        {isLoading ? (
          <div className='space-y-4'>
            <div className='flex items-center justify-between'>
              <Skeleton className='h-8 w-48' />
              <Skeleton className='h-10 w-32' />
            </div>
            <div className='space-y-2'>
              {Array.from({ length: 5 }).map((_, i) => (
                <Skeleton key={i} className='h-16 w-full' />
              ))}
            </div>
          </div>
        ) : error ? (
          <div className='text-muted-foreground flex h-32 items-center justify-center'>
            加载用户数据失败，请重试
          </div>
        ) : (
          <UsersTable
            data={usersData?.list || []}
            search={search}
            navigate={navigateWrapper}
            totalCount={usersData?.total || 0}
          />
        )}
      </Main>

      <UsersDialogs />
    </UsersProvider>
  )
}
