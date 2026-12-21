import { Tooltip as Primitive } from '@base-ui/react/tooltip'
import { cn } from '@/lib/utils'

export const Tooltip = Primitive.Root
export const TooltipProvider = Primitive.Provider
export const TooltipTrigger = Primitive.Trigger

export function TooltipContent({
  className,
  side = 'top',
  align = 'center',
  sideOffset = 6,
  ...props
}: Primitive.Popup.Props &
  Pick<Primitive.Positioner.Props, 'side' | 'align' | 'sideOffset'>) {
  return (
    <Primitive.Portal>
      <Primitive.Positioner
        className='z-50'
        side={side}
        align={align}
        sideOffset={sideOffset}
      >
        <Primitive.Popup
          data-slot='tooltip-content'
          className={cn(
            'bg-foreground text-background max-w-[min(22rem,var(--available-width))] rounded-md px-3 py-1.5 text-xs break-words shadow-sm transition-opacity data-ending-style:opacity-0 data-starting-style:opacity-0',
            className
          )}
          {...props}
        />
      </Primitive.Positioner>
    </Primitive.Portal>
  )
}
