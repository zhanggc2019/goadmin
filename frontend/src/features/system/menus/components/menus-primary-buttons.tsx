import { Plus } from 'lucide-react'
import { PERMISSIONS } from '@/constants/permissions'
import { usePermission } from '@/hooks/usePermission'
import { Button } from '@/components/ui/button'
import { useMenus } from './menus-provider'

export function MenusPrimaryButtons() {
  const { setOpen, setCurrentRow } = useMenus()
  const { hasPermission } = usePermission()

  const handleCreateClick = () => {
    setCurrentRow(null)
    setOpen('add')
  }

  return (
    <div className='flex space-x-2'>
      {hasPermission(PERMISSIONS.SYSTEM.MENU.ADD) && (
        <Button onClick={handleCreateClick}>
          <Plus /> <span>创建菜单</span>
        </Button>
      )}
    </div>
  )
}
