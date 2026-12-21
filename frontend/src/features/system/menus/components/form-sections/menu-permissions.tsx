import { useState } from 'react'
import type { UseFormReturn } from 'react-hook-form'
import { CheckIcon, ChevronsUpDownIcon } from 'lucide-react'
import { cn } from '@/lib/utils'
import { PERMISSIONS } from '@/constants/permissions'
import { Button } from '@/components/ui/button'
import { Command } from '@/components/ui/command'
import {
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from '@/components/ui/popover'
import type { CreateMenuFormData } from '../../data/schema'

interface MenuPermissionsProps {
  form: UseFormReturn<CreateMenuFormData>
  selectedType: string
}

function getAllPermissions(): string[] {
  const extractPermissions = (obj: Record<string, unknown>): string[] => {
    const result: string[] = []
    for (const value of Object.values(obj)) {
      if (typeof value === 'string') {
        result.push(value)
      } else if (typeof value === 'object' && value !== null) {
        result.push(...extractPermissions(value as Record<string, unknown>))
      }
    }
    return result
  }
  return extractPermissions(PERMISSIONS)
}

export function MenuPermissions({ form, selectedType }: MenuPermissionsProps) {
  const [open, setOpen] = useState(false)
  const allPermissions = getAllPermissions()

  if (selectedType !== 'button') {
    return null
  }

  return (
    <div className='space-y-4'>
      <FormField
        control={form.control}
        name='permissions'
        render={({ field }) => {
          const isValidPermission =
            !field.value || allPermissions.includes(field.value)

          return (
            <FormItem className='flex flex-col'>
              <FormLabel>权限标识</FormLabel>
              <Popover open={open} onOpenChange={setOpen}>
                <PopoverTrigger
                  render={
                    <FormControl>
                      <Button
                        variant='outline'
                        role='combobox'
                        aria-expanded={open}
                        className={cn(
                          'w-full justify-between',
                          !field.value && 'text-muted-foreground',
                          !isValidPermission &&
                            'border-red-500 focus-visible:ring-red-500'
                        )}
                      >
                        {field.value || '选择权限标识...'}
                        <ChevronsUpDownIcon className='ml-2 h-4 w-4 shrink-0 opacity-50' />
                      </Button>
                    </FormControl>
                  }
                />
                <PopoverContent
                  className='w-(--anchor-width) p-0'
                  align='start'
                >
                  <Command
                    placeholder='搜索或输入权限标识'
                    value={field.value || ''}
                    onValueChange={field.onChange}
                    groups={[
                      {
                        items: allPermissions.map((permission) => ({
                          value: permission,
                          label: (
                            <>
                              <CheckIcon
                                className={
                                  field.value === permission
                                    ? 'opacity-100'
                                    : 'opacity-0'
                                }
                              />
                              {permission}
                            </>
                          ),
                          onSelect: () => {
                            field.onChange(permission)
                            setOpen(false)
                          },
                        })),
                      },
                    ]}
                  />
                </PopoverContent>
              </Popover>
              {!isValidPermission && field.value && (
                <p className='text-sm text-red-500'>
                  权限标识不存在于预定义列表中
                </p>
              )}
              <FormMessage />
            </FormItem>
          )
        }}
      />
    </div>
  )
}
