import { Command } from 'lucide-react'
import { cn } from '@/lib/utils'

export function Brand({ inverse = false }: { inverse?: boolean }) {
  return (
    <span className='inline-flex items-center gap-2.5'>
      <span
        className={cn(
          'grid size-8 shrink-0 place-items-center rounded-[9px]',
          inverse ? 'bg-white text-[#315be5]' : 'bg-[#315be5] text-white'
        )}
      >
        <Command className='size-5' strokeWidth={2.3} />
      </span>
      <span
        className={cn(
          'text-xl font-bold tracking-tight group-data-[collapsible=icon]:sr-only',
          inverse ? 'text-white' : 'text-foreground'
        )}
      >
        Shadmin
      </span>
    </span>
  )
}
