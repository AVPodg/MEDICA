import type { ReportId, ReportResult } from '../../data/model'

export function saveCsv(reportId: ReportId, result: ReportResult) {
  const lines = [result.columns, ...result.rows].map(row => row.map(value => {
    const cell = String(value ?? '')
    const safeCell = typeof value === 'string' && /^[\s]*[=+@-]/.test(cell) ? "'" + cell : cell
    return '"' + safeCell.replaceAll('"', '""') + '"'
  }).join(';')).join('\r\n')
  const url = URL.createObjectURL(new Blob(['\ufeff', lines], { type: 'text/csv;charset=utf-8' }))
  const link = document.createElement('a')
  link.href = url
  link.download = reportId + '.csv'
  link.click()
  window.setTimeout(() => URL.revokeObjectURL(url), 1000)
}
