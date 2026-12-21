import { MailPlus, UserPlus } from 'lucide-react'
import { PERMISSIONS } from '@/constants/permissions'
import { usePermission } from '@/hooks/usePermission'
import { Button } from '@/components/ui/button'
import { useUsersDialog } from './users-provider'

export function UsersPrimaryButtons() {
  const { setOpen } = useUsersDialog()
  const { hasPermission } = usePermission()

  return (
    <div className='flex gap-2'>
      {hasPermission(PERMISSIONS.SYSTEM.USER.INVITE) && (
        <Button variant='outline' onClick={() => setOpen('invite')}>
          <MailPlus /> <span>邀请用户</span>
        </Button>
      )}
      {hasPermission(PERMISSIONS.SYSTEM.USER.ADD) && (
        <Button onClick={() => setOpen('add')}>
          <UserPlus /> <span>添加用户</span>
        </Button>
      )}
    </div>
  )
}
