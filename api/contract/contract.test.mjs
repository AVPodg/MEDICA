import assert from 'node:assert/strict'
import { spawn } from 'node:child_process'
import { readFile } from 'node:fs/promises'
import { createServer } from 'node:net'
import { createRequire } from 'node:module'
import { dirname, resolve } from 'node:path'
import { after, before, test } from 'node:test'
import { setTimeout as delay } from 'node:timers/promises'
import { fileURLToPath } from 'node:url'
import { parse } from 'yaml'

const directory = dirname(fileURLToPath(import.meta.url))
const specificationPath = resolve(directory, '../openapi.yaml')
const specification = parse(await readFile(specificationPath, 'utf8'))
const require = createRequire(import.meta.url)
const prismPackagePath = require.resolve('@stoplight/prism-cli/package.json')
const prismPackage = JSON.parse(await readFile(prismPackagePath, 'utf8'))
const prismPath = resolve(dirname(prismPackagePath), prismPackage.bin.prism)
let mock
let baseUrl
let mockOutput = ''

function referenced(value) {
  if (!value?.$ref) return value
  return value.$ref.slice(2).split('/').reduce((entry, key) => entry[key], specification)
}

async function unusedPort() {
  const listener = createServer()
  await new Promise((resolve, reject) => {
    listener.once('error', reject)
    listener.listen(0, '127.0.0.1', resolve)
  })
  const port = listener.address().port
  await new Promise((resolve, reject) => listener.close(error => error ? reject(error) : resolve()))
  return port
}

before(async () => {
  const port = await unusedPort()
  baseUrl = `http://127.0.0.1:${port}`
  mock = spawn(process.execPath, [prismPath, 'mock', specificationPath, '--host', '127.0.0.1', '--port', String(port), '--errors'], {
    cwd: directory,
    stdio: ['ignore', 'pipe', 'pipe'],
  })
  mock.on('error', error => { mockOutput += error.message })
  for (const stream of [mock.stdout, mock.stderr]) {
    stream.on('data', chunk => { mockOutput = (mockOutput + chunk).slice(-6000) })
  }
  for (let attempt = 0; attempt < 100; attempt++) {
    if (mock.exitCode !== null) throw new Error(`Prism exited: ${mockOutput}`)
    try {
      const response = await fetch(`${baseUrl}/health`, { signal: AbortSignal.timeout(1000) })
      if (response.status === 200) return
    } catch {}
    await delay(100)
  }
  throw new Error(`Prism did not start: ${mockOutput}`)
}, { timeout: 20000 })

after(async () => {
  if (!mock || mock.exitCode !== null) return
  const stopped = new Promise(resolve => mock.once('exit', resolve))
  mock.kill()
  await stopped
})

function requestFor(path, pathItem, method, operation) {
  const url = new URL(path.replace('{id}', '1'), baseUrl)
  const parameterExamples = { from: '2030-01-07', to: '2030-04-01', medication: 'Тестовый препарат' }
  for (const rawParameter of [...(pathItem.parameters ?? []), ...(operation.parameters ?? [])]) {
    const parameter = referenced(rawParameter)
    if (parameter.in !== 'query' || !parameter.required) continue
    const valueSchema = referenced(parameter.schema)
    const value = parameter.example ?? valueSchema.example ?? valueSchema.default ?? parameterExamples[parameter.name] ?? 1
    url.searchParams.set(parameter.name, value)
  }
  const media = operation.requestBody?.content['application/json']
  const body = media ? Object.values(media.examples)[0].value : undefined
  return { url, options: { method: method.toUpperCase(), headers: {}, ...(body ? { body: JSON.stringify(body) } : {}) } }
}

test('заглушка возвращает каждый пример всех 43 операций с заявленным статусом', { timeout: 60000 }, async t => {
  let operations = 0
  let examples = 0
  for (const [path, pathItem] of Object.entries(specification.paths)) {
    for (const method of ['get', 'post', 'patch', 'delete']) {
      const operation = pathItem[method]
      if (!operation) continue
      operations++
      for (const [status, rawResponse] of Object.entries(operation.responses)) {
        const responseDefinition = referenced(rawResponse)
        const media = responseDefinition.content?.['application/json']
        const choices = media?.examples ?? { empty: { value: undefined } }
        for (const [name, rawExample] of Object.entries(choices)) {
          const expected = referenced(rawExample).value
          const { url, options } = requestFor(path, pathItem, method, operation)
          options.headers = { Accept: 'application/json', Prefer: `code=${status}, example=${name}` }
          if (options.body) options.headers['Content-Type'] = 'application/json'
          const response = await fetch(url, { ...options, signal: AbortSignal.timeout(5000) })
          const context = `${method.toUpperCase()} ${path}: ${status} ${name}`
          assert.equal(response.status, Number(status), `${context}: ${await response.clone().text()}`)
          if (expected === undefined) assert.equal(await response.text(), '', context)
          else assert.deepEqual(await response.json(), expected, context)
          examples++
        }
      }
    }
  }
  assert.equal(operations, 43)
  t.diagnostic(`Проверено операций — ${operations} и ${examples} ответов, включая 404, 422 и все конфликты 409.`)
})

test('заглушка отклоняет неверные типы, обязательные поля, время без зоны и границы чисел', async () => {
  const validBooking = specification.paths['/appointments'].post.requestBody.content['application/json'].examples.request.value
  const validClinical = specification.paths['/appointments/{id}/close'].post.requestBody.content['application/json'].examples.request.value
  const invalidBookings = [
    { ...validBooking, scheduledAt: '2030-01-15T10:00:00' },
    { ...validBooking, scheduledAt: '2030-02-30T10:00:00+03:00' },
    { ...validBooking, duration: 9 },
    { ...validBooking, duration: 241 },
    { ...validBooking, patientId: '1' },
    { ...validBooking, doctorId: 0 },
    { ...validBooking, status: 'completed' },
    { doctorId: 1 },
  ]
  const invalidClinical = [
    { ...validClinical, conclusion: '   ' },
    ...[{ dose: 0 }, { timesPerDay: 13 }, { days: 366 }, { unit: '' }].map(change => ({
      ...validClinical, prescriptions: [{ ...validClinical.prescriptions[0], ...change }],
    })),
  ]
  for (const [path, inputs] of [['/appointments', invalidBookings], ['/appointments/1/close', invalidClinical]]) {
    for (const body of inputs) {
      const response = await fetch(baseUrl + path, {
        method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body),
      })
      assert.equal(response.status, 422, JSON.stringify(body))
    }
  }
  for (const query of ['limit=0', 'limit=101', 'offset=-1', 'sort=unknown']) {
    const response = await fetch(`${baseUrl}/patients?${query}`)
    assert.equal(response.status, 422, query)
  }
})

test('заглушка принимает граничные длительности и назначения, Z и пустой список диагнозов', async () => {
  const booking = specification.paths['/appointments'].post.requestBody.content['application/json'].examples.request.value
  for (const duration of [10, 240]) {
    const response = await fetch(baseUrl + '/appointments', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ ...booking, duration, scheduledAt: '2030-01-15T07:00:00Z' }),
    })
    assert.equal(response.status, 201, await response.text())
  }
  const clinical = specification.paths['/appointments/{id}/close'].post.requestBody.content['application/json'].examples.request.value
  for (const prescription of [
    { dose: 0.01, timesPerDay: 1, days: 1 },
    { dose: 0.29, timesPerDay: 2, days: 5 },
    { dose: 999999.99, timesPerDay: 12, days: 365 },
  ]) {
    const response = await fetch(baseUrl + '/appointments/1/close', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ ...clinical, diagnoses: [], prescriptions: [{ ...clinical.prescriptions[0], ...prescription }] }),
    })
    assert.equal(response.status, 200, await response.text())
  }
})

test('HTTP-примеры четырёх ролей и совместимых маршрутов выполняются на заглушке', async t => {
  let requests = 0
  for (const role of ['patient', 'registrar', 'doctor', 'analyst', 'legacy']) {
    const source = await readFile(resolve(directory, `../examples/${role}.http`), 'utf8')
    for (const block of source.split(/^###.*$/m)) {
      const request = block.match(/^(GET|POST|PATCH|DELETE) \{\{baseUrl\}\}(.*)\r?\n([\s\S]*)/m)
      if (!request) continue
      const [, method, path, remainder] = request
      const [headerSection, ...bodySections] = remainder.trimStart().split(/\r?\n\s*\r?\n/)
      const headers = Object.fromEntries(headerSection.split(/\r?\n/).filter(Boolean).map(line => {
        const separator = line.indexOf(':')
        assert.ok(separator > 0, `Invalid header: ${line}`)
        return [line.slice(0, separator), line.slice(separator + 1).trim()]
      }))
      const body = bodySections.join('\n\n').trim() || undefined
      const response = await fetch(baseUrl + path.trim(), { method, headers, body })
      const selectedStatus = headers.Prefer?.match(/code=(\d+)/)?.[1]
      let expectedStatus = 200
      if (method === 'POST' && ['/self/register', '/self/appointments', '/appointments/register-and-book', '/appointments'].includes(path.trim())) expectedStatus = 201
      if (selectedStatus) expectedStatus = Number(selectedStatus)
      assert.equal(response.status, expectedStatus, `${role}: ${method} ${path}: ${await response.text()}`)
      requests++
    }
  }
  assert.ok(requests >= 20)
  t.diagnostic(`Выполнено запросов — ${requests} из пяти файлов примеров.`)
})
