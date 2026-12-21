import { useLocation } from '@tanstack/react-router'
import { ChevronRight } from 'lucide-react'
import { menuService } from '@/lib/menu-service'
import { navigationLinks } from '@/lib/navigation'
import { cn } from '@/lib/utils'
import { Separator } from '@/components/ui/separator'
import { SidebarTrigger } from '@/components/ui/sidebar'

type HeaderProps = React.ComponentProps<'header'> & { fixed?: boolean }

export function Header({ className, fixed, children, ...props }: HeaderProps) {
  const path = useLocation({ select: (l) => l.pathname })
  const current = navigationLinks(menuService.getCachedMenuData() ?? []).find(
    (link) => link.url === path
  )
  return (
    <header
      className={cn(
        'bg-background/95 z-30 flex h-13 shrink-0 items-center gap-2 rounded-t-[inherit] border-b px-4 backdrop-blur lg:px-6',
        fixed && 'header-fixed peer/header sticky top-0',
        className
      )}
      {...props}
    >
      <SidebarTrigger className='-ms-1' />
      <Separator orientation='vertical' className='mx-1 h-4 self-center' />
      {current && (
        <div className='flex min-w-0 items-center gap-2 text-sm'>
          {current.parents.map((title, i) => (
            <span
              key={i}
              className='text-muted-foreground hidden min-w-0 items-center gap-2 md:flex'
            >
              <span className='truncate'>{title}</span>
              <ChevronRight className='size-3.5' />
            </span>
          ))}
          <span className='truncate font-medium'>{current.title}</span>
        </div>
      )}
      {!current && path.startsWith('/settings') && (
        <span className='truncate text-sm font-medium'>个人设置</span>
      )}
      {children}
    </header>
  )
}
