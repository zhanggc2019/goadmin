import { Checkbox as Primitive } from '@base-ui/react/checkbox'
import { Check, Minus } from 'lucide-react'
import { cn } from '@/lib/utils'

type CheckboxProps = Omit<Primitive.Root.Props, 'checked'> & {
  checked?: boolean | 'indeterminate'
}

export function Checkbox({ className, checked, ...props }: CheckboxProps) {
  const mixed = checked === 'indeterminate'
  return (
    <Primitive.Root
      data-slot='checkbox'
      checked={mixed ? false : checked}
      indeterminate={mixed}
      className={cn(
        'peer border-input bg-background text-primary-foreground focus-visible:ring-ring/40 data-checked:bg-primary data-checked:border-primary data-indeterminate:bg-primary data-indeterminate:border-primary inline-flex size-4 shrink-0 cursor-pointer items-center justify-center rounded-[5px] border shadow-xs transition-colors outline-none focus-visible:ring-3 data-disabled:cursor-not-allowed data-disabled:opacity-50',
        className
      )}
      {...props}
    >
      <Primitive.Indicator data-slot='checkbox-indicator'>
        {mixed ? (
          <Minus className='size-3.5' />
        ) : (
          <Check className='size-3.5' strokeWidth={3} />
        )}
      </Primitive.Indicator>
    </Primitive.Root>
  )
}
