import React from 'react'
import { cn } from '@/lib/utils'

type MainProps = React.HTMLAttributes<HTMLElement> & {
  fixed?: boolean
  fluid?: boolean
  ref?: React.Ref<HTMLElement>
}

export function Main({ fixed, className, fluid, ...props }: MainProps) {
  return (
    <main
      id='content'
      tabIndex={-1}
      data-layout={fixed ? 'fixed' : 'auto'}
      className={cn(
        '@container/main min-w-0 p-4 lg:p-6',

        fixed && 'flex grow flex-col overflow-hidden',

        !fluid && 'mx-auto w-full max-w-[1520px]',
        className
      )}
      {...props}
    />
  )
}
