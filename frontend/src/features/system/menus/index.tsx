import type { Menu } from '@/types/menu'
import { Main } from '@/components/layout/main'
import { PageHeader } from '@/components/layout/page-header'
import { PageHeading } from '@/components/layout/page-heading'
import { MenusDialogs } from './components/menus-dialogs'
import { MenusPrimaryButtons } from './components/menus-primary-buttons'
import { MenusProvider, useMenus } from './components/menus-provider'
import { MenusTable } from './components/menus-table'

function MenusContent() {
  const { setCurrentRow } = useMenus()

  const handleMenuSelect = (menu: Menu) => {
    setCurrentRow(menu)
  }

  return (
    <>
      <Main className='flex flex-1 flex-col gap-5 lg:gap-6'>
        <PageHeading
          title='菜单管理'
          description='设置菜单层级、页面路径和访问权限。'
        >
          <MenusPrimaryButtons />
        </PageHeading>

        <div className='-mx-4 flex-1 overflow-auto px-4 py-1'>
          <MenusTable onMenuSelect={handleMenuSelect} />
        </div>
      </Main>

      <MenusDialogs />
    </>
  )
}

export function Menus() {
  return (
    <MenusProvider>
      <PageHeader fixed />

      <MenusContent />
    </MenusProvider>
  )
}
