import { useState } from 'react'
import type { FormEvent } from 'react'
import { Activity, CalendarDays, ChartNoAxesCombined, ClipboardList, Download, FileClock, FileHeart, ListFilter, Pill, TrendingUp, UserRoundMinus } from 'lucide-react'
import type { ClinicData, ReportFilters, ReportId, ReportResult } from '../data/model'
import { errorMessage, reportPageSize } from '../data/model'
import { atClinicTime, clockTime, currentDay, shiftDay } from '../data/dates'
import { gateway, isDemo } from '../data/gateway'
import { reportCatalog } from '../data/reports'
import { presentReport } from '../data/report-response'
import { Alert, Button, DataTable, Empty, Field, Heading, fieldNumber, fieldText } from '../components/ui'

const icons = {
  'weekly-workload': ChartNoAxesCombined, 'monthly-diagnoses': TrendingUp,
  'doctor-schedule': CalendarDays, 'patient-history': FileHeart,
  'without-booking': UserRoundMinus, 'without-conclusion': FileClock,
  'frequent-diagnoses': Activity, 'prescriptions': Pill,
}

function defaultPeriod(id: ReportId, today: string) {
  const [year, month] = today.split('-').map(Number)
  const from = id === 'monthly-diagnoses'
    ? new Date(Date.UTC(year, month - 3, 1)).toISOString().slice(0, 10)
    : new Date(Date.UTC(year, month - 1, 1)).toISOString().slice(0, 10)
  const to = id === 'monthly-diagnoses'
    ? new Date(Date.UTC(year, month, 0)).toISOString().slice(0, 10)
    : today
  return { from, to }
}

export function ReportsPage({ data }: { data: ClinicData }) {
  const [reportId, setReportId] = useState<ReportId>('weekly-workload')
  return <div className="stack">
    <Heading title="Отчёты" description="Нагрузка поликлиники, динамика диагнозов и выборки по приёмам." />
    <div className="report-layout">
      <section className="panel report-menu" aria-label="Виды отчётов">
        <h2>Виды отчётов</h2>
        {(Object.keys(reportCatalog) as ReportId[]).map(id => {
          const Icon = icons[id]
          return <button key={id} onClick={() => setReportId(id)} className={id === reportId ? 'active' : ''} aria-pressed={id === reportId}>
            <Icon size={18} /><span>{reportCatalog[id].title}</span>
          </button>
        })}
      </section>
      <ReportWorkspace key={reportId} reportId={reportId} data={data} />
    </div>
  </div>
}

function ReportWorkspace({ reportId, data }: { reportId: ReportId; data: ClinicData }) {
  const [result, setResult] = useState<ReportResult>()
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const [filters, setFilters] = useState<ReportFilters>({})
  const [offset, setOffset] = useState(0)
  const report = reportCatalog[reportId]
  const today = currentDay()
  const { from, to } = defaultPeriod(reportId, today)
  const has = (filter: keyof ReportFilters) => report.filters.includes(filter)

  const [range, setRange] = useState({ from, to })

  function changeRange(from: string, to: string) {
    setRange({ from, to })
    setResult(undefined)
    setError('')
  }

  async function loadReport(filters: ReportFilters, offset: number) {
    setError('')
    setBusy(true)
    try {
      const response = await gateway.report(reportId, filters, offset)
      setResult(isDemo ? response : presentReport(reportId, response, data))
      setOffset(offset)
    } catch (reason) {
      setError(errorMessage(reason))
    } finally {
      setBusy(false)
    }
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const form = new FormData(event.currentTarget)
    const filters: ReportFilters = {}
    if (has('from')) filters.from = fieldText(form, 'from')
    if (has('to')) filters.to = fieldText(form, 'to')
    if (has('doctorId')) filters.doctorId = fieldNumber(form, 'doctorId')
    if (has('patientId')) filters.patientId = fieldNumber(form, 'patientId')
    if (has('specialtyId')) filters.specialtyId = fieldNumber(form, 'specialtyId')
    if (has('medication')) filters.medication = fieldText(form, 'medication')
    if (has('minimum')) filters.minimum = fieldNumber(form, 'minimum')
    if (has('asOf')) {
      const [day, time] = fieldText(form, 'asOf').split('T')
      filters.asOf = atClinicTime(day, time)
    }
    setResult(undefined)
    setError('')
    if (filters.from && filters.to && filters.from > filters.to) {
      setError('Начало периода не может быть позже окончания.')
      return
    }
    setFilters(filters)
    await loadReport(filters, 0)
  }

  return <section className="panel report-workspace">
    <header className="panel-header"><div><h2>{report.title}</h2><p>{report.description}</p></div><span className="tile-icon tone-blue"><ListFilter size={19} /></span></header>
    <form className="report-form" onSubmit={submit} onChange={() => { setResult(undefined); setError('') }}>
      {has('from') && has('to') && <div className="period-options">
        <Button variant="secondary" disabled={busy} onClick={() => changeRange(shiftDay(today, -6), today)}>За 7 дней</Button>
        <Button variant="secondary" disabled={busy} onClick={() => changeRange(today.slice(0, 7) + '-01', today)}>С начала месяца</Button>
        <Button variant="ghost" disabled={busy} onClick={() => changeRange(from, to)}>Исходный период</Button>
      </div>}
      <fieldset disabled={busy} className="report-fields">
        {has('from') && <Field label={reportId === 'weekly-workload' ? 'Начало диапазона недель' : 'Дата начала'}><input type="date" name="from" value={range.from} onChange={event => changeRange(event.target.value, range.to)} required /></Field>}
        {has('to') && <Field label={reportId === 'weekly-workload' ? 'Конец диапазона недель' : 'Дата окончания'}><input type="date" name="to" value={range.to} onChange={event => changeRange(range.from, event.target.value)} required /></Field>}
        {has('specialtyId') && <Field label="Специальность"><select name="specialtyId" required defaultValue={data.specialties[0]?.id ?? ''}>
          <option value="">Выберите специальность</option>
          {data.specialties.map(item => <option value={item.id} key={item.id}>{item.name}</option>)}
        </select></Field>}
        {has('doctorId') && <Field label="Врач"><select name="doctorId" required defaultValue="">
          <option value="">Выберите врача</option>
          {data.doctors.map(item => <option value={item.id} key={item.id}>{item.fullName}</option>)}
        </select></Field>}
        {has('patientId') && <Field label="Пациент"><select name="patientId" required defaultValue="">
          <option value="">Выберите пациента</option>
          {data.patients.map(item => <option value={item.id} key={item.id}>{item.fullName} · {item.recordNumber}</option>)}
        </select></Field>}
        {has('medication') && <Field label="Препарат"><input name="medication" placeholder="Точное название препарата" required pattern=".*\S.*" /></Field>}
        {has('minimum') && <Field label="Минимум визитов"><input name="minimum" type="number" min={1} required defaultValue={1} /></Field>}
        {has('asOf') && <Field label="Контрольный момент, МСК"><input name="asOf" type="datetime-local" required defaultValue={today + 'T' + clockTime(new Date().toISOString())} /></Field>}
      </fieldset>
      <p className="field-note">{reportId === 'weekly-workload'
        ? 'Показаны полные недели, в которые попадают выбранные даты. Недельная сводка обновляется после загрузки партии данных.'
        : has('from') ? 'Обе даты входят в период. Время московское.' : 'Время московское.'}</p>
      <Button type="submit" disabled={busy}><ClipboardList size={17} />{busy ? 'Выполняется…' : 'Сформировать отчёт'}</Button>
      {error && <Alert message={error} />}
    </form>
    {result ? <div className="report-results" aria-live="polite">
      <header className="panel-header"><div><h2>Результаты</h2><p>Всего строк: {result.total} · на странице: {result.rows.length}</p></div>
        {!!result.rows.length && <Button variant="secondary" onClick={() => saveCsv(reportId, result)}><Download size={16} />CSV страницы</Button>}
      </header>
      {reportId === 'monthly-diagnoses' && !!result.rows.length && <DiagnosisChart key={offset} result={result} />}
      <DataTable columns={result.columns.map((label, index) => ({ label: label + (result.columns.indexOf(label) < index ? ' ' + (index + 1) : '') }))}
        pageSize={reportPageSize}
        rows={result.rows.map((row, index) => ({ key: index, cells: row.map(value => value ?? '—') }))}
        emptyTitle="По этим параметрам ничего не найдено" emptyBody="Выберите другой период или измените фильтры." />
      {result.total > reportPageSize && <div className="pagination">
        <Button variant="secondary" disabled={busy || offset === 0} onClick={() => void loadReport(filters, offset - reportPageSize)}>Назад</Button>
        <span>Страница {offset / reportPageSize + 1} из {Math.ceil(result.total / reportPageSize)}</span>
        <Button variant="secondary" disabled={busy || offset + reportPageSize >= result.total} onClick={() => void loadReport(filters, offset + reportPageSize)}>Далее</Button>
      </div>}
    </div> : <Empty title={busy ? 'Формируем отчёт' : 'Результаты появятся здесь'} body={busy ? 'Подождите завершения запроса.' : 'Установите нужные фильтры и сформируйте отчёт.'} />}
  </section>
}

function DiagnosisChart({ result }: { result: ReportResult }) {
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

function saveCsv(reportId: ReportId, result: ReportResult) {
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
