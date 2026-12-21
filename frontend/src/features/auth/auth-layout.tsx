import { Brand } from '@/components/brand'
import { ThemeSwitch } from '@/components/theme-switch'

type AuthLayoutProps = {
  children: React.ReactNode
}

export function AuthLayout({ children }: AuthLayoutProps) {
  return (
    <div className='grid min-h-svh lg:grid-cols-2'>
      <aside className='relative order-last hidden overflow-hidden bg-zinc-900 lg:block'>
        <img
          src='/images/layers.svg'
          alt=''
          className='absolute inset-0 size-full object-cover grayscale'
        />
      </aside>
      <div className='flex min-w-0 flex-col'>
        <header className='flex items-center justify-between px-6 py-5 lg:p-8'>
          <Brand />
          <ThemeSwitch />
        </header>
        <main className='mx-auto flex w-full max-w-[25rem] grow flex-col justify-center px-6 pt-8 pb-24 sm:px-9 [&_[data-slot=card-content]]:px-0 [&_[data-slot=card-header]]:px-0 [&>[data-slot=card]]:border-0 [&>[data-slot=card]]:shadow-none'>
          {children}
        </main>
      </div>
    </div>
  )
}
