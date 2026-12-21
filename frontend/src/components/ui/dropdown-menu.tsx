import { Menu } from '@base-ui/react/menu'
import { Check, ChevronRight } from 'lucide-react'
import { cn } from '@/lib/utils'

export const DropdownMenu = Menu.Root
export const DropdownMenuTrigger = Menu.Trigger
export const DropdownMenuPortal = Menu.Portal
export const DropdownMenuGroup = Menu.Group
export const DropdownMenuRadioGroup = Menu.RadioGroup
export const DropdownMenuSub = Menu.SubmenuRoot

type ContentProps = Menu.Popup.Props &
  Pick<Menu.Positioner.Props, 'align' | 'alignOffset' | 'side' | 'sideOffset'>

export function DropdownMenuContent({
  className,
  side = 'bottom',
  align = 'start',
  sideOffset = 6,
  alignOffset,
  ...props
}: ContentProps) {
  return (
    <Menu.Portal>
      <Menu.Positioner
        className='isolate z-50'
        side={side}
        sideOffset={sideOffset}
        align={align}
        alignOffset={alignOffset}
      >
        <Menu.Popup
          data-slot='dropdown-menu-content'
          className={cn(
            'overlay-panel min-w-36 overflow-x-hidden overflow-y-auto p-1',
            className
          )}
          {...props}
        />
      </Menu.Positioner>
    </Menu.Portal>
  )
}

const itemStyles =
  'data-highlighted:bg-accent data-highlighted:text-accent-foreground relative flex cursor-pointer items-center gap-2 rounded-sm px-2.5 py-2 text-sm outline-none select-none data-disabled:pointer-events-none data-disabled:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*="size-"])]:size-4'

export function DropdownMenuItem({
  className,
  inset,
  variant,
  ...props
}: Menu.Item.Props & { inset?: boolean; variant?: 'default' | 'destructive' }) {
  return (
    <Menu.Item
      data-slot='dropdown-menu-item'
      className={cn(
        itemStyles,
        inset && 'ps-8',
        variant === 'destructive' &&
          'text-destructive data-highlighted:text-destructive data-highlighted:bg-destructive/10',
        className
      )}
      {...props}
    />
  )
}

export function DropdownMenuLinkItem({
  className,
  ...props
}: Menu.LinkItem.Props) {
  return (
    <Menu.LinkItem
      data-slot='dropdown-menu-link-item'
      className={cn(itemStyles, className)}
      {...props}
    />
  )
}

export function DropdownMenuCheckboxItem({
  className,
  children,
  ...props
}: Menu.CheckboxItem.Props) {
  return (
    <Menu.CheckboxItem
      data-slot='dropdown-menu-checkbox-item'
      closeOnClick={false}
      className={cn(itemStyles, 'ps-8', className)}
      {...props}
    >
      <Menu.CheckboxItemIndicator className='text-primary absolute start-2'>
        <Check />
      </Menu.CheckboxItemIndicator>
      {children}
    </Menu.CheckboxItem>
  )
}

export function DropdownMenuRadioItem({
  className,
  children,
  ...props
}: Menu.RadioItem.Props) {
  return (
    <Menu.RadioItem
      data-slot='dropdown-menu-radio-item'
      className={cn(itemStyles, 'pe-8', className)}
      {...props}
    >
      {children}
      <Menu.RadioItemIndicator className='text-primary absolute end-2'>
        <Check />
      </Menu.RadioItemIndicator>
    </Menu.RadioItem>
  )
}

export function DropdownMenuLabel({
  className,
  ...props
}: React.ComponentProps<'div'>) {
  return (
    <div
      data-slot='dropdown-menu-label'
      className={cn(
        'text-muted-foreground px-2.5 py-2 text-xs font-medium',
        className
      )}
      {...props}
    />
  )
}

export function DropdownMenuSeparator({
  className,
  ...props
}: Menu.Separator.Props) {
  return (
    <Menu.Separator
      data-slot='dropdown-menu-separator'
      className={cn('bg-border -mx-1 my-1 h-px', className)}
      {...props}
    />
  )
}

export function DropdownMenuShortcut({
  className,
  ...props
}: React.ComponentProps<'span'>) {
  return (
    <span
      data-slot='dropdown-menu-shortcut'
      className={cn(
        'text-muted-foreground ms-auto text-xs tracking-widest',
        className
      )}
      {...props}
    />
  )
}

export function DropdownMenuSubTrigger({
  className,
  children,
  ...props
}: Menu.SubmenuTrigger.Props) {
  return (
    <Menu.SubmenuTrigger
      className={cn(itemStyles, 'data-popup-open:bg-accent', className)}
      {...props}
    >
      {children}
      <ChevronRight className='ms-auto' />
    </Menu.SubmenuTrigger>
  )
}

export function DropdownMenuSubContent(props: ContentProps) {
  return (
    <DropdownMenuContent
      side='right'
      sideOffset={4}
      alignOffset={-4}
      {...props}
    />
  )
}
