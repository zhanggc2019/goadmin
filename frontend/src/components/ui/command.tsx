import { useState, type ReactNode } from 'react'
import { Autocomplete } from '@base-ui/react/autocomplete'
import { Search } from 'lucide-react'
import { Dialog, DialogContent, DialogTitle, DialogDescription } from './dialog'

export type CommandGroup = {
  heading?: string
  items: { value: string; label: ReactNode; onSelect: () => void }[]
}

type CommandProps = {
  groups: CommandGroup[]
  placeholder: string
  value?: string
  onValueChange?: (value: string) => void
  children?: ReactNode
}

export function Command({
  groups,
  placeholder,
  value,
  onValueChange,
  children,
}: CommandProps) {
  const [search, setSearch] = useState('')
  const query = value ?? search
  const matches = groups
    .map((group) => ({
      ...group,
      items: group.items.filter((item) =>
        item.value.toLowerCase().includes(query.trim().toLowerCase())
      ),
    }))
    .filter((group) => group.items.length)
  const items = matches.flatMap((group) =>
    group.items.map((item) => item.value)
  )
  return (
    <Autocomplete.Root
      inline
      autoHighlight='always'
      mode='none'
      items={items}
      value={query}
      onValueChange={(next, details) => {
        if (details.reason === 'item-press') return
        setSearch(next)
        onValueChange?.(next)
      }}
    >
      <div className='text-muted-foreground flex items-center gap-3 border-b px-4'>
        <Search className='size-4 shrink-0' />
        <Autocomplete.Input
          placeholder={placeholder}
          aria-label={placeholder}
          className='text-foreground placeholder:text-muted-foreground h-13 w-full bg-transparent pe-7 text-sm outline-none'
        />
      </div>
      {children}
      <Autocomplete.List className='max-h-[min(23rem,50dvh)] overflow-y-auto overscroll-contain p-2'>
        {matches.map((group) => (
          <Autocomplete.Group key={group.heading ?? 'options'}>
            {group.heading && (
              <Autocomplete.GroupLabel className='text-muted-foreground px-2 py-2 text-xs'>
                {group.heading}
              </Autocomplete.GroupLabel>
            )}
            {group.items.map((item) => (
              <Autocomplete.Item
                key={item.value}
                value={item.value}
                onClick={item.onSelect}
                className='data-highlighted:bg-accent data-highlighted:text-accent-foreground flex cursor-pointer items-center gap-3 rounded-md px-3 py-2.5 text-sm outline-none [&_svg]:size-4 [&_svg]:shrink-0'
              >
                {item.label}
              </Autocomplete.Item>
            ))}
          </Autocomplete.Group>
        ))}
        {items.length === 0 && (
          <div className='text-muted-foreground py-8 text-center text-sm'>
            未找到匹配项
          </div>
        )}
      </Autocomplete.List>
    </Autocomplete.Root>
  )
}

export function CommandDialog({
  open,
  onOpenChange,
  ...props
}: CommandProps & { open: boolean; onOpenChange: (open: boolean) => void }) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className='gap-0 overflow-hidden p-0 sm:p-0'>
        <DialogTitle className='sr-only'>{props.placeholder}</DialogTitle>
        <DialogDescription className='sr-only'>
          输入关键词筛选，使用方向键选择并按回车确认。
        </DialogDescription>
        <Command {...props} />
      </DialogContent>
    </Dialog>
  )
}
