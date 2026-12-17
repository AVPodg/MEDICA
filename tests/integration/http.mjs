import { execFileSync } from 'node:child_process'
import { readFileSync } from 'node:fs'
import { compose, verifyConfig } from '../ci/stack.mjs'

verifyConfig()
try {
  compose('up', '-d', '--build', '--wait', 'api')
  const url = 'http://' + compose('port', 'api', '8000')
  for (const [suite, fixtures] of [
    ['SelfContract', []], ['DirectoryContract', []], ['BookingContract', []],
    ['PostgresReports', ['legacy', 'reports']], ['ClinicalContract', ['legacy', 'clinical']],
  ]) {
    const sql = ['TRUNCATE specialty, patient, diagnosis RESTART IDENTITY CASCADE;',
      ...fixtures.map(name => readFileSync(new URL('./api/testdata/' + name + '.sql', import.meta.url), 'utf8'))]
    compose('exec', '-T', 'db', 'psql', '-U', 'medica_migrator', '-d', 'medica',
      '-v', 'ON_ERROR_STOP=1', '-c', sql.join('\n'))
    execFileSync('go', ['-C', 'tests', 'test', '-v', '-count=1', './integration/api', '-run', '^Test' + suite + '$'],
      { stdio: 'inherit', env: { ...process.env, MEDICA_TEST_API_URL: url } })
  }
} finally {
  compose('down', '--volumes', '--rmi', 'local')
}
