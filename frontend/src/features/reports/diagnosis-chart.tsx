import { useState } from 'react'
import type { ReportResult } from '../../data/model'
import { Field } from '../../shared/ui'

export function DiagnosisChart({ result }: { result: ReportResult }) {
  const codes = [...new Set(result.rows.map(row => String(row[1])))]
  const [code, setCode] = useState(codes[0])
  const entries = result.rows.filter(row => row[1] === code).map(row => ({ month: String(row[0]), count: Number(row[3]) }))
  const maximum = Math.max(1, ...entries.map(entry => entry.count))
  return <div className="report-chart">
    <Field label="Диагноз на графике текущей страницы"><select value={code} onChange={event => setCode(event.target.value)}>{codes.map(item => <option key={item}>{item}</option>)}</select></Field>
    <div className="bar-chart" aria-label={'Визиты по месяцам · ' + code}>
      {entries.map(entry => <div key={entry.month} className="chart-column">
        <strong>{entry.count}</strong>
        <div className="chart-bar" style={{ height: Math.max(3, entry.count / maximum * 78) }} />
        <small>{entry.month}</small>
      </div>)}
    </div>
  </div>
}
