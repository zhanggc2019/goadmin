import { Plus } from 'lucide-react'
import { PERMISSIONS } from '@/constants/permissions'
import { usePermission } from '@/hooks/usePermission'
import { Button } from '@/components/ui/button'
import { useDepartments } from './departments-provider'

export function DepartmentsPrimaryButtons() {
  const { setOpen, setCurrentRow } = useDepartments()
  const { hasPermission } = usePermission()

  const handleCreateClick = () => {
    setCurrentRow(null)
    setOpen('add')
  }

  return (
    <div className='flex space-x-2'>
      {hasPermission(PERMISSIONS.SYSTEM.DEPARTMENT.ADD) && (
        <Button onClick={handleCreateClick}>
          <Plus /> <span>添加部门</span>
        </Button>
      )}
    </div>
  )
}
