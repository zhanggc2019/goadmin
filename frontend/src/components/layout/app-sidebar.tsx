import { Link, useLocation } from '@tanstack/react-router'
import { Settings2 } from 'lucide-react'
import { useLayout } from '@/context/layout-provider'
import { useSidebarData } from '@/hooks/use-sidebar-data'
import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarHeader,
  SidebarRail,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  useSidebar,
} from '@/components/ui/sidebar'
import { TeamSwitcher } from '@/components/layout/team-switcher'
import { NavGroup } from './nav-group'
import { NavUser } from './nav-user'

export function AppSidebar({ ...props }: React.ComponentProps<typeof Sidebar>) {
  const { collapsible, variant } = useLayout()
  const { setOpenMobile } = useSidebar()
  const settings = useLocation({
    select: (l) => l.pathname.startsWith('/settings'),
  })
  const { sidebarData } = useSidebarData()

  return (
    <Sidebar {...props} collapsible={collapsible} variant={variant}>
      <SidebarHeader className='h-13'>
        <TeamSwitcher />
      </SidebarHeader>
      <SidebarContent className='gap-1 p-2'>
        {sidebarData.navGroups.map((props) => (
          <NavGroup key={props.title} {...props} />
        ))}
      </SidebarContent>
      <SidebarFooter>
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton
              asChild
              tooltip='个人设置'
              isActive={settings}
              className='h-9 group-data-[collapsible=icon]:mx-auto'
            >
              <Link to='/settings' onClick={() => setOpenMobile(false)}>
                <Settings2 />
                <span>个人设置</span>
              </Link>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
        <NavUser user={sidebarData.user} />
      </SidebarFooter>
      <SidebarRail />
    </Sidebar>
  )
}
