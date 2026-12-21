import { Main } from '@/components/layout/main'
import { PageHeader } from '@/components/layout/page-header'
import { PageHeading } from '@/components/layout/page-heading'
import { DepartmentsDialogs } from './components/departments-dialogs'
import { DepartmentsPrimaryButtons } from './components/departments-primary-buttons'
import { DepartmentsProvider } from './components/departments-provider'
import { DepartmentsTable } from './components/departments-table'

export function Departments() {
  return (
    <DepartmentsProvider>
      <PageHeader fixed />

      <Main className='flex flex-1 flex-col gap-5 lg:gap-6'>
        <PageHeading title='部门管理' description='维护组织架构和部门层级。'>
          <DepartmentsPrimaryButtons />
        </PageHeading>
        <DepartmentsTable />
      </Main>

      <DepartmentsDialogs />
    </DepartmentsProvider>
  )
}
