import assert from 'node:assert/strict'
import { execFileSync } from 'node:child_process'
import { randomUUID } from 'node:crypto'

const project = 'medica-check-' + randomUUID()
const environment = {
  ...process.env,
  MEDICA_DATABASE_DSN: '',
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

export function compose(...args) {
  const options = ['compose', '--progress', 'quiet', '-f', 'compose.yml', '--env-file', '.env.example', '-p', project, '--profile', 'web']
  return execFileSync('docker', [...options, ...args], { encoding: 'utf8', env: environment }).trim()
}

export function verifyConfig() {
  const { api, migrate } = JSON.parse(compose('config', '--format', 'json')).services
  assert.equal(api.environment.MEDICA_DATABASE_DSN, '')
  const expected = { PGHOST: 'db', PGPORT: '5432', PGDATABASE: 'medica' }
  for (const key of Object.keys(expected)) {
    assert.equal(api.environment[key], expected[key])
    assert.equal(migrate.environment[key], expected[key])
  }
  assert.equal(api.environment.PGUSER, environment.DB_APP_USER)
  assert.equal(migrate.environment.PGUSER, environment.DB_MIGRATION_USER)
}
