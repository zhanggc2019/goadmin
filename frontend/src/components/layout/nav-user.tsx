import { Link } from '@tanstack/react-router'
import { BadgeCheck, EllipsisVertical, LogOut } from 'lucide-react'
import { useAuthStore } from '@/stores/auth-store'
import useDialogState from '@/hooks/use-dialog-state'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLinkItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import {
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  useSidebar,
} from '@/components/ui/sidebar'
import { SignOutDialog } from '@/components/sign-out-dialog'

type NavUserProps = {
  user?: {
    name: string
    email: string
    avatar: string
  }
}

export function NavUser({ user: propUser }: NavUserProps) {
  const { isMobile } = useSidebar()
  const [open, setOpen] = useDialogState()
  const { auth } = useAuthStore()

  const user = auth.profile
    ? {
        name: auth.profile.username,
        email: auth.profile.email,
        avatar: auth.profile.avatar || '',
      }
    : auth.user
      ? {
          name: auth.user.accountNo || 'Admin',
          email: auth.user.email,
          avatar: '',
        }
      : propUser

  return (
    <>
      <SidebarMenu>
        <SidebarMenuItem>
          <DropdownMenu>
            <DropdownMenuTrigger
              render={
                <SidebarMenuButton
                  size='lg'
                  className='data-popup-open:bg-sidebar-accent data-popup-open:text-sidebar-accent-foreground group-data-[collapsible=icon]:mx-auto group-data-[collapsible=icon]:p-0!'
                >
                  <Avatar className='size-8'>
                    <AvatarImage
                      src={user?.avatar || undefined}
                      alt={user?.name}
                    />
                    <AvatarFallback className='bg-secondary text-sm font-medium'>
                      {user?.name ? user.name.charAt(0).toUpperCase() : 'A'}
                    </AvatarFallback>
                  </Avatar>
                  <div className='grid flex-1 text-start text-sm leading-tight'>
                    <span className='truncate font-medium'>{user?.name}</span>
                    <span className='text-muted-foreground truncate text-xs'>
                      {user?.email}
                    </span>
                  </div>
                  <EllipsisVertical className='ms-auto size-4' />
                </SidebarMenuButton>
              }
            />
            <DropdownMenuContent
              className='w-(--anchor-width) min-w-56 rounded-lg'
              side={isMobile ? 'bottom' : 'right'}
              align='end'
              sideOffset={4}
            >
              <DropdownMenuLabel className='p-0 font-normal'>
                <div className='flex items-center gap-2 px-1 py-1.5 text-start text-sm'>
                  <Avatar className='size-8'>
                    <AvatarImage
                      src={user?.avatar || undefined}
                      alt={user?.name}
                    />
                    <AvatarFallback className='bg-secondary text-sm font-medium'>
                      {user?.name ? user.name.charAt(0).toUpperCase() : 'A'}
                    </AvatarFallback>
                  </Avatar>
                  <div className='grid flex-1 text-start text-sm leading-tight'>
                    <span className='truncate font-medium'>{user?.name}</span>
                    <span className='text-muted-foreground truncate text-xs'>
                      {user?.email}
                    </span>
                  </div>
                </div>
              </DropdownMenuLabel>
              <DropdownMenuSeparator />
              <DropdownMenuGroup>
                <DropdownMenuLinkItem
                  render={
                    <Link to='/settings/account'>
                      <BadgeCheck />
                      账户设置
                    </Link>
                  }
                />
              </DropdownMenuGroup>
              <DropdownMenuSeparator />
              <DropdownMenuItem onClick={() => setOpen(true)}>
                <LogOut />
                登出
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </SidebarMenuItem>
      </SidebarMenu>

      <SignOutDialog open={!!open} onOpenChange={setOpen} />
    </>
  )
}
