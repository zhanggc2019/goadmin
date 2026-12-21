import { Radio } from '@base-ui/react/radio'
import { RadioGroup as Group } from '@base-ui/react/radio-group'
import { cn } from '@/lib/utils'

export function RadioGroup({ className, ...props }: Group.Props<string>) {
  return (
    <Group
      data-slot='radio-group'
      className={cn('grid gap-3', className)}
      {...props}
    />
  )
}

export function RadioGroupItem({ className, ...props }: Radio.Root.Props) {
  return (
    <Radio.Root
      data-slot='radio-group-item'
      nativeButton
      render={<button type='button' />}
      className={cn(
        'border-input bg-background focus-visible:ring-ring/40 data-checked:border-primary inline-flex size-4 shrink-0 items-center justify-center rounded-full border shadow-xs outline-none focus-visible:ring-3 data-disabled:cursor-not-allowed data-disabled:opacity-50',
        className
      )}
      {...props}
    >
      <Radio.Indicator className='bg-primary size-2.5 rounded-full' />
    </Radio.Root>
  )
}
