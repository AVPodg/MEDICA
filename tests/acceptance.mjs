import assert from 'node:assert/strict'
import { execFileSync } from 'node:child_process'
import { randomUUID } from 'node:crypto'

const project = 'medica-check-' + randomUUID()
const environment = {
  ...process.env,
  API_PORT: '0',
  FRONTEND_PORT: '0',
  DB_HOST: 'db',
  DB_PORT: '5432',
  DB_NAME: 'medica',
  DB_ADMIN_USER: 'postgres',
  DB_MIGRATION_USER: 'medica_migrator',
  DB_APP_USER: 'medica_app',
  DB_ADMIN_PASSWORD: randomUUID(),
  DB_MIGRATION_PASSWORD: randomUUID(),
  DB_APP_PASSWORD: randomUUID(),
}

function compose(...args) {
  const options = ['compose', '--progress', 'quiet', '-f', 'compose.yml', '--env-file', '.env.example', '-p', project, '--profile', 'web']
  return execFileSync('docker', [...options, ...args], { encoding: 'utf8', env: environment }).trim()
}

let origin

async function request(method, path, status, body, source = origin) {
  const headers = { Origin: source }
  if (body !== undefined) headers['Content-Type'] = 'application/json'
  const response = await fetch(origin + '/api' + path, {
    method, headers, body: JSON.stringify(body), signal: AbortSignal.timeout(10000),
  })
  const text = await response.text()
  assert.equal(response.status, status, method + ' ' + path + ' → ' + response.status + ' ' + text)
  if (text) return JSON.parse(text)
}

const get = path => request('GET', path, 200)
const create = (path, body) => request('POST', path, 201, body)

async function checkDirectory() {
  const { id } = await create('/specialties', { name: 'Пробная запись' })
  const path = '/specialties/' + id
  await request('PATCH', path, 200, { name: 'Новая специальность' })
  assert.equal((await get(path)).name, 'Новая специальность')
  await request('DELETE', path, 204)
  await request('GET', path, 404)
}

async function registrar() {
  const specialty = await create('/specialties', { name: 'Терапия' })
  const doctor = await create('/doctors', {
    fullName: 'Врач Проверочный', licenseNumber: 'Д-10', specialtyId: specialty.id, active: true,
  })
  assert.equal((await request('DELETE', '/specialties/' + specialty.id, 409)).code, 'linked_record')
  const patient = { recordNumber: 'МК-10', fullName: 'Тестовый Пациент', birthDate: '2000-01-01' }
  const time = { scheduledAt: '2030-01-07T10:00:00+03:00', duration: 30 }
  const booking = { patient, doctorId: doctor.id, ...time }
  const first = await create('/appointments/register-and-book', booking)
  const conflict = await request('POST', '/appointments/register-and-book', 409, {
    ...booking, patient: { ...patient, recordNumber: 'МК-11' }, scheduledAt: '2030-01-07T10:15:00+03:00',
  })
  assert.equal(conflict.code, 'doctor_busy')
  assert.equal((await get('/patients?recordNumber=МК-11')).total, 0)
  const path = '/appointments/' + first.id
  const moved = { ...time, scheduledAt: '2030-01-07T11:00:00+03:00' }
  const updated = await request('POST', path + '/reschedule', 200, moved)
  assert.equal(updated.scheduledAt, moved.scheduledAt)
  const blocked = await request('POST', path + '/cancel', 403, undefined, 'https://other.invalid')
  assert.equal(blocked.code, 'cross_origin')
  assert.equal((await get(path)).status, 'scheduled')
  assert.equal((await request('POST', path + '/cancel', 200)).status, 'cancelled')
  const visit = await create('/appointments', { patientId: first.patientId, doctorId: doctor.id, ...moved })
  console.log('10.1 OK — регистрация, конфликт и откат, перенос, защита отмены, повторная запись')
  return { visitId: visit.id, patientId: first.patientId, doctorId: doctor.id, specialtyId: specialty.id }
}

async function doctor({ visitId, patientId }) {
  const diagnosis = await create('/diagnoses', { code: 'TEST10', name: 'Контрольный диагноз' })
  const prescription = { medication: 'Образец', dose: 0.29, unit: 'мг', timesPerDay: 2, days: 3, instructions: '' }
  const result = {
    conclusion: 'Учебный осмотр завершён',
    diagnoses: [{ diagnosisId: diagnosis.id, primary: true, note: '' }],
    prescriptions: [prescription],
  }
  const path = '/appointments/' + visitId
  await request('POST', path + '/close', 422, {
    ...result, prescriptions: [{ ...prescription, dose: 0.295 }],
  })
  assert.equal((await get(path)).status, 'scheduled')
  const closed = await request('POST', path + '/close', 200, result)
  assert.equal(closed.status, 'completed')
  assert.deepEqual(closed.result, result)
  assert.equal((await request('POST', path + '/close', 409, result)).code, 'invalid_status')
  const page = await get('/appointments?patientId=' + patientId + '&sort=id')
  assert.equal(page.total, 2)
  assert.equal(page.items[0].result, null)
  assert.deepEqual(page.items[1], closed)
  assert.deepEqual(await get(path), closed)
  console.log('10.2 OK — проверка дозы, закрытие, повторное чтение и запрет повторного закрытия')
}

async function report(name, filters = {}) {
  const page = await get('/reports/' + name + '?' + new URLSearchParams(filters))
  return page.rows.map(row => Object.fromEntries(page.columns.map((key, index) => [key, row[index]])))
}

async function reports({ visitId, patientId, doctorId, specialtyId }) {
  const period = { from: '2030-01-01T00:00:00+03:00', to: '2030-03-01T00:00:00+03:00' }
  const schedule = await report('doctor-schedule', { ...period, doctorId, limit: 1, offset: 1 })
  assert.equal(schedule[0].appointmentId, visitId)
  const history = await report('patient-history', { patientId })
  assert.equal(history[0].primaryDiagnosisCode, 'TEST10')
  assert.equal(history[1].status, 'cancelled')
  const beforeVisit = await report('without-booking', { asOf: '2030-01-07T10:59:59+03:00' })
  assert.deepEqual(beforeVisit, [])
  const followup = await report('without-booking', { asOf: '2030-01-07T11:00:00+03:00' })
  assert.deepEqual(followup.map(row => row.patientId), [patientId])
  assert.deepEqual(await report('without-conclusion'), [])
  const frequent = await report('frequent-diagnoses', { ...period, specialtyId, minimum: 1 })
  assert.equal(frequent[0].visitCount, 1)
  const drugs = await report('prescriptions', { ...period, specialtyId, medication: 'Образец' })
  assert.equal(drugs[0].dose, 0.29)
  const monthly = await report('monthly-diagnoses', { ...period, specialtyId })
  assert.deepEqual(monthly.map(row => [row.visitCount, row.visitCountChange]), [[1, null], [0, -1]])

  const week = { specialtyId, from: '2030-01-07', to: '2030-01-14' }
  assert.deepEqual(await report('weekly-workload', week), [])
  compose('exec', '-T', 'db', 'psql', '-U', 'medica_migrator', '-d', 'medica',
    '-v', 'ON_ERROR_STOP=1', '-c', 'REFRESH MATERIALIZED VIEW weekly_doctor_workload')
  const [workload] = await report('weekly-workload', week)
  assert.equal(workload.totalAppointments, 2)
  assert.equal(workload.completedAppointments, 1)
  assert.equal(workload.cancelledAppointments, 1)
  assert.equal(workload.bookedMinutes, 30)
  assert.equal(workload.cancellationRate, 0.5)
  console.log('10.3 OK — все 8 отчётов, пагинация, нулевой месяц и обновление недельной сводки')
}

try {
  compose('up', '-d', '--build', '--wait', '--wait-timeout', '120')
  origin = 'http://' + compose('port', 'frontend', '80')
  assert.equal((await get('/health')).status, 'ready')
  await checkDirectory()
  const visit = await registrar()
  await doctor(visit)
  await reports(visit)
} finally {
  compose('down', '--volumes', '--rmi', 'local')
}
