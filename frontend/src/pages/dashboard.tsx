import { ArrowDownRight, ArrowRight, ArrowUpRight, CalendarCheck, CalendarDays, CalendarX, ChartNoAxesCombined, Clock3, Plus, Stethoscope, UsersRound } from 'lucide-react'
import type { ClinicData, Role } from '../data/model'
import { currentDay, dateKey, dateLabel } from '../data/dates'
import { AgendaTable } from '../features/appointments/agenda'
import { Button } from '../shared/ui'

export function Dashboard({ data, role, onBook, onSchedule, onPatients, onClinical, onReports, onOpen }: {
  data: ClinicData; role: Role; onBook: () => void; onSchedule: () => void; onPatients: () => void
  onClinical: () => void; onReports: () => void; onOpen: (id: number) => void
}) {
  const today = currentDay()
  const visits = data.appointments.filter(visit => dateKey(visit.scheduledAt) === today)
    .sort((left, right) => Date.parse(left.scheduledAt) - Date.parse(right.scheduledAt))
  const scheduled = visits.filter(visit => visit.status === 'scheduled').length
  const completed = visits.filter(visit => visit.status === 'completed').length
  const cancelled = visits.filter(visit => visit.status === 'cancelled').length
  const metrics = [
    { label: 'Приёмы сегодня', value: visits.length, text: 'Все записи на сегодня', icon: CalendarDays, tone: 'blue' },
    { label: 'Запланированы', value: scheduled, text: 'Ожидают приёма', icon: Clock3, tone: 'violet' },
    { label: 'Завершены', value: completed, text: 'Приёмы состоялись', icon: CalendarCheck, tone: 'mint' },
    { label: 'Отменены', value: cancelled, text: 'Время освобождено', icon: CalendarX, tone: 'sand' },
  ]
  const primary = role === 'registrar' ? { label: 'Записать пациента', icon: Plus, run: onBook } :
    role === 'doctor' ? { label: 'Открыть приёмы', icon: Stethoscope, run: onClinical } :
    { label: 'Открыть отчёты', icon: ChartNoAxesCombined, run: onReports }
  const shortcuts = role === 'registrar' ? [
    { ...primary, caption: 'Выбрать врача и время', tone: 'blue' },
    { label: 'Найти пациента', caption: 'По номеру медкарты или ФИО', icon: UsersRound, run: onPatients, tone: 'violet' },
    { label: 'Открыть расписание', caption: 'Просмотреть записи по врачам', icon: CalendarDays, run: onSchedule, tone: 'mint' },
  ] : role === 'doctor' ? [
    { ...primary, caption: 'Оформить результаты визита', tone: 'blue' },
    { label: 'История пациентов', caption: 'Найти карточку пациента', icon: UsersRound, run: onPatients, tone: 'violet' },
    { label: 'Открыть расписание', caption: 'Посмотреть записи на день', icon: CalendarDays, run: onSchedule, tone: 'mint' },
  ] : [
    { ...primary, caption: 'Нагрузка, динамика и выборки', tone: 'blue' },
    { label: 'Открыть расписание', caption: 'Посмотреть записи на день', icon: CalendarDays, run: onSchedule, tone: 'mint' },
  ]
  const percentComplete = visits.length ? Math.round(completed / visits.length * 100) : 0
  return <div className="dashboard stack">
    <section className="hero">
      <div className="hero-pattern" aria-hidden="true" />
      <div className="hero-copy">
        <div className="hero-date"><CalendarDays size={15} />{dateLabel(today, { weekday: 'long', day: 'numeric', month: 'long' })}</div>
        <h1>{role === 'doctor' ? 'Кабинет врача' : role === 'analyst' ? 'Аналитика клиники' : 'Обзор клиники'}</h1>

      </div>
      <Button variant="light" onClick={primary.run}><primary.icon size={18} />{primary.label}</Button>
    </section>
    <div className="metrics">
      {metrics.map(({ label, value, text, icon: Icon, tone }) => <article className="metric panel" key={label}>
        <div className="metric-top"><span>{label}</span><span className={'tile-icon tone-' + tone}><Icon size={18} /></span></div>
        <strong className="metric-value">{value}</strong>
        <small>{text}</small>
      </article>)}
    </div>
    <div className="dashboard-grid">
      <section className="panel agenda-panel">
        <header className="panel-header"><div><h2>Расписание на сегодня</h2><p>{dateLabel(today, { day: 'numeric', month: 'long' })} · время московское</p></div>
          <Button variant="secondary" onClick={onSchedule}>Расписание<ArrowRight size={16} /></Button>
        </header>
        <AgendaTable visits={visits.slice(0, 5)} data={data} onOpen={onOpen} />
        {visits.length > 5 && <div className="panel-footer"><button className="text-button" onClick={onSchedule}>Все приёмы на сегодня <ArrowDownRight size={15} /></button></div>}
      </section>
      <aside className="dashboard-aside">
        <section className="panel shortcuts">
          <h2>Быстрые действия</h2>
          {shortcuts.map(({ label, caption, icon: Icon, run, tone }) => <button key={label} className="shortcut" onClick={run}>
            <span className={'tile-icon tone-' + tone}><Icon size={18} /></span>
            <span><strong>{label}</strong><small>{caption}</small></span><ArrowUpRight size={16} />
          </button>)}
        </section>
        <section className="panel day-progress">
          <div className="progress-title"><h2>Итоги дня</h2><strong>{percentComplete}%</strong></div>
          <progress aria-label="Доля завершённых приёмов" value={completed} max={visits.length || 1} />
          <p>Завершено {completed} из {visits.length} приёмов</p>
        </section>
      </aside>
    </div>
  </div>
}
