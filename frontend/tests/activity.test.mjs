import { createServer } from 'vite'
import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { after, test } from 'node:test'
import { fileURLToPath } from 'node:url'

const server = await createServer({
  configFile: false,
  root: fileURLToPath(new URL('..', import.meta.url)),
  resolve: {
    alias: { '@': fileURLToPath(new URL('../src', import.meta.url)) },
  },
  server: { middlewareMode: true, hmr: false, ws: false, watch: null },
})
after(() => server.close())

const { summarizeActivity } = await server.ssrLoadModule(
  '/src/features/dashboard/summary.ts'
)

const { navigationLinks } = await server.ssrLoadModule('/src/lib/navigation.ts')
const { BackendMenuAdapter } = await server.ssrLoadModule(
  '/src/lib/backend-menu-adapter.ts'
)
const { eventLabel, resultLabel } = await server.ssrLoadModule(
  '/src/features/system/activity-logs/labels.ts'
)
const { buildSearchParams } = await server.ssrLoadModule(
  '/src/lib/query-params.ts'
)

test('search and shortcuts follow the visible menu tree, including deep links', () => {
  const tree = new BackendMenuAdapter().transformToNavGroups([
    { name: '首页', path: '/' },
    {
      name: '系统',
      children: [
        {
          name: '日志',
          children: [
            { name: '登录', path: '/login' },
            { name: '停用', path: '/disabled', status: 'inactive' },
            { name: '隐藏', path: '/hidden', visible: 'hide' },
            { name: '清空', path: '/clean', type: 'button' },
            { name: '帮助', is_frame: true, path: 'https://example.org/' },
          ],
        },
      ],
    },
  ])
  const links = navigationLinks(tree)
  assert.deepEqual(
    links.map((item) => item.title),
    ['首页', '登录', '帮助']
  )
  assert.deepEqual(links[1].parents, ['系统', '日志'])
  assert.equal(links[2].external, true)
})
test('operation labels distinguish changes, destructive actions and access denials', () => {
  assert.equal(
    eventLabel({ method: 'PUT', route: '/api/v1/system/role/:id' }),
    '修改角色'
  )
  assert.equal(
    eventLabel({ method: 'DELETE', route: '/api/v1/system/login-logs' }),
    '清空登录日志'
  )
  assert.equal(
    eventLabel({ method: 'PUT', route: '/api/v1/profile/password' }),
    '修改密码'
  )
  assert.deepEqual([200, 400, 401, 403, 500].map(resultLabel), [
    '成功',
    '失败',
    '未认证',
    '无权限',
    '失败',
  ])
})
test('query encoding preserves false and a timezone offset', () => {
  const params = buildSearchParams({
    audit: false,
    keyword: 'a+b',
    start_time: '2026-12-01T00:00:00+08:00',
    result: undefined,
  })
  const roundTrip = new URLSearchParams(params.toString())
  assert.equal(roundTrip.get('audit'), 'false')
  assert.equal(roundTrip.get('keyword'), 'a+b')
  assert.equal(roundTrip.get('start_time'), '2026-12-01T00:00:00+08:00')
  assert.equal(roundTrip.has('result'), false)
})
test('the locked UI dependency graph stays on Base UI', async () => {
  const lock = await readFile(
    new URL('../pnpm-lock.yaml', import.meta.url),
    'utf8'
  )
  assert.match(lock, /@base-ui\/react@/)
  assert.doesNotMatch(lock, /@radix-ui\/|\bcmdk@|\bradix-ui@/)
})

test('dashboard cards and trend use the same UTC window, including quiet days', () => {
  const days = Array.from({ length: 30 }, (_, i) => ({
    day: '2026-11-' + String(i + 1).padStart(2, '0'),
    total: i === 29 ? 7 : i === 16 ? 21 : i === 0 ? 2 : 0,
    audited: i === 29 ? 2 : 0,
    denied: 0,
    failed: 0,
  }))
  for (const [period, total] of [
    [7, 7],
    [14, 28],
    [30, 30],
  ]) {
    const summary = summarizeActivity(days, period)
    assert.deepEqual(summary.days, days.slice(-period))
    assert.deepEqual(summary.metric('total'), {
      total,
      today: 7,
      average: total / period,
    })
    assert.equal(summary.metric('audited').total, 2)
  }
})
test('empty dashboard does not show invalid numbers', () => {
  assert.deepEqual(summarizeActivity([], 7).metric('failed'), {
    total: 0,
    today: 0,
    average: 0,
  })
})
