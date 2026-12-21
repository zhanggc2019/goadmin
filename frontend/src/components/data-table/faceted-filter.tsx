import * as React from 'react'
import { type Column } from '@tanstack/react-table'
import { CirclePlus } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuTrigger,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuCheckboxItem,
  DropdownMenuSeparator,
} from '@/components/ui/dropdown-menu'

type DataTableFacetedFilterProps<TData, TValue> = {
  column?: Column<TData, TValue>
  title?: string
  options: {
    label: string
    value: string
    icon?: React.ComponentType<{ className?: string }>
  }[]
  singleSelect?: boolean
}

export function DataTableFacetedFilter<TData, TValue>({
  column,
  title,
  options,
  singleSelect = false,
}: DataTableFacetedFilterProps<TData, TValue>) {
  const facets = column?.getFacetedUniqueValues()
  const filterValue = column?.getFilterValue()
  const selectedValues = singleSelect
    ? new Set(filterValue ? [filterValue as string] : [])
    : new Set(filterValue as string[])

  return (
    <DropdownMenu>
      <DropdownMenuTrigger
        render={
          <Button variant='outline' size='sm'>
            <CirclePlus />
            {title}
            {selectedValues.size > 0 && (
              <Badge variant='secondary'>
                {selectedValues.size > 2
                  ? '已选 ' + selectedValues.size + ' 项'
                  : options
                      .filter((o) => selectedValues.has(o.value))
                      .map((o) => o.label)
                      .join('、')}
              </Badge>
            )}
          </Button>
        }
      />
      <DropdownMenuContent align='start'>
        {options.map(({ label, value, icon: Icon }) => (
          <DropdownMenuCheckboxItem
            key={value}
            checked={selectedValues.has(value)}
            closeOnClick={singleSelect}
            onCheckedChange={(checked) => {
              if (singleSelect) {
                column?.setFilterValue(checked ? value : undefined)
                return
              }
              const next = new Set(selectedValues)
              if (checked) next.add(value)
              else next.delete(value)
              column?.setFilterValue(next.size ? [...next] : undefined)
            }}
          >
            {Icon && <Icon />}
            {label}
            <span className='text-muted-foreground ms-auto text-xs'>
              {facets?.get(value)}
            </span>
          </DropdownMenuCheckboxItem>
        ))}
        {selectedValues.size > 0 && (
          <>
            <DropdownMenuSeparator />
            <DropdownMenuItem onClick={() => column?.setFilterValue(undefined)}>
              清除筛选
            </DropdownMenuItem>
          </>
        )}
      </DropdownMenuContent>
    </DropdownMenu>
  )
}
