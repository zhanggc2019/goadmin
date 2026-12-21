import { SearchIcon } from 'lucide-react'
import { cn } from '@/lib/utils'
import { useSearch } from '@/context/search-provider'
import { Button } from './ui/button'

export function Search({
  className,
  placeholder = '搜索页面',
}: {
  className?: string
  placeholder?: string
}) {
  const { setOpen } = useSearch()
  const mac =
    typeof navigator !== 'undefined' &&
    /Mac|iPhone|iPad/.test(navigator.userAgent)
  return (
    <Button
      aria-label={placeholder}
      variant='ghost'
      className={cn(
        'text-muted-foreground size-9 px-2 font-normal sm:me-1 sm:h-8 sm:w-48 sm:justify-start sm:border sm:shadow-xs',
        className
      )}
      onClick={() => setOpen(true)}
    >
      <SearchIcon />
      <span className='hidden sm:inline'>{placeholder}</span>
      <kbd className='bg-muted ms-auto hidden rounded px-1.5 font-sans text-[11px] sm:inline'>
        {mac ? '⌘ K' : 'Ctrl K'}
      </kbd>
    </Button>
  )
}
