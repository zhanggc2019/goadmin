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
        'bg-background/95 z-30 flex h-16 shrink-0 items-center gap-3 border-b px-4 backdrop-blur md:px-6',
        fixed && 'header-fixed peer/header sticky top-0',
        className
      )}
      {...props}
    >
      <SidebarTrigger className='-ms-1' />
      <Separator
        orientation='vertical'
        className='hidden h-5 self-center sm:block'
      />
      {current && (
        <div className='hidden min-w-0 items-center gap-2 text-sm md:flex'>
          {current.parents.map((title, i) => (
            <span
              key={i}
              className='text-muted-foreground flex items-center gap-2'
            >
              <span className='truncate'>{title}</span>
              <ChevronRight className='size-3.5' />
            </span>
          ))}
          <span className='truncate font-medium'>{current.title}</span>
        </div>
      )}
      {children}
    </header>
  )
}
