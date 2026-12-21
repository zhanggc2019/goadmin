import { Command } from 'lucide-react'

export function Brand() {
  return (
    <span className='inline-flex items-center gap-2'>
      <span className='bg-primary text-primary-foreground grid size-7 shrink-0 place-items-center rounded-lg'>
        <Command className='size-[18px]' strokeWidth={2.3} />
      </span>
      <span className='text-lg font-semibold tracking-tight group-data-[collapsible=icon]:sr-only'>
        Shadmin
      </span>
    </span>
  )
}
