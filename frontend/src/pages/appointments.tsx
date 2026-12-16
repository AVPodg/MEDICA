import { useState } from 'react'
import { CalendarDays, ChevronLeft, ChevronRight, Plus, Search } from 'lucide-react'
import type { Appointment, ClinicData, Status } from '../data/model'
import { statuses } from '../data/model'
import { currentDay, dateKey, dateLabel, shiftDay } from '../data/dates'
import { AgendaTable } from '../features/appointments/agenda'
import { Button, Field, Heading } from '../shared/ui'

export function Appointments({ data, day, onDay, clinical, canBook, onBook, onOpen }: {
  data: ClinicData; day: string; onDay: (day: string) => void; clinical: boolean; canBook: boolean
  onBook: () => void; onOpen: (id: number) => void
}) {
  const [doctor, setDoctor] = useState(0)
  const [status, setStatus] = useState<Status | ''>(clinical ? 'scheduled' : '')
  const [period, setPeriod] = useState<'day' | 'week'>('day')
  const [search, setSearch] = useState('')
  const [ascending, setAscending] = useState(true)
  const end = shiftDay(day, period === 'week' ? 6 : 0)
  const query = search.trim().toLocaleLowerCase('ru')
  const patientIds = new Set(data.patients.filter(patient =>
    (patient.fullName + ' ' + patient.recordNumber).toLocaleLowerCase('ru').includes(query)
  ).map(patient => patient.id))
  const matching = data.appointments.filter(visit =>
    (!doctor || visit.doctorId === doctor) && (!status || visit.status === status) &&
    (!query || patientIds.has(visit.patientId))
  )
  const visits = matching.filter(visit => {
    const visitDay = dateKey(visit.scheduledAt)
    return visitDay >= day && visitDay <= end
  }).sort((left, right) => (ascending ? 1 : -1) * (Date.parse(left.scheduledAt) - Date.parse(right.scheduledAt) || left.id - right.id))
  const step = period === 'week' ? 7 : 1
  const start = Date.parse(day + 'T00:00:00+03:00')
  let nearest: Appointment | undefined
  if (!visits.length) {
    let shortest = Infinity
    for (const visit of matching) {
      const distance = Math.abs(Date.parse(visit.scheduledAt) - start)
      if (distance < shortest) {
        nearest = visit
        shortest = distance
      }
    }
  }

  function resetFilters() {
    setDoctor(0)
    setStatus(clinical ? 'scheduled' : '')
    setSearch('')
  }

  const nearestDay = nearest && dateKey(nearest.scheduledAt)

  return <div className="stack">
    <Heading title={clinical ? 'Приём врача' : 'Расписание'} description={clinical
      ? 'Выберите приём, чтобы открыть историю и оформить результаты.'
      : canBook ? 'Найдите запись, перенесите её или запишите пациента на приём.' : 'Просмотр расписания по врачам, пациентам и статусам.'}
      action={canBook && <Button onClick={onBook}><Plus size={18} />Записать пациента</Button>} />
    <section className="panel">
      <div className="schedule-tools">
        <div className="date-nav">
          <Button variant="secondary" className="icon-btn" aria-label="Предыдущий период" onClick={() => onDay(shiftDay(day, -step))}><ChevronLeft size={18} /></Button>
          <label className="date-input"><CalendarDays size={17} /><input type="date" aria-label="Дата расписания" value={day} onChange={event => event.target.value && onDay(event.target.value)} /></label>
          <Button variant="secondary" className="icon-btn" aria-label="Следующий период" onClick={() => onDay(shiftDay(day, step))}><ChevronRight size={18} /></Button>
          <Button variant="ghost" onClick={() => onDay(currentDay())}>Сегодня</Button>
        </div>
        <div className="segmented">
          <Button variant="ghost" className={period === 'day' ? 'selected' : ''} aria-pressed={period === 'day'} onClick={() => setPeriod('day')}>День</Button>
          <Button variant="ghost" className={period === 'week' ? 'selected' : ''} aria-pressed={period === 'week'} onClick={() => setPeriod('week')}>7 дней</Button>
        </div>
      </div>
      <div className="filter-grid">
        <Field label="Пациент"><div className="input-icon"><Search size={16} /><input type="search" value={search} onChange={event => setSearch(event.target.value)} placeholder="ФИО или номер карты" /></div></Field>
        <Field label="Врач"><select value={doctor} onChange={event => setDoctor(Number(event.target.value))}>
          <option value={0}>Все врачи</option>
          {data.doctors.map(item => <option key={item.id} value={item.id}>{item.fullName}</option>)}
        </select></Field>
        <Field label="Статус"><select value={status} onChange={event => setStatus(event.target.value as Status | '')}>
          <option value="">Все статусы</option>
          {Object.entries(statuses).map(([id, label]) => <option key={id} value={id}>{label}</option>)}
        </select></Field>
      </div>
      <header className="panel-header compact-header"><div><h2>{period === 'day' ? dateLabel(day) : dateLabel(day, { day: 'numeric', month: 'long' }) + ' — ' + dateLabel(end)}</h2><p>Записей в выборке: {visits.length} · МСК</p></div>
        {(doctor !== 0 || search || status !== (clinical ? 'scheduled' : '')) &&
          <Button variant="secondary" onClick={resetFilters}>Сбросить фильтры</Button>}
      </header>
      {nearestDay && <div className="panel-header">
        <Button variant="secondary" onClick={() => onDay(nearestDay)}>
          К ближайшему приёму · {dateLabel(nearestDay)}
        </Button>
      </div>}
      <AgendaTable key={[day, period, search, doctor, status].join('/')} visits={visits} data={data} onOpen={onOpen} showDate={period === 'week'}
        sort={() => setAscending(!ascending)} direction={ascending ? 'ascending' : 'descending'} />
    </section>
  </div>
}
