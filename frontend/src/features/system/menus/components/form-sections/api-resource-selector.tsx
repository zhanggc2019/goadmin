import { useState } from 'react'
import type { ApiResource } from '@/types/api-resource'
import { ChevronDown, Filter, Check } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { CommandDialog } from '@/components/ui/command'
import {
  DropdownMenu,
  DropdownMenuItem,
  DropdownMenuContent,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import {
  METHOD_COLORS,
  METHOD_OPTIONS,
} from '@/features/system/api-resources/constants/api-constants'

interface ApiResourceSelectorProps {
  apiResources: ApiResource[]
  isLoading: boolean
  selectedApiResources: string[]
  onResourceSelect: (resource: ApiResource, checked: boolean) => void
  isResourceSelected: (resource: ApiResource) => boolean
}

export function ApiResourceSelector({
  apiResources,
  isLoading,
  selectedApiResources,
  onResourceSelect,
  isResourceSelected,
}: ApiResourceSelectorProps) {
  const [open, setOpen] = useState(false)
  const [selectedMethod, setSelectedMethod] = useState<string>('ALL')

  const checkIsResourceSelected = (resource: ApiResource) => {
    const methodPathFormat = `${resource.method}:${resource.path}`
    return (
      selectedApiResources.includes(resource.id) ||
      selectedApiResources.includes(methodPathFormat) ||
      isResourceSelected(resource)
    )
  }

  const filteredApiResources = apiResources.filter(
    (resource) => selectedMethod === 'ALL' || resource.method === selectedMethod
  )

  const groupedApiResources = filteredApiResources.reduce(
    (acc, resource) => {
      const module = resource.module || '其他'
      if (!acc[module]) {
        acc[module] = []
      }
      acc[module].push(resource)
      return acc
    },
    {} as Record<string, ApiResource[]>
  )

  return (
    <>
      <Button
        type='button'
        variant='outline'
        size='sm'
        disabled={isLoading}
        onClick={() => setOpen(true)}
      >
        {isLoading ? '加载中...' : '选择'}
      </Button>

      <CommandDialog
        open={open}
        onOpenChange={setOpen}
        placeholder='搜索 API 资源'
        groups={Object.entries(groupedApiResources).map(
          ([heading, resources]) => ({
            heading,
            items: resources
              .filter((r) => !r.is_public)
              .map((resource) => {
                const checked = checkIsResourceSelected(resource)
                return {
                  value: [resource.path, resource.method, heading].join(' '),
                  label: (
                    <>
                      <span
                        className={
                          checked ? 'text-primary' : 'text-transparent'
                        }
                      >
                        <Check />
                      </span>
                      <span className='min-w-0 break-all'>{resource.path}</span>
                      <Badge
                        className={
                          METHOD_COLORS[
                            resource.method as keyof typeof METHOD_COLORS
                          ]
                        }
                      >
                        {resource.method}
                      </Badge>
                      <span className='sr-only'>
                        {checked ? '已选择' : '未选择'}
                      </span>
                    </>
                  ),
                  onSelect: () => onResourceSelect(resource, !checked),
                }
              }),
          })
        )}
      >
        <div className='flex items-center justify-start p-3'>
          <DropdownMenu>
            <DropdownMenuTrigger
              render={
                <Button
                  type='button'
                  variant='outline'
                  size='sm'
                  className='flex h-8 items-center space-x-1'
                >
                  <Filter className='h-4 w-4' />
                  <Badge
                    className={`text-xs ${selectedMethod === 'ALL' ? 'bg-gray-100 text-gray-800' : METHOD_COLORS[selectedMethod as keyof typeof METHOD_COLORS]}`}
                  >
                    {selectedMethod === 'ALL' ? '全部' : selectedMethod}
                  </Badge>
                  <ChevronDown className='h-4 w-4' />
                </Button>
              }
            />
            <DropdownMenuContent align='start' className='w-[200px]'>
              <DropdownMenuItem
                onClick={() => setSelectedMethod('ALL')}
                className={selectedMethod === 'ALL' ? 'bg-accent' : ''}
              >
                <Badge className='bg-gray-100 text-xs text-gray-800'>
                  全部
                </Badge>
              </DropdownMenuItem>
              {METHOD_OPTIONS.map((option) => (
                <DropdownMenuItem
                  key={option.value}
                  onClick={() => setSelectedMethod(option.value)}
                  className={selectedMethod === option.value ? 'bg-accent' : ''}
                >
                  <Badge
                    className={`text-xs ${METHOD_COLORS[option.value as keyof typeof METHOD_COLORS]}`}
                  >
                    {option.label}
                  </Badge>
                </DropdownMenuItem>
              ))}
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
      </CommandDialog>
    </>
  )
}
