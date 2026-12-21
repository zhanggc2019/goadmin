import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'

type MultiSelectDropdownProps = {
  onValueChange?: (values: string[]) => void
  value?: string[]
  placeholder?: string
  items: { label: string; value: string }[]
  disabled?: boolean
  className?: string
  id?: string
}

export function MultiSelectDropdown({
  value = [],
  onValueChange,
  items,
  placeholder = '选择选项',
  disabled,
  ...props
}: MultiSelectDropdownProps) {
  return (
    <Select
      multiple
      items={items}
      value={value}
      onValueChange={onValueChange}
      disabled={disabled}
    >
      <SelectTrigger {...props}>
        <SelectValue placeholder={placeholder}>
          {value.length
            ? value
                .map((v) => items.find((item) => item.value === v)?.label ?? v)
                .join('、')
            : placeholder}
        </SelectValue>
      </SelectTrigger>
      <SelectContent>
        {items.map((item) => (
          <SelectItem key={item.value} value={item.value}>
            {item.label}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  )
}
