import { Plus } from 'lucide-react'
import { PERMISSIONS } from '@/constants/permissions'
import { usePermission } from '@/hooks/usePermission'
import { Button } from '@/components/ui/button'
import { useRoles } from './roles-provider'

export function RolesPrimaryButtons() {
  const { setOpen } = useRoles()
  const { hasPermission } = usePermission()

  const canAdd = hasPermission(PERMISSIONS.SYSTEM.ROLE.ADD)

  const handleCreateClick = () => {
    setOpen('add')
  }

  return (
    <div className='flex space-x-2'>
      {canAdd && (
        <Button onClick={handleCreateClick}>
          <Plus /> 创建角色
        </Button>
      )}
    </div>
  )
}
