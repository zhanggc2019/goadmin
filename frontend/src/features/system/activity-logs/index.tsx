import { useEffect } from 'react'
import { addDays, format } from 'date-fns'
import { getRouteApi } from '@tanstack/react-router'
import {
  flexRender,
  getCoreRowModel,
  useReactTable,
} from '@tanstack/react-table'
import type { ActivityLog } from '@/types/activity-log'
import { RefreshCw, Search, ShieldCheck } from 'lucide-react'
import { useIsMobile } from '@/hooks/use-mobile'
import { useTableUrlState } from '@/hooks/use-table-url-state'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import {
  Table,
  TableHeader,
  TableBody,
  TableRow,
  TableHead,
  TableCell,
} from '@/components/ui/table'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { DataTablePagination } from '@/components/data-table'
import { Main } from '@/components/layout/main'
import { PageHeader } from '@/components/layout/page-header'
import { PageHeading } from '@/components/layout/page-heading'
import { columns } from './columns'
import { Details } from './details'
import { eventLabel, resultLabel } from './labels'
import { useActivity } from './use-activity'

const route = getRouteApi('/_authenticated/system/activity-logs')
const results = {
  all: '全部结果',
  success: '成功',
  failed: '失败（含拒绝）',
  denied: '访问被拒绝',
}
const methods = {
  all: '全部方法',
  GET: 'GET',
  POST: 'POST',
  PUT: 'PUT',
  PATCH: 'PATCH',
  DELETE: 'DELETE',
}
const empty: ActivityLog[] = []

export function ActivityLogs() {
  const isMobile = useIsMobile()
  const search = route.useSearch()
  const navigate = route.useNavigate()
  const { pagination, onPaginationChange, ensurePageInRange } =
    useTableUrlState({
      search,
      navigate: (opts) => void navigate(opts),
      globalFilter: { enabled: false },
    })
  const query = useActivity({
    page: pagination.pageIndex + 1,
    page_size: pagination.pageSize,
    keyword: search.keyword,
    method: search.method,
    result: search.result,
    audit: search.audit,
    start_time: search.start
      ? new Date(search.start + 'T00:00:00').toISOString()
      : undefined,
    end_time: search.end
      ? addDays(new Date(search.end + 'T00:00:00'), 1).toISOString()
      : undefined,
  })
  const pageCount = query.data?.total_pages
  useEffect(() => {
    if (pageCount !== undefined) ensurePageInRange(pageCount)
  }, [pageCount, ensurePageInRange])
  const table = useReactTable({
    columns,
    data: query.data?.list ?? empty,
    getCoreRowModel: getCoreRowModel(),
    manualPagination: true,
    pageCount: pageCount ?? 0,
    state: { pagination },
    onPaginationChange,
  })
  function update(changes: typeof search) {
    void navigate({ search: { ...search, ...changes, page: 1 } })
  }
  return (
    <>
      <PageHeader fixed />
      <Main className='flex flex-1 flex-col gap-5 lg:gap-6'>
        <PageHeading
          title='操作与审计'
          description='查看写操作、异常请求和 MCP 调用。切换到审计事件，可筛选权限变更、删除和访问拒绝等记录。'
        >
          <Button
            variant='outline'
            disabled={query.isFetching}
            onClick={() => void query.refetch()}
          >
            <RefreshCw className={query.isFetching ? 'animate-spin' : ''} />
            刷新
          </Button>
        </PageHeading>
        <section className='space-y-4'>
          <div className='flex flex-wrap items-center justify-between gap-3'>
            <Tabs
              value={search.audit ? 'audit' : 'all'}
              onValueChange={(v) =>
                update({ audit: v === 'audit' || undefined })
              }
            >
              <TabsList aria-label='日志类型'>
                <TabsTrigger value='all'>全部操作</TabsTrigger>
                <TabsTrigger value='audit'>
                  <ShieldCheck />
                  审计事件
                </TabsTrigger>
              </TabsList>
            </Tabs>
            <span aria-live='polite' className='text-muted-foreground text-sm'>
              {query.data && '共 ' + query.data.total + ' 条记录'}
            </span>
          </div>
          <form
            key={JSON.stringify(search)}
            className='flex flex-wrap items-center gap-2'
            onSubmit={(e) => {
              e.preventDefault()
              const data = Object.fromEntries(new FormData(e.currentTarget))
              update({
                keyword: String(data.keyword).trim() || undefined,
                start: String(data.start) || undefined,
                end: String(data.end) || undefined,
                method:
                  data.method === 'all'
                    ? undefined
                    : (data.method as typeof search.method),
                result:
                  data.result === 'all'
                    ? undefined
                    : (data.result as typeof search.result),
              })
            }}
          >
            <Input
              type='search'
              name='keyword'
              aria-label='搜索日志'
              defaultValue={search.keyword}
              maxLength={100}
              placeholder='操作人、IP、路由或 ID'
              className='basis-full sm:min-w-48 sm:flex-1 md:max-w-xs'
            />
            {(
              [
                ['result', results],
                ['method', methods],
              ] as const
            ).map(([key, items]) => (
              <Select
                key={key}
                name={key}
                items={items}
                defaultValue={search[key] ?? 'all'}
              >
                <SelectTrigger className='max-sm:flex-1' aria-label={items.all}>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {Object.entries(items).map(([value, label]) => (
                    <SelectItem key={value} value={value}>
                      {label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            ))}
            <div className='text-muted-foreground flex max-w-full items-center gap-1 text-sm max-sm:w-full max-sm:[&_input]:flex-1'>
              <Input
                type='date'
                aria-label='开始日期'
                className='w-36 min-w-0 px-2'
                name='start'
                defaultValue={search.start}
                onChange={(e) => {
                  const end = e.currentTarget.form?.elements.namedItem('end')
                  if (end instanceof HTMLInputElement)
                    end.min = e.currentTarget.value
                }}
              />
              至
              <Input
                type='date'
                aria-label='结束日期'
                className='w-36 min-w-0 px-2'
                name='end'
                defaultValue={search.end}
                min={search.start}
              />
            </div>
            <Button type='submit'>
              <Search />
              查询
            </Button>
            <Button
              variant='ghost'
              type='reset'
              onClick={() => void navigate({ search: {} })}
            >
              重置
            </Button>
          </form>
          <div className='bg-card overflow-hidden rounded-lg border'>
            {isMobile && query.data?.list.length ? (
              <ul className='divide-y'>
                {query.data.list.map((event) => (
                  <li key={event.id} className='space-y-2 p-4 text-sm'>
                    <div className='flex items-center justify-between gap-3'>
                      <span className='truncate font-medium'>
                        {eventLabel(event)}
                      </span>
                      <span
                        className={
                          event.status >= 400
                            ? 'text-destructive'
                            : 'text-emerald-600'
                        }
                      >
                        {resultLabel(event.status)} · {event.status}
                      </span>
                    </div>
                    <div className='text-muted-foreground flex items-center justify-between text-xs'>
                      <div className='min-w-0 space-y-1'>
                        <p className='truncate'>
                          {event.actor_name || '未认证'} · {event.ip}
                        </p>
                        <p>
                          {format(
                            new Date(event.occurred_at),
                            'yyyy-MM-dd HH:mm:ss'
                          )}
                          {event.audit ? ' · 审计' : ''}
                          {event.source === 'mcp' ? ' · MCP' : ''}
                        </p>
                      </div>
                      <Details event={event} />
                    </div>
                  </li>
                ))}
              </ul>
            ) : (
              <Table>
                <TableHeader>
                  {table.getHeaderGroups().map((group) => (
                    <TableRow key={group.id}>
                      {group.headers.map((h) => (
                        <TableHead key={h.id}>
                          {flexRender(
                            h.column.columnDef.header,
                            h.getContext()
                          )}
                        </TableHead>
                      ))}
                    </TableRow>
                  ))}
                </TableHeader>
                <TableBody>
                  {table.getRowModel().rows.map((row) => (
                    <TableRow key={row.original.id}>
                      {row.getVisibleCells().map((cell) => (
                        <TableCell key={cell.id}>
                          {flexRender(
                            cell.column.columnDef.cell,
                            cell.getContext()
                          )}
                        </TableCell>
                      ))}
                    </TableRow>
                  ))}
                  {!query.data?.list.length && (
                    <TableRow>
                      <TableCell
                        colSpan={columns.length}
                        className='text-muted-foreground h-44 text-center'
                      >
                        {query.isLoading
                          ? '正在加载记录…'
                          : query.isError
                            ? '加载失败，请刷新重试'
                            : '暂无匹配的操作记录'}
                      </TableCell>
                    </TableRow>
                  )}
                </TableBody>
              </Table>
            )}
          </div>
          <DataTablePagination table={table} />
        </section>
      </Main>
    </>
  )
}
