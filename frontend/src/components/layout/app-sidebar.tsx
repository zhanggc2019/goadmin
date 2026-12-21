import { useLayout } from '@/context/layout-provider'
import { useSidebarData } from '@/hooks/use-sidebar-data'
import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarHeader,
  SidebarRail,
} from '@/components/ui/sidebar'
import { TeamSwitcher } from '@/components/layout/team-switcher'
import { NavGroup } from './nav-group'
import { NavUser } from './nav-user'

export function AppSidebar({ ...props }: React.ComponentProps<typeof Sidebar>) {
  const { collapsible, variant } = useLayout()
  const { sidebarData } = useSidebarData()

  return (
    <Sidebar {...props} collapsible={collapsible} variant={variant}>
      <SidebarHeader className='h-16 border-b'>
        <TeamSwitcher />
      </SidebarHeader>
      <SidebarContent className='gap-1 p-3 group-data-[collapsible=icon]:px-2'>
        {sidebarData.navGroups.map((props) => (
          <NavGroup key={props.title} {...props} />
        ))}
      </SidebarContent>
      <SidebarFooter className='border-t'>
        <NavUser user={sidebarData.user} />
      </SidebarFooter>
      <SidebarRail />
    </Sidebar>
  )
}
