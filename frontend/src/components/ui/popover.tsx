import { Popover as Primitive } from '@base-ui/react/popover'
import { cn } from '@/lib/utils'

export const Popover = Primitive.Root
export const PopoverTrigger = Primitive.Trigger

export function PopoverContent({
  className,
  align = 'center',
  side = 'bottom',
  sideOffset = 6,
  ...props
}: Primitive.Popup.Props &
  Pick<Primitive.Positioner.Props, 'align' | 'side' | 'sideOffset'>) {
  return (
    <Primitive.Portal>
      <Primitive.Positioner
        className='isolate z-50'
        align={align}
        side={side}
        sideOffset={sideOffset}
      >
        <Primitive.Popup
          data-slot='popover-content'
          className={cn('overlay-panel w-72 overflow-y-auto p-4', className)}
          {...props}
        />
      </Primitive.Positioner>
    </Primitive.Portal>
  )
}
