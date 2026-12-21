import { useNavigate } from '@tanstack/react-router'
import { ArrowUpRight, Laptop, Moon, Sun, ArrowRight } from 'lucide-react'
import { navigationLinks } from '@/lib/navigation'
import { useSearch } from '@/context/search-provider'
import { useTheme } from '@/context/theme-provider'
import { getSidebarData } from '@/hooks/use-sidebar-data'
import { CommandDialog } from '@/components/ui/command'

export function CommandMenu() {
  const navigate = useNavigate()
  const { setTheme } = useTheme()
  const { open, setOpen } = useSearch()
  const links = navigationLinks(getSidebarData().navGroups)
  return (
    <CommandDialog
      open={open}
      onOpenChange={setOpen}
      placeholder='搜索页面或切换主题'
      groups={[
        {
          heading: '页面',
          items: links.map((link) => ({
            value: [...link.parents, link.title, link.url].join(' '),
            label: (
              <>
                {link.external ? <ArrowUpRight /> : <ArrowRight />}
                {link.title}
                <span className='text-muted-foreground ms-auto text-xs'>
                  {link.parents.join(' / ')}
                </span>
              </>
            ),
            onSelect: () => {
              setOpen(false)
              if (link.external)
                window.open(link.url, '_blank', 'noopener,noreferrer')
              else void navigate({ to: link.url })
            },
          })),
        },
        {
          heading: '外观',
          items: (
            [
              ['light', '浅色', Sun],
              ['dark', '深色', Moon],
              ['system', '跟随系统', Laptop],
            ] as const
          ).map(([key, label, Icon]) => ({
            value: label + ' ' + key,
            label: (
              <>
                <Icon />
                {label}
              </>
            ),
            onSelect: () => {
              setTheme(key)
              setOpen(false)
            },
          })),
        },
      ]}
    />
  )
}
