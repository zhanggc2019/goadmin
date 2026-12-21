import { useEffect } from 'react'
import { useSearch } from '@tanstack/react-router'
import { toast } from 'sonner'
import { AuthLayout } from '../auth-layout'
import { IdentityLoginButtons } from './components/identity-login-buttons'
import { UserAuthForm } from './components/user-auth-form'

const errorMessages: Record<string, string> = {
  oauth: '第三方登录失败，请重试',
  disabled: '该账户已被停用，请联系管理员',
}

export function SignIn() {
  const { redirect, error } = useSearch({ from: '/(auth)/sign-in' })

  useEffect(() => {
    if (error && errorMessages[error]) {
      toast.error(errorMessages[error])
    }
  }, [error])

  return (
    <AuthLayout>
      <div className='space-y-6'>
        <div className='space-y-1.5 text-center'>
          <h1 className='text-2xl font-semibold tracking-tight'>欢迎回来</h1>
          <p className='text-muted-foreground text-sm'>登录 Shadmin 管理后台</p>
        </div>
        <div>
          <UserAuthForm redirectTo={redirect} />
          <IdentityLoginButtons />
        </div>
      </div>
    </AuthLayout>
  )
}
