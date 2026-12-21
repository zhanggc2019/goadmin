import { Plus } from 'lucide-react'
import { PERMISSIONS } from '@/constants/permissions'
import { usePermission } from '@/hooks/usePermission'
import { Button } from '@/components/ui/button'
import { useDicts } from './dicts-provider'

export function DictsPrimaryButtons() {
  const { setTypeOpen } = useDicts()
  const { hasPermission } = usePermission()

  const canAddType = hasPermission(PERMISSIONS.SYSTEM.DICT.ADD_TYPE)

  const handleCreateTypeClick = () => {
    setTypeOpen('add')
  }

  return (
    <div className='flex space-x-2'>
      {canAddType && (
        <Button onClick={handleCreateTypeClick}>
          <Plus /> 创建字典类型
        </Button>
      )}
    </div>
  )
}
