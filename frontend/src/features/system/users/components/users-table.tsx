import { useEffect, useState } from 'react'
import {
  flexRender,
  getCoreRowModel,
  getFacetedRowModel,
  getFacetedUniqueValues,
  getFilteredRowModel,
  getPaginationRowModel,
  getSortedRowModel,
  type SortingState,
  type Table as UserTable,
  useReactTable,
  type VisibilityState,
} from '@tanstack/react-table'
import { type User } from '@/types/user'
import { ChevronDown } from 'lucide-react'
import { cn } from '@/lib/utils'
import { useIsMobile } from '@/hooks/use-mobile'
import { type NavigateFn, useTableUrlState } from '@/hooks/use-table-url-state'
import {
  Collapsible,
  CollapsibleTrigger,
  CollapsibleContent,
} from '@/components/ui/collapsible'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { DataTablePagination, DataTableToolbar } from '@/components/data-table'
import { DataTableBulkActions } from './data-table-bulk-actions'
import { usersColumns as columns } from './users-columns'

type DataTableProps = {
  data: User[]
  search: Record<string, unknown>
  navigate: NavigateFn
  totalCount?: number
}

export function UsersTable({
  data,
  search,
  navigate,
  totalCount = 0,
}: DataTableProps) {
  const [rowSelection, setRowSelection] = useState({})
  const [columnVisibility, setColumnVisibility] = useState<VisibilityState>({})
  const [sorting, setSorting] = useState<SortingState>([])

  const isMobile = useIsMobile()

  const {
    columnFilters,
    onColumnFiltersChange,
    pagination,
    onPaginationChange,
    ensurePageInRange,
  } = useTableUrlState({
    search,
    navigate,
    pagination: { defaultPage: 1, defaultPageSize: 10 },
    globalFilter: { enabled: false },
    columnFilters: [
      // username per-column text filter
      { columnId: 'username', searchKey: 'username', type: 'string' },
      { columnId: 'status', searchKey: 'status', type: 'array' },
    ],
  })

  const table = useReactTable({
    data,
    getRowId: (row) => row.id,
    columns,
    state: {
      sorting,
      pagination,
      rowSelection,
      columnFilters,
      columnVisibility,
    },
    enableRowSelection: true,
    manualPagination: true,
    manualFiltering: true,
    pageCount: Math.ceil(totalCount / (pagination.pageSize || 10)),
    onPaginationChange,
    onColumnFiltersChange,
    onRowSelectionChange: setRowSelection,
    onSortingChange: setSorting,
    onColumnVisibilityChange: setColumnVisibility,
    getPaginationRowModel: getPaginationRowModel(),
    getCoreRowModel: getCoreRowModel(),
    getFilteredRowModel: getFilteredRowModel(),
    getSortedRowModel: getSortedRowModel(),
    getFacetedRowModel: getFacetedRowModel(),
    getFacetedUniqueValues: getFacetedUniqueValues(),
  })

  useEffect(() => {
    ensurePageInRange(table.getPageCount())
  }, [table, ensurePageInRange])

  return (
    <div
      className={cn(
        'max-sm:has-[div[role="toolbar"]]:mb-16',
        'flex flex-1 flex-col gap-4'
      )}
    >
      <DataTableToolbar
        table={table}
        searchPlaceholder='筛选用户...'
        searchKey='username'
        filters={[
          {
            columnId: 'status',
            title: '状态',
            options: [
              { label: '激活', value: 'active' },
              { label: '停用', value: 'inactive' },
              { label: '已邀请', value: 'invited' },
              { label: '暂停', value: 'suspended' },
            ],
          },
        ]}
      />
      <div className='bg-card overflow-hidden rounded-lg border'>
        {isMobile && table.getRowModel().rows.length ? (
          <MobileUsers table={table} />
        ) : (
          <Table>
            <TableHeader>
              {table.getHeaderGroups().map((headerGroup) => (
                <TableRow key={headerGroup.id} className='group/row'>
                  {headerGroup.headers.map((header) => {
                    return (
                      <TableHead
                        key={header.id}
                        colSpan={header.colSpan}
                        className={cn(
                          'bg-muted group-hover/row:bg-muted group-data-[state=selected]/row:bg-muted',
                          header.column.columnDef.meta?.className ?? ''
                        )}
                      >
                        {header.isPlaceholder
                          ? null
                          : flexRender(
                              header.column.columnDef.header,
                              header.getContext()
                            )}
                      </TableHead>
                    )
                  })}
                </TableRow>
              ))}
            </TableHeader>
            <TableBody>
              {table.getRowModel().rows?.length ? (
                table.getRowModel().rows.map((row) => (
                  <TableRow
                    key={row.id}
                    data-state={row.getIsSelected() && 'selected'}
                    className='group/row'
                  >
                    {row.getVisibleCells().map((cell) => (
                      <TableCell
                        key={cell.id}
                        className={cn(
                          'bg-card group-hover/row:bg-muted group-data-[state=selected]/row:bg-muted',
                          cell.column.columnDef.meta?.className ?? ''
                        )}
                      >
                        {flexRender(
                          cell.column.columnDef.cell,
                          cell.getContext()
                        )}
                      </TableCell>
                    ))}
                  </TableRow>
                ))
              ) : (
                <TableRow>
                  <TableCell
                    colSpan={columns.length}
                    className='h-24 text-center'
                  >
                    没有结果。
                  </TableCell>
                </TableRow>
              )}
            </TableBody>
          </Table>
        )}
      </div>
      <DataTablePagination table={table} className='mt-auto' />
      <DataTableBulkActions table={table} />
    </div>
  )
}

function MobileUsers({ table }: { table: UserTable<User> }) {
  return (
    <div className='divide-y text-sm'>
      <div className='bg-muted text-muted-foreground flex items-center gap-5 px-3 py-1.5'>
        {table
          .getFlatHeaders()
          .filter(
            (header) => header.id === 'select' || header.column.getCanSort()
          )
          .map((header) => (
            <div key={header.id}>
              {flexRender(header.column.columnDef.header, header.getContext())}
            </div>
          ))}
      </div>
      {table.getRowModel().rows.map((row) => {
        const cells = row.getVisibleCells()
        function renderCell(id: string) {
          const cell = cells.find((c) => c.column.id === id)
          return (
            cell && flexRender(cell.column.columnDef.cell, cell.getContext())
          )
        }
        const user = row.original
        return (
          <Collapsible
            key={row.id}
            className={cn(row.getIsSelected() && 'bg-muted')}
          >
            <div className='flex items-center gap-3 px-3 py-2'>
              {renderCell('select')}
              <CollapsibleTrigger className='group flex min-w-0 flex-1 items-center gap-2 py-1 text-start'>
                <span className='min-w-0 flex-1'>
                  <span className='block truncate font-medium'>
                    {user.username}
                  </span>
                  {table.getColumn('email')?.getIsVisible() && (
                    <span className='text-muted-foreground block truncate text-xs'>
                      {user.email}
                    </span>
                  )}
                </span>
                <ChevronDown className='text-muted-foreground size-4 shrink-0 transition-transform group-aria-expanded:rotate-180' />
              </CollapsibleTrigger>
              {renderCell('status')}
              {renderCell('actions')}
            </div>
            <CollapsibleContent className='CollapsibleContent'>
              <dl className='grid grid-cols-[auto_minmax(0,1fr)] gap-x-5 gap-y-2 px-10 pt-1 pb-4 text-sm'>
                <div className='col-span-full grid grid-cols-subgrid'>
                  <dt className='text-muted-foreground'>用户名</dt>
                  <dd className='break-all'>{user.username}</dd>
                </div>
                {cells
                  .filter((cell) => cell.column.columnDef.meta?.displayName)
                  .map((cell) => (
                    <div
                      className='col-span-full grid grid-cols-subgrid'
                      key={cell.id}
                    >
                      <dt className='text-muted-foreground'>
                        {cell.column.columnDef.meta?.displayName}
                      </dt>
                      <dd className='min-w-0 break-all [&_*]:whitespace-normal'>
                        {flexRender(
                          cell.column.columnDef.cell,
                          cell.getContext()
                        )}
                      </dd>
                    </div>
                  ))}
              </dl>
            </CollapsibleContent>
          </Collapsible>
        )
      })}
    </div>
  )
}
