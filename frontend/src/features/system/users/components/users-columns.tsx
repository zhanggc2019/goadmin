import { type ColumnDef } from '@tanstack/react-table'
import { type User } from '@/types/user'
import { cn } from '@/lib/utils'
import { userSourceLabel } from '@/constants/user-source'
import { Avatar, AvatarImage, AvatarFallback } from '@/components/ui/avatar'
import { Badge } from '@/components/ui/badge'
import { Checkbox } from '@/components/ui/checkbox'
import { DataTableColumnHeader } from '@/components/data-table'
import { LongText } from '@/components/long-text'
import { DataTableRowActions } from './data-table-row-actions'

export const usersColumns: ColumnDef<User>[] = [
  {
    id: 'select',
    header: ({ table }) => (
      <Checkbox
        checked={
          table.getIsAllPageRowsSelected() ||
          (table.getIsSomePageRowsSelected() && 'indeterminate')
        }
        onCheckedChange={(value) => table.toggleAllPageRowsSelected(!!value)}
        aria-label='全选'
        className='translate-y-[2px]'
      />
    ),
    meta: {
      className: cn('sticky md:table-cell start-0 z-10 rounded-tl-[inherit]'),
    },
    cell: ({ row }) => (
      <Checkbox
        checked={row.getIsSelected()}
        onCheckedChange={(value) => row.toggleSelected(!!value)}
        aria-label='选择此行'
        className='translate-y-[2px]'
      />
    ),
    enableSorting: false,
    enableHiding: false,
  },
  {
    accessorKey: 'username',
    header: ({ column }) => (
      <DataTableColumnHeader column={column} title='用户名' />
    ),
    cell: ({ row }) => (
      <div className='flex items-center gap-2.5'>
        <Avatar className='size-8'>
          <AvatarImage src={row.original.avatar || undefined} alt='' />
          <AvatarFallback className='bg-secondary text-primary text-sm font-medium'>
            {row.original.username.slice(0, 1).toUpperCase()}
          </AvatarFallback>
        </Avatar>
        <LongText className='max-w-36 font-medium'>
          {row.getValue('username')}
        </LongText>
      </div>
    ),
    meta: {
      className: cn(
        'drop-shadow-[0_1px_2px_rgb(0_0_0_/_0.1)] dark:drop-shadow-[0_1px_2px_rgb(255_255_255_/_0.1)]',
        'sticky start-12 @4xl/content:table-cell @4xl/content:drop-shadow-none'
      ),
    },
    enableHiding: false,
  },
  {
    accessorKey: 'nickname',
    header: ({ column }) => (
      <DataTableColumnHeader column={column} title='昵称' />
    ),
    meta: { displayName: '昵称' },
    cell: ({ row }) => <div>{row.getValue('nickname') || '-'}</div>,
    enableSorting: false,
  },
  {
    accessorKey: 'email',
    header: ({ column }) => (
      <DataTableColumnHeader column={column} title='邮箱' />
    ),
    meta: { displayName: '邮箱' },
    cell: ({ row }) => (
      <div className='w-fit text-nowrap'>{row.getValue('email')}</div>
    ),
  },
  {
    accessorKey: 'source',
    header: ({ column }) => (
      <DataTableColumnHeader column={column} title='来源' />
    ),
    meta: { displayName: '来源' },
    cell: ({ row }) => (
      <Badge variant='outline' className='text-xs'>
        {userSourceLabel(row.getValue('source') as string | undefined)}
      </Badge>
    ),
    enableSorting: false,
  },
  {
    accessorKey: 'phone',
    header: ({ column }) => (
      <DataTableColumnHeader column={column} title='手机号码' />
    ),
    meta: { displayName: '手机号码' },
    cell: ({ row }) => <div>{row.getValue('phone') || '-'}</div>,
    enableSorting: false,
  },
  {
    accessorKey: 'roles',
    header: ({ column }) => (
      <DataTableColumnHeader column={column} title='角色' />
    ),
    meta: { displayName: '角色' },
    cell: ({ row }) => {
      const roles = row.getValue('roles') as string[] | undefined
      if (!roles || roles.length === 0) {
        return <div className='text-muted-foreground'>-</div>
      }
      return (
        <div className='flex flex-wrap gap-1'>
          {roles.map((role, index) => (
            <Badge key={index} variant='secondary' className='text-xs'>
              {role}
            </Badge>
          ))}
        </div>
      )
    },
    enableSorting: false,
  },
  {
    accessorKey: 'department_name',
    header: ({ column }) => (
      <DataTableColumnHeader column={column} title='部门' />
    ),
    meta: { displayName: '部门' },
    cell: ({ row }) => {
      const deptName = row.getValue('department_name') as string | undefined
      return deptName ? (
        <Badge variant='outline' className='text-xs'>
          {deptName}
        </Badge>
      ) : (
        <span className='text-muted-foreground'>-</span>
      )
    },
    enableSorting: false,
  },
  {
    accessorKey: 'status',
    header: ({ column }) => (
      <DataTableColumnHeader column={column} title='状态' />
    ),
    cell: ({ row }) => {
      const status = row.getValue('status') as string
      const getStatusColor = (status: string) => {
        switch (status) {
          case 'active':
            return 'bg-emerald-500/10 text-emerald-700 dark:text-emerald-400 border-emerald-500/15'
          case 'inactive':
            return 'bg-muted text-muted-foreground'
          case 'invited':
            return 'bg-secondary text-primary'
          case 'suspended':
            return 'bg-destructive/10 text-destructive'
          default:
            return 'bg-muted text-muted-foreground'
        }
      }
      return (
        <div className='flex space-x-2'>
          <Badge
            variant='outline'
            className={cn('capitalize', getStatusColor(status))}
          >
            {{
              active: '正常',
              inactive: '停用',
              invited: '已邀请',
              suspended: '已暂停',
            }[status] ?? status}
          </Badge>
        </div>
      )
    },
    filterFn: (row, id, value) => {
      return value.includes(row.getValue(id))
    },
    enableHiding: false,
    enableSorting: false,
  },
  {
    id: 'actions',
    cell: DataTableRowActions,
  },
]
