import { getRouteApi } from '@tanstack/react-router'
import { Main } from '@/components/layout/main'
import { PageHeader } from '@/components/layout/page-header'
import { PageHeading } from '@/components/layout/page-heading'
import { RolesDialogs } from './components/roles-dialogs'
import { RolesPrimaryButtons } from './components/roles-primary-buttons'
import { RolesProvider } from './components/roles-provider'
import { RolesTable } from './components/roles-table'

const route = getRouteApi('/_authenticated')

export function Roles() {
  const search = route.useSearch()
  const navigate = route.useNavigate()

  return (
    <RolesProvider>
      <PageHeader fixed />

      <Main className='flex flex-1 flex-col gap-5 lg:gap-6'>
        <PageHeading title='角色管理' description='为角色分配菜单和操作权限。'>
          <RolesPrimaryButtons />
        </PageHeading>
        <RolesTable data={[]} search={search} navigate={navigate} />
      </Main>

      <RolesDialogs />
    </RolesProvider>
  )
}
