import { Switch as Primitive } from '@base-ui/react/switch'
import { cn } from '@/lib/utils'

export function Switch({ className, ...props }: Primitive.Root.Props) {
  return (
    <Primitive.Root
      data-slot='switch'
      className={cn(
        'peer bg-input data-checked:bg-primary focus-visible:ring-ring/40 inline-flex h-5 w-9 shrink-0 cursor-pointer items-center rounded-full border-2 border-transparent shadow-xs transition-colors outline-none focus-visible:ring-3 data-disabled:cursor-not-allowed data-disabled:opacity-50',
        className
      )}
      {...props}
    >
      <Primitive.Thumb
        data-slot='switch-thumb'
        className='pointer-events-none block size-4 rounded-full bg-white shadow-xs transition-transform data-checked:translate-x-full rtl:data-checked:-translate-x-full'
      />
    </Primitive.Root>
  )
}
