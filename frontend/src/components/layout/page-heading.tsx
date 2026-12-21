import type { ReactNode } from 'react'

type PageHeadingProps = {
  title: string
  description: string
  children?: ReactNode
}

export function PageHeading({
  title,
  description,
  children,
}: PageHeadingProps) {
  return (
    <div className='flex flex-col items-start justify-between gap-3 @2xl/main:flex-row @2xl/main:items-center [&>div:empty]:hidden'>
      <div className='space-y-1'>
        <h1 className='text-2xl font-semibold tracking-tight'>{title}</h1>
        <p className='text-muted-foreground max-w-2xl text-sm leading-relaxed'>
          {description}
        </p>
      </div>
      {children}
    </div>
  )
}
