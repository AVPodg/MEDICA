import assert from 'node:assert/strict'
import { after, afterEach, test } from 'node:test'
import { createServer } from 'vite'

const server = await createServer({
  configFile: false,
  envDir: false,
  server: { middlewareMode: true },
  appType: 'custom',
})
const { gateway, isDemo } = await server.ssrLoadModule('/src/data/gateway.ts')
const { presentReport } = await server.ssrLoadModule('/src/features/reports/report-response.ts')
const originalFetch = globalThis.fetch

afterEach(() => { globalThis.fetch = originalFetch })
after(() => server.close())

test('report dates include the final Moscow day and weekly requests use Mondays', async () => {
  assert.equal(isDemo, false)
  const requests = []
  globalThis.fetch = async path => {
    requests.push(new URL(path, 'http://localhost'))
    return Response.json({ columns: [], rows: [], total: 0 })
  }

  await gateway.report('doctor-schedule', { doctorId: 7, from: '2030-01-07', to: '2030-01-07' }, 40)
  assert.equal(requests[0].searchParams.get('from'), '2030-01-07T00:00:00+03:00')
  assert.equal(requests[0].searchParams.get('to'), '2030-01-08T00:00:00+03:00')
  assert.equal(requests[0].searchParams.get('offset'), '40')
  assert.equal(requests[0].searchParams.get('limit'), '20')
  assert.equal(requests[0].searchParams.get('doctorId'), '7')

  await gateway.report('weekly-workload', { specialtyId: 2, from: '2030-01-01', to: '2030-01-31' })
  assert.equal(requests[1].searchParams.get('from'), '2029-12-31')
  assert.equal(requests[1].searchParams.get('to'), '2030-02-04')
})

test('report presentation matches named API columns and preserves zero months and totals', () => {
  const result = presentReport('monthly-diagnoses', {
    columns: ['diagnosisId', 'monthStart', 'diagnosisCode', 'diagnosisName', 'visitCountChange', 'visitCount'],
    rows: [
      [9, '2030-01-01', 'TEST01', 'Тестовый диагноз', null, 2],
      [9, '2030-02-01', 'TEST01', 'Тестовый диагноз', -2, 0],
      [9, '2030-03-01', 'TEST01', 'Тестовый диагноз', 3, 3],
    ],
    total: 30,
  }, {})

  assert.deepEqual(result.columns, ['Месяц', 'Код', 'Диагноз', 'Визитов', 'Изменение'])
  assert.deepEqual(result.rows.map(row => [row[0], row[3], row[4]]), [
    ['2030-01', 2, null], ['2030-02', 0, -2], ['2030-03', 3, 3],
  ])
  assert.equal(result.total, 30)
})

test('initial load follows every collection page and accepts an empty clinical result', async () => {
  const patients = Array.from({ length: 201 }, (_, index) => ({ id: index + 1 }))
  const appointment = { id: 1, patientId: 1, doctorId: 1, result: null }
  const offsets = []
  globalThis.fetch = async path => {
    const url = new URL(path, 'http://localhost')
    const offset = Number(url.searchParams.get('offset'))
    const items = url.pathname.endsWith('/patients') ? patients :
      url.pathname.endsWith('/appointments') ? [appointment] : []
    if (url.pathname.endsWith('/patients')) offsets.push(offset)
    return Response.json({ items: items.slice(offset, offset + 100), total: items.length })
  }

  const data = await gateway.load()
  assert.equal(data.patients.length, 201)
  assert.deepEqual(offsets, [0, 100, 200])
  assert.equal(data.appointments[0].result, null)
})
