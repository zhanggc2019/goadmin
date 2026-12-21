import { RefreshCw, Trash2 } from 'lucide-react'
import { toast } from 'sonner'
import { PERMISSIONS } from '@/constants/permissions'
import { usePermission } from '@/hooks/usePermission'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from '@/components/ui/alert-dialog'
import { Button } from '@/components/ui/button'
import {
  useClearAllLoginLogs,
  useRefreshLoginLogs,
} from '../hooks/use-login-logs'

export function LogsPrimaryButtons() {
  const { hasPermission } = usePermission()
  const clearAllMutation = useClearAllLoginLogs()
  const refreshLogs = useRefreshLoginLogs()

  const canCleanLogs = hasPermission(PERMISSIONS.SYSTEM.LOGIN_LOG.CLEAN)

  const handleRefresh = () => {
    refreshLogs()
    toast.success('数据已刷新')
  }

  const handleClearAll = () => {
    clearAllMutation.mutate()
  }

  return (
    <div className='flex gap-2'>
      <Button variant='outline' onClick={handleRefresh}>
        <RefreshCw /> <span>刷新</span>
      </Button>

      {canCleanLogs && (
        <AlertDialog>
          <AlertDialogTrigger
            render={
              <Button
                variant='destructive'
                disabled={clearAllMutation.isPending}
              >
                <Trash2 /> <span>清空全部</span>
              </Button>
            }
          />
          <AlertDialogContent>
            <AlertDialogHeader>
              <AlertDialogTitle>确认清空登录日志</AlertDialogTitle>
              <AlertDialogDescription>
                此操作将永久删除所有登录记录，并保留本次清空的审计记录。确定要继续吗？
              </AlertDialogDescription>
            </AlertDialogHeader>
            <AlertDialogFooter>
              <AlertDialogCancel>取消</AlertDialogCancel>
              <AlertDialogAction
                onClick={handleClearAll}
                className='bg-destructive text-destructive-foreground hover:bg-destructive/90'
              >
                确认清空
              </AlertDialogAction>
            </AlertDialogFooter>
          </AlertDialogContent>
        </AlertDialog>
      )}
    </div>
  )
}
