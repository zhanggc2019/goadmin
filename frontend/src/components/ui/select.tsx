import { Select as Primitive } from '@base-ui/react/select'
import { Check, ChevronDown } from 'lucide-react'
import { cn } from '@/lib/utils'

export const Select = Primitive.Root
export const SelectGroup = Primitive.Group
export const SelectValue = Primitive.Value

export function SelectTrigger({
  className,
  size = 'default',
  children,
  ...props
}: Primitive.Trigger.Props & { size?: 'sm' | 'default' }) {
  return (
    <Primitive.Trigger
      data-slot='select-trigger'
      data-size={size}
      className={cn(
        'border-input bg-background focus-visible:border-ring focus-visible:ring-ring/40 data-placeholder:text-muted-foreground aria-invalid:border-destructive flex min-w-0 items-center justify-between gap-2 rounded-md border px-3 text-sm whitespace-nowrap shadow-xs outline-none focus-visible:ring-3 data-disabled:cursor-not-allowed data-disabled:opacity-50 [&>span:first-child]:truncate',
        size === 'sm' ? 'h-8' : 'h-9',
        className
      )}
      {...props}
    >
      {children}
      <Primitive.Icon className='text-muted-foreground shrink-0'>
        <ChevronDown className='size-4' />
      </Primitive.Icon>
    </Primitive.Trigger>
  )
}

export function SelectContent({
  className,
  children,
  side = 'bottom',
  align = 'start',
  sideOffset = 5,
  ...props
}: Primitive.Popup.Props &
  Pick<Primitive.Positioner.Props, 'side' | 'align' | 'sideOffset'>) {
  return (
    <Primitive.Portal>
      <Primitive.Positioner
        className='isolate z-50'
        side={side}
        align={align}
        sideOffset={sideOffset}
        alignItemWithTrigger={false}
      >
        <Primitive.Popup
          data-slot='select-content'
          className={cn(
            'overlay-panel min-w-(--anchor-width) overflow-hidden',
            className
          )}
          {...props}
        >
          <Primitive.List className='max-h-[min(20rem,var(--available-height))] overflow-y-auto overscroll-contain p-1'>
            {children}
          </Primitive.List>
        </Primitive.Popup>
      </Primitive.Positioner>
    </Primitive.Portal>
  )
}

export function SelectLabel({
  className,
  ...props
}: Primitive.GroupLabel.Props) {
  return (
    <Primitive.GroupLabel
      data-slot='select-label'
      className={cn('text-muted-foreground px-2 py-1.5 text-xs', className)}
      {...props}
    />
  )
}

export function SelectItem({
  className,
  children,
  ...props
}: Primitive.Item.Props) {
  return (
    <Primitive.Item
      data-slot='select-item'
      className={cn(
        'data-highlighted:bg-accent data-highlighted:text-accent-foreground data-selected:text-primary relative flex w-full cursor-pointer items-center gap-2 rounded-sm py-2 ps-2.5 pe-8 text-sm outline-none select-none data-disabled:pointer-events-none data-disabled:opacity-50',
        className
      )}
      {...props}
    >
      <Primitive.ItemText>{children}</Primitive.ItemText>
      <Primitive.ItemIndicator className='text-primary absolute end-2'>
        <Check className='size-4' />
      </Primitive.ItemIndicator>
    </Primitive.Item>
  )
}

export function SelectSeparator({
  className,
  ...props
}: Primitive.Separator.Props) {
  return (
    <Primitive.Separator
      data-slot='select-separator'
      className={cn('bg-border -mx-1 my-1 h-px', className)}
      {...props}
    />
  )
}
