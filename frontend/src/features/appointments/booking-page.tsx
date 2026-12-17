import { useEffect, useState } from 'react'
import { Brain, CalendarDays, ChevronLeft, ChevronRight, CircleUserRound, Clock3, Eye, HeartPulse, Moon, Search, Stethoscope, Sun, Sunrise, UserRound } from 'lucide-react'
import type { Appointment, Card, ClinicData, Slot } from '../../data/model'
import { atClinicTime, currentDay, dateLabel, shiftDay } from '../../data/dates'
import { Alert, Empty } from '../../shared/ui'
import { selfGateway } from '../../data/gateway'
import { errorMessage } from '../../data/model'

type BookingProps = {
  data: ClinicData
  onSelect: (slot: Slot) => void
  onRecords: () => void
  card: Card
  moving?: Appointment
  refresh: number
}

function halfHourSlots(hour: number) {
  return Array.from({ length: 8 }, (_, index) => {
    const hours = String(hour + Math.floor(index / 2)).padStart(2, '0')
    return hours + (index % 2 ? ':30' : ':00')
  })
}

const periods = [
  { title: 'Утро', slots: halfHourSlots(8), icon: Sunrise },
  { title: 'День', slots: halfHourSlots(12), icon: Sun },
  { title: 'Вечер', slots: halfHourSlots(16), icon: Moon },
]

function specialtyIcon(name: string) {
  if (/кардио/i.test(name)) return HeartPulse
  if (/невро/i.test(name)) return Brain
  if (/офтальм/i.test(name)) return Eye
  return Stethoscope
}

function firstDay() {
  const today = currentDay()
  return Date.now() >= Date.parse(atClinicTime(today, '19:30')) ? shiftDay(today, 1) : today
}

export function BookingPage({ data, onSelect, onRecords, card, moving, refresh }: BookingProps) {
  const [query, setQuery] = useState('')
  const [selectedId, setSelectedId] = useState(0)
  const [doctorId, setDoctorId] = useState(0)
  const [day, setDay] = useState(firstDay)
  const [start, setStart] = useState(firstDay)
  const [now, setNow] = useState(Date.now)
  useEffect(() => {
    const timer = window.setInterval(() => setNow(Date.now()), 30000)
    return () => window.clearInterval(timer)
  }, [])

  const active = data.doctors.filter(item => item.active && (!moving || item.id === moving.doctorId))
  const specialties = data.specialties.filter(item => active.some(doc => doc.specialtyId === item.id))
  const visible = specialties.filter(item => item.name.toLowerCase().includes(query.trim().toLowerCase()))
  const specialty = visible.find(item => item.id === selectedId) ?? visible[0]
  const doctors = active.filter(item => item.specialtyId === specialty?.id)
  const doctor = doctors.find(item => item.id === doctorId) ?? doctors[0]
  const days = Array.from({ length: 7 }, (_, index) => shiftDay(start, index))
  const [results, setResults] = useState<{ key: string; slots: string[]; error?: string }>()
  const selectedDoctor = doctor?.id
  const key = [selectedDoctor, day, moving?.id, refresh].join('/')
  useEffect(() => {
    if (!selectedDoctor) return
    let cancelled = false
    selfGateway.slots(card, selectedDoctor, day, moving?.id).then(slots => {
      if (!cancelled) setResults({ key, slots })
    }).catch(error => {
      if (!cancelled) setResults({ key, slots: [], error: errorMessage(error) })
    })
    return () => { cancelled = true }
  }, [selectedDoctor, day, moving?.id, refresh, card, key, now])

  const firstMonth = dateLabel(start, { month: 'long' })
  const lastMonth = dateLabel(days[6], { month: 'long', year: 'numeric' })
  const monthLabel = start.slice(0, 7) === days[6].slice(0, 7) ? lastMonth : firstMonth + ' – ' + lastMonth

  const current = results?.key === key ? results : undefined
  const available = new Set(current?.slots.filter(time => {
    const start = Date.parse(atClinicTime(day, time))
    return start > now && (!moving || start !== Date.parse(moving.scheduledAt))
  }))
  const earliest = available.values().next().value

  function selectTime(time: string) {
    onSelect({ day, time, doctorId: doctor.id, specialtyId: specialty.id })
  }

  function showWeek(next: string) {
    const first = next < currentDay() ? currentDay() : next
    setStart(first)
    setDay(first)
  }

  return <section className="booking">
    <div className="booking-title">
      <h1>{moving ? 'Перенести приём' : 'Запись к врачу'}</h1>
      <button onClick={onRecords}><CircleUserRound size={20} />Мои записи<ChevronRight size={16} /></button>
    </div>
    {!specialties.length ? <div className="panel setup">
      <Empty title="Нет врачей для записи" body="Сейчас нет действующих врачей. Обратитесь в регистратуру." />
    </div> : <div className="booking-grid">
      <aside className="panel specialties">
        <h2>Специальность</h2>
        {!moving && <label><Search size={18}/><input aria-label="Поиск специальности" type="search" placeholder="Поиск специальности" value={query} onChange={event => setQuery(event.target.value)} /></label>}
        {visible.map(item => {
          const Icon = specialtyIcon(item.name)
          return <button key={item.id} aria-pressed={item === specialty} onClick={() => { setSelectedId(item.id); setDoctorId(0) }}>
            <Icon size={21}/>{item.name}<ChevronRight size={16}/>
          </button>
        })}
        {!visible.length && <p>Специальность не найдена</p>}
        {doctor && current && !current.error && <div className="first-slot">
          <small>{dateLabel(day, { day: 'numeric', month: 'long', weekday: 'long' })}</small>
          {earliest ? <button onClick={() => selectTime(earliest)}>
            <Clock3 size={20}/>Первое свободное время<strong>{earliest}</strong>
          </button> : <p>На этот день свободных интервалов нет. Выберите другую дату.</p>}
        </div>}
      </aside>
      {doctor ? <div className="panel timetable">
        <div className="doctor-line">
          <span><UserRound size={29}/></span>
          <div><small>{specialty.name}</small>
            <label>
              <select disabled={!!moving} aria-label="Выбрать врача" value={doctor.id} onChange={event => setDoctorId(Number(event.target.value))}>
                {doctors.map(item => <option key={item.id} value={item.id}>{item.fullName} · {item.licenseNumber}</option>)}
              </select>
            </label>
          </div>
        </div>
        <div className="calendar-title">
          <h2>{monthLabel}</h2>
          <label><CalendarDays size={17}/>Выбрать дату<input aria-label="Выбрать дату" type="date" min={currentDay()} max="9999-12-25" value={day}
            onChange={event => { if (event.target.value && event.target.validity.valid) showWeek(event.target.value) }}/></label>
        </div>
        <div className="date-strip">
          <button aria-label="Предыдущая неделя" disabled={start <= currentDay()} onClick={() => showWeek(shiftDay(start, -7))}><ChevronLeft /></button>
          {days.map(date => <button key={date} aria-pressed={date === day} aria-label={dateLabel(date)} onClick={() => setDay(date)}>
            {dateLabel(date, { weekday: 'short' })}<strong>{date.slice(-2)}</strong>
          </button>)}
          <button aria-label="Следующая неделя" disabled={start > "9999-12-18"} onClick={() => showWeek(shiftDay(start, 7))}><ChevronRight /></button>
        </div>
        <div className="time-title"><h2>Выберите время</h2><small><Clock3 size={15}/>Московское время</small></div>
        {!current && <p role="status">Проверяем время…</p>}
        {current?.error && <Alert message={current.error} />}
        {periods.map(({ title, slots, icon: Icon }) => <div className="times" key={title}>
          <span><Icon size={18}/>{title}</span>
          {slots.map(time => <button key={time} disabled={!available.has(time)} onClick={() => selectTime(time)}>{time}</button>)}
        </div>)}
        <p>Длительность приёма — {moving?.duration ?? 30} мин. Серым отмечено недоступное время.</p>
      </div> : <div className="panel"><Empty title="Нет совпадений" body="Попробуйте другое название специальности." /></div>}
    </div>}
  </section>
}
