import { useEffect, useMemo, useState } from 'react'
import { CalendarDays, CreditCard, LogOut } from 'lucide-react'
import type { Page } from '../../app/navigation'
import { atClinicTime, currentDay, fullTime } from '../../data/dates'
import { isDemo, selfGateway } from '../../data/gateway'
import type { Appointment, Card, ClinicData, Patient, Slot } from '../../data/model'
import { byId, ClinicError, errorMessage } from '../../data/model'
import { ActionForm, Alert, Badge, Button, Dialog, Empty, Field, fieldText } from '../../shared/ui'
import { BookingPage } from '../appointments/booking-page'

type PortalProps = { data: ClinicData; page: Page; goTo: (page: Page) => void }

function OpenCard({ onOpen }: { onOpen: (patient: Patient) => void }) {
  const [creating, setCreating] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  async function submit(form: FormData) {
    setBusy(true)
    setError('')
    try {
      const birthDate = fieldText(form, 'birthDate')
      const patient = creating
        ? await selfGateway.register({ fullName: fieldText(form, 'fullName'), birthDate, phone: fieldText(form, 'phone') })
        : await selfGateway.identify({ recordNumber: fieldText(form, 'recordNumber'), birthDate })
      onOpen(patient)
    } catch (reason) {
      setError(reason instanceof ClinicError && reason.code === 'not_found'
        ? 'Проверьте номер медкарты и дату рождения.' : errorMessage(reason))
    } finally { setBusy(false) }
  }
  return <section className="panel card-entry stack">
    <div className="card-title"><CreditCard size={30} /><h1>Медкарта пациента</h1></div>
    <div className="tabs">
      {['У меня есть медкарта', 'Создать медкарту'].map((name, i) =>
        <button key={name} disabled={busy} aria-pressed={creating === !!i} className={creating === !!i ? 'active' : ''}
          onClick={() => { setCreating(!!i); setError('') }}>{name}</button>)}
    </div>
    <form key={String(creating)} className="stack" autoComplete="off" onSubmit={event => {
      event.preventDefault()
      if (!busy) void submit(new FormData(event.currentTarget))
    }}>
      {creating ? <Field label="ФИО"><input name="fullName" required maxLength={200} pattern=".*\S.*" /></Field>
        : <Field label="Номер медкарты"><input name="recordNumber" required maxLength={20} placeholder="МК-0001" pattern=".*\S.*" /></Field>}
      <Field label="Дата рождения"><input name="birthDate" type="date" required max={currentDay()} /></Field>
      {creating && <Field label="Телефон (необязательно)"><input name="phone" type="tel" maxLength={20} /></Field>}
      {error && <Alert message={error} />}
      <Button type="submit" disabled={busy}>{busy ? 'Подождите…' : creating ? 'Создать и открыть' : 'Открыть медкарту'}</Button>
      <small>Учебный режим. Используйте вымышленные данные.{isDemo && !creating && ' Пример для входа — МК-0041, 12.04.1986.'}</small>
    </form>
  </section>
}

export function PatientPortal(props: PortalProps) {
  const [patient, setPatient] = useState<Patient>()
  const card = useMemo(() => patient && ({ recordNumber: patient.recordNumber, birthDate: patient.birthDate }), [patient])
  if (!patient || !card) return <OpenCard onOpen={setPatient} />
  return <div className="stack">
    <section className="panel card-bar">
      <div><strong>{patient.fullName}</strong> · Медкарта <strong>{card.recordNumber}</strong>
        <small>Сохраните номер для следующего входа.</small></div>
      <Button variant="secondary" onClick={() => { setPatient(undefined); props.goTo('overview') }}><LogOut size={16}/>Выйти</Button>
    </section>
    <PatientVisits {...props} card={card} />
  </div>
}

function PatientVisits({ card, data, page, goTo }: PortalProps & { card: Card }) {
  const [visits, setVisits] = useState<Appointment[]>()
  const [moving, setMoving] = useState<Appointment>()
  const [cancel, setCancel] = useState<Appointment>()
  const [slot, setSlot] = useState<Slot>()
  const [refresh, setRefresh] = useState(0)
  const [message, setMessage] = useState('')
  const [error, setError] = useState('')
  const [now, setNow] = useState(Date.now)
  useEffect(() => {
    const timer = window.setInterval(() => setNow(Date.now()), 30000)
    return () => window.clearInterval(timer)
  }, [])
  useEffect(() => {
    setError('')
    setSlot(undefined)
    setCancel(undefined)
    if (page !== 'my-visits') return
    setMoving(undefined)
    setVisits(undefined)
    let stale = false
    selfGateway.visits(card).then(items => {
      if (!stale) setVisits(items.sort((a, b) => Date.parse(a.scheduledAt) - Date.parse(b.scheduledAt)))
    }).catch(reason => { if (!stale) setError(errorMessage(reason)) })
    return () => { stale = true }
  }, [page, card, refresh])

  useEffect(() => {
    if (!message) return
    const timeout = window.setTimeout(() => setMessage(''), 6500)
    return () => window.clearTimeout(timeout)
  }, [message])

  const upcoming = (v: Appointment) => v.status === 'scheduled' && Date.parse(v.scheduledAt) > now
  const future = visits?.filter(upcoming) ?? []
  const history = visits?.filter(v => !upcoming(v)).reverse() ?? []
  const doctor = byId(data.doctors, slot?.doctorId ?? 0)
  const start = slot && atClinicTime(slot.day, slot.time)

  async function save(form: FormData) {
    setMessage('')
    try {
      if (cancel) await selfGateway.cancel(card, cancel.id)
      else if (start && slot) {
        if (moving) await selfGateway.move(card, moving.id, start)
        else await selfGateway.book(card, slot.doctorId, start, fieldText(form, 'complaint'))
      } else return
      setMessage(cancel ? 'Приём отменён' : moving ? 'Приём перенесён' : 'Вы записаны на приём')
      setMoving(undefined)
      goTo('my-visits')
    } catch (reason) {
      if (!(reason instanceof ClinicError) || !['doctor_busy', 'patient_busy', 'invalid_status', 'inactive_doctor', 'validation_error'].includes(reason.code)) throw reason
      setMessage(errorMessage(reason) + (reason.code === 'patient_busy' ? ' Выберите другое время.' : ''))
    }
    setRefresh(n => n + 1)
  }

  function row(visit: Appointment) {
    const doc = byId(data.doctors, visit.doctorId)
    return <article className="panel visit-line" key={visit.id}>
      <div><strong>{fullTime(visit.scheduledAt)}</strong><small>{visit.duration} мин · Москва</small></div>
      <div><strong>{doc?.fullName}</strong><small>{byId(data.specialties, doc?.specialtyId ?? 0)?.name}</small></div>
      <Badge status={visit.status} />
      {upcoming(visit) && <div className="visit-buttons">
        {doc?.active && <Button variant="secondary" onClick={() => {
          setMoving(visit); setMessage(''); goTo('overview')
        }}>Перенести</Button>}
        <Button variant="ghost" onClick={() => setCancel(visit)}>Отменить</Button>
      </div>}
    </article>
  }

  return <>
    {message && <div className="info-box" role="status">{message}</div>}
    {page === 'my-visits' ? <>
      <div className="booking-title"><h1>Мои записи</h1>
        <Button onClick={() => { setMessage(''); goTo('overview') }}><CalendarDays size={18}/>Записаться</Button></div>
      {error ? <><Alert message={error}/><Button onClick={() => setRefresh(n => n + 1)}>Повторить</Button></>
        : !visits ? <p>Загружаем записи…</p> : <>
          <h2>Предстоящие приёмы</h2>
          {future.length ? future.map(row) : <div className="panel"><Empty title="Нет предстоящих приёмов" body="Выберите врача и удобное время." /></div>}
          {!!history.length && <><h2>История</h2>{history.map(row)}</>}
        </>}
    </> : <>
      {moving && <p>Текущее время — {fullTime(moving.scheduledAt)}. Выберите новое время у того же врача.</p>}
      <BookingPage key={moving?.id ?? 0} data={data} card={card} refresh={refresh} moving={moving}
        onSelect={setSlot} onRecords={() => goTo('my-visits')} />
    </>}
    {slot && start && doctor && <Dialog title={moving ? 'Перенести приём?' : 'Подтвердите запись'}
      description={fullTime(start) + ' МСК · ' + (moving?.duration ?? 30) + ' мин'} onClose={() => setSlot(undefined)}>
      <ActionForm action={moving ? 'Подтвердить перенос' : 'Подтвердить запись'} onSubmit={save} onCancel={() => setSlot(undefined)}>
        <p>{byId(data.specialties, slot.specialtyId)?.name} · {doctor.fullName}</p>
        {!moving && <Field label="Причина обращения (необязательно)"><textarea name="complaint" rows={3}/></Field>}
      </ActionForm>
    </Dialog>}
    {cancel && <Dialog title="Отменить приём?" description={fullTime(cancel.scheduledAt)} onClose={() => setCancel(undefined)}>
      <ActionForm danger action="Подтвердить отмену" onSubmit={save} onCancel={() => setCancel(undefined)}>
        <p>{byId(data.doctors, cancel.doctorId)?.fullName} · Время освободится для другого пациента.</p>
      </ActionForm>
    </Dialog>}
  </>
}
