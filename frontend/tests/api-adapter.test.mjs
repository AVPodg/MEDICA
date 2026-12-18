import assert from 'node:assert/strict'
import { after, afterEach, test } from 'node:test'
import { createServer } from 'vite'

const server = await createServer({
  configFile: false,
  envDir: false,
  optimizeDeps: { noDiscovery: true },
  server: { middlewareMode: true },
  appType: 'custom',
})
const { gateway, selfGateway, isDemo } = await server.ssrLoadModule('/src/data/gateway.ts')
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

test('patient and registrar do not load staff collections or open staff pages', async () => {
  const { sections } = await server.ssrLoadModule('/src/app/navigation.ts')
  const pages = role => sections.filter(section => section.roles.includes(role)).map(section => section.id)
  assert.deepEqual(pages('patient'), ['overview', 'my-visits'])
  assert.deepEqual(pages('registrar'), ['directories'])
  assert.deepEqual(pages('doctor'), ['dashboard', 'schedule', 'patients', 'clinical'])
  assert.deepEqual(pages('analyst'), ['dashboard', 'schedule', 'reports'])
  const calls = []
  globalThis.fetch = async path => {
    calls.push(path.split('?')[0])
    return Response.json({ items: [], total: 0 })
  }
  await gateway.load('patient')
  assert.deepEqual(calls.splice(0), ['/api/doctors', '/api/specialties'])
  await gateway.load('registrar')
  assert.deepEqual(calls, ['/api/doctors', '/api/specialties', '/api/diagnoses'])
})

test('self-service sends birth date only when creating a card', async () => {
  const birthDate = '1986-04-12'
  const recordNumber = 'МК-0041'
  const card = { recordNumber, birthDate }
  const scheduledAt = '2035-01-15T10:00:00+03:00'
  const calls = []
  globalThis.fetch = async (path, options) => {
    assert.equal(options.method, 'POST')
    calls.push([path, JSON.parse(options.body)])
    return Response.json({ id: 8, slots: [], items: [] })
  }
  await selfGateway.register({ fullName: 'Test Patient', birthDate })
  await selfGateway.identify(card)
  await selfGateway.slots(card, 2, '2035-01-15')
  await selfGateway.visits(card)
  await selfGateway.book(card, 2, scheduledAt, '')
  await selfGateway.move(card, 8, scheduledAt)
  await selfGateway.cancel(card, 8)
  assert.deepEqual(calls, [
    ['/api/self/register', { fullName: 'Test Patient', birthDate }],
    ['/api/self/identify', { recordNumber }],
    ['/api/self/slots', { recordNumber, doctorId: 2, day: '2035-01-15' }],
    ['/api/self/appointments/list', { recordNumber }],
    ['/api/self/appointments', { recordNumber, doctorId: 2, scheduledAt, complaint: '' }],
    ['/api/self/appointments/8/reschedule', { recordNumber, scheduledAt }],
    ['/api/self/appointments/8/cancel', { recordNumber }],
  ])
})

test('demo enforces own appointments and blocks overlaps for both participants', async t => {
  const { demoSelf } = await server.ssrLoadModule('/src/data/demo.ts')
  const { currentDay, shiftDay, atClinicTime } = await server.ssrLoadModule('/src/data/dates.ts')
  const saved = new Map()
  const original = Object.getOwnPropertyDescriptor(globalThis, 'localStorage')
  Object.defineProperty(globalThis, 'localStorage', { configurable: true, value: {
    getItem: key => saved.get(key), setItem: (key, value) => saved.set(key, value),
  } })
  t.after(() => {
    if (original) Object.defineProperty(globalThis, 'localStorage', original)
    else delete globalThis.localStorage
  })
  const newCard = fullName => demoSelf.register({ fullName, birthDate: '1990-01-01', phone: '' })
  const a = await newCard('Anna')
  const b = await newCard('Boris')
  assert.notEqual(a.recordNumber, b.recordNumber)
  assert.deepEqual(await demoSelf.identify({ recordNumber: a.recordNumber }), a)
  await assert.rejects(demoSelf.identify({ recordNumber: 'UNKNOWN-CARD' }))
  const day = shiftDay(currentDay(), 60)
  const start = atClinicTime(day, '10:00')
  await demoSelf.book(a, 1, start, '')
  const [{ id }] = await demoSelf.visits(a)
  assert.deepEqual(await demoSelf.visits(b), [])
  assert.equal((await demoSelf.slots(a, 2, day)).includes('10:00'), false)
  assert.equal((await demoSelf.slots(b, 1, day)).includes('10:00'), false)
  await assert.rejects(demoSelf.move(b, id, start))
  await assert.rejects(demoSelf.cancel(b, id))
  await demoSelf.move(a, id, atClinicTime(day, '11:00'))
  await demoSelf.book(b, 1, start, '')
  await demoSelf.cancel(a, id)
  assert.equal((await demoSelf.visits(a))[0].status, 'cancelled')
})
