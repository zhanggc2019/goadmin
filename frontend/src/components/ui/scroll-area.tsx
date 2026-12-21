import { ScrollArea as Primitive } from '@base-ui/react/scroll-area'
import { cn } from '@/lib/utils'

function ScrollArea({
  className,
  children,
  orientation = 'vertical',
  ...props
}: Primitive.Root.Props & { orientation?: 'vertical' | 'horizontal' }) {
  return (
    <Primitive.Root
      data-slot='scroll-area'
      className={cn('relative min-h-0', className)}
      {...props}
    >
      <Primitive.Viewport
        data-slot='scroll-area-viewport'
        className='focus-visible:ring-ring/40 size-full overscroll-contain rounded-[inherit] outline-none focus-visible:ring-3'
      >
        <Primitive.Content>{children}</Primitive.Content>
      </Primitive.Viewport>
      <ScrollBar orientation={orientation} />
      <Primitive.Corner />
    </Primitive.Root>
  )
}

function ScrollBar({
  className,
  orientation = 'vertical',
  ...props
}: Primitive.Scrollbar.Props) {
  return (
    <Primitive.Scrollbar
      data-slot='scroll-area-scrollbar'
      orientation={orientation}
      className={cn(
        'm-0.5 flex touch-none p-px opacity-0 transition-opacity select-none data-hovering:opacity-100 data-scrolling:opacity-100',
        orientation === 'vertical' ? 'w-2' : 'h-2 flex-col',
        className
      )}
      {...props}
    >
      <Primitive.Thumb className='bg-muted-foreground/40 flex-1 rounded-full' />
    </Primitive.Scrollbar>
  )
}

export { ScrollArea, ScrollBar }
