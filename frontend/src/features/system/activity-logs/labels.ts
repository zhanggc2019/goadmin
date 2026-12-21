import type { ActivityLog } from '@/types/activity-log'

const resources: Record<string, string> = {
  user: '用户',
  role: '角色',
  menu: '菜单',
  department: '部门',
  'api-resources': 'API 资源',
  'dict/types': '字典类型',
  'dict/items': '字典项',
  'login-logs': '登录日志',
  'activity-logs': '操作与审计',
  profile: '个人资料',
  'user/:id/roles': '用户角色',
  'role/:id/menus': '角色菜单',
  resources: '访问权限',
}
const actions: Record<string, string> = {
  GET: '查看',
  POST: '新增',
  PUT: '修改',
  PATCH: '修改',
  DELETE: '删除',
}
const special: Record<string, string> = {
  'profile/password': '修改密码',
  'auth/device/activate': '激活设备',
  'user/invite': '邀请用户',
  'activity-logs/summary': '查看活动汇总',
}
export function eventLabel(event: ActivityLog) {
  const key = event.route
    .replace(/^\/api\/v1\/(system\/)?/, '')
    .replace(/\/:id$/, '')
  if (special[key]) return special[key]
  if (event.method === 'DELETE' && key === 'login-logs') return '清空登录日志'
  return (actions[event.method] ?? event.method + ' ') + (resources[key] ?? key)
}

export function resultLabel(status: number) {
  if (status === 401) return '未认证'
  if (status === 403) return '无权限'
  return status >= 400 ? '失败' : '成功'
}
