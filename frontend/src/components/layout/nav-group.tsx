import { createElement } from 'react'
import { Link, useLocation } from '@tanstack/react-router'
import { type NavGroup as Group } from '@/types/layout'
import { ChevronRight, ExternalLink, Layers } from 'lucide-react'
import { getIconByName } from '@/lib/icons'
import { navigationLinks } from '@/lib/navigation'
import { Badge } from '@/components/ui/badge'
import {
  Collapsible,
  CollapsibleTrigger,
  CollapsibleContent,
} from '@/components/ui/collapsible'
import {
  DropdownMenu,
  DropdownMenuTrigger,
  DropdownMenuContent,
  DropdownMenuLinkItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
} from '@/components/ui/dropdown-menu'
import {
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  useSidebar,
} from '@/components/ui/sidebar'

function NavEntry({ item, depth = 0 }: { item: Group; depth?: number }) {
  const { state, isMobile, setOpenMobile } = useSidebar()
  const path = useLocation({ select: (location) => location.pathname })
  const collapsed = state === 'collapsed' && !isMobile
  const Icon = getIconByName(item.icon ?? '') ?? Layers
  const label = (
    <>
      {createElement(Icon, { className: 'size-4' })}
      <span className='truncate'>{item.title}</span>
      {item.badge && <Badge variant='secondary'>{item.badge}</Badge>}
      {item.is_frame && <ExternalLink className='ms-auto size-3' />}
    </>
  )
  const style = 'h-9 gap-2.5 group-data-[collapsible=icon]:mx-auto'
  if (!item.items?.length) {
    if (!item.url) return null
    const url = String(item.url)
    return (
      <SidebarMenuButton
        asChild
        isActive={path === url}
        tooltip={collapsed ? item.title : undefined}
        className={style}
      >
        {item.is_frame ? (
          <a
            href={url}
            target='_blank'
            rel='noopener noreferrer'
            onClick={() => setOpenMobile(false)}
          >
            {label}
          </a>
        ) : (
          <Link to={url} onClick={() => setOpenMobile(false)}>
            {label}
          </Link>
        )}
      </SidebarMenuButton>
    )
  }
  const links = navigationLinks(item.items)
  const active = links.some((link) => link.url === path)
  if (collapsed)
    return (
      <DropdownMenu>
        <DropdownMenuTrigger
          render={
            <SidebarMenuButton
              aria-label={item.title}
              isActive={active}
              className={style}
            >
              {createElement(Icon)}
            </SidebarMenuButton>
          }
        />
        <DropdownMenuContent side='right' align='start' className='min-w-48'>
          <DropdownMenuLabel>{item.title}</DropdownMenuLabel>
          <DropdownMenuSeparator />
          {links.map((link) => (
            <DropdownMenuLinkItem
              key={link.url}
              className={path === link.url ? 'bg-secondary text-primary' : ''}
              render={
                link.external ? (
                  <a
                    href={link.url}
                    target='_blank'
                    rel='noopener noreferrer'
                  />
                ) : (
                  <Link to={link.url} />
                )
              }
            >
              {[...link.parents, link.title].join(' / ')}
              {link.external && <ExternalLink />}
            </DropdownMenuLinkItem>
          ))}
        </DropdownMenuContent>
      </DropdownMenu>
    )
  return (
    <Collapsible defaultOpen={active || depth === 0}>
      <CollapsibleTrigger
        render={
          <SidebarMenuButton
            className={
              style +
              ' group/folder font-medium' +
              (depth === 0 ? ' text-muted-foreground mt-3 text-xs' : '')
            }
          >
            {depth === 0 ? (
              <span className='truncate'>{item.title}</span>
            ) : (
              label
            )}
            <ChevronRight className='ms-auto transition-transform group-aria-expanded/folder:rotate-90' />
          </SidebarMenuButton>
        }
      />
      <CollapsibleContent className='CollapsibleContent'>
        <SidebarMenu className={depth === 0 ? 'mt-1' : 'mt-1 border-s ps-3'}>
          {item.items.map((child) => (
            <SidebarMenuItem key={child.title}>
              <NavEntry item={child} depth={depth + 1} />
            </SidebarMenuItem>
          ))}
        </SidebarMenu>
      </CollapsibleContent>
    </Collapsible>
  )
}

export function NavGroup(group: Group) {
  return (
    <SidebarMenu>
      <SidebarMenuItem>
        <NavEntry item={group} />
      </SidebarMenuItem>
    </SidebarMenu>
  )
}
