import { useCallback, useEffect, useState } from 'react'
import { CheckCircle2, ChevronDown, Cross, Search } from 'lucide-react'
import type { Role, Slot } from '../data/model'
import { byId, roles } from '../data/model'
import { currentDay, dateKey, fullTime } from '../data/dates'
import { gateway, isDemo } from '../data/gateway'
import { ActionForm, Alert, Avatar, Button, Dialog, Empty } from '../shared/ui'
import { BookingDialog, ClinicalDialog, RescheduleDialog } from '../features/appointments/appointment-forms'
import { AppointmentDetails } from '../features/appointments/appointment-details'
import { PatientDetails } from '../features/patients/patient-details'
import { PatientSearch } from '../features/patients/patient-search'
import { readPage, readRole, sections } from './navigation'
import type { Page } from './navigation'
import { useClinicData } from './useClinicData'
import { BookingPage } from '../features/appointments/booking-page'
import { Dashboard } from './dashboard'
import { Appointments } from '../features/appointments/appointments-page'
import { DirectoryPage } from '../features/directory/directory-page'
import { ReportsPage } from '../features/reports/reports-page'

type Modal = { type: 'booking'; patientId?: number; slot?: Slot } | { type: 'search' } |
  { type: 'patient' | 'appointment' | 'reschedule' | 'cancel' | 'complete'; id: number }

export default function App() {
  const [role, setRole] = useState<Role>(readRole)
  const [page, setPage] = useState(readPage)
  const [day, setDay] = useState(currentDay)
  const { data, loaded, error, setError, reload } = useClinicData()
  const [toast, setToast] = useState('')
  const [modal, setModal] = useState<Modal>()
  const canBook = role === 'registrar'
  const allowedSections = sections.filter(section => section.roles.some(value => value === role))
  const activeSection = allowedSections.find(section => section.id === page) ?? allowedSections[0]

  const goTo = useCallback((next: Page) => {
    window.location.hash = next
    setPage(next)
  }, [])

  useEffect(() => {
    const onHash = () => setPage(readPage())
    window.addEventListener('hashchange', onHash)
    return () => window.removeEventListener('hashchange', onHash)
  }, [])
  useEffect(() => {
    if (!toast) return
    const timeout = window.setTimeout(() => setToast(''), 3500)
    return () => window.clearTimeout(timeout)
  }, [toast])
  useEffect(() => {
    function onKey(event: KeyboardEvent) {
      if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'k' && role !== 'analyst' && loaded && !modal) {
        event.preventDefault()
        setModal({ type: 'search' })
      }
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [role, loaded, modal])
  useEffect(() => { document.title = activeSection.name + ' · MEDICA' }, [activeSection.name])

  function changeRole(next: Role) {
    localStorage.setItem('medica.workspace.role', next)
    setRole(next)
    setModal(undefined)
    goTo(next === 'analyst' ? 'reports' : next === 'doctor' ? 'clinical' : 'overview')
  }

  async function onChanged(message: string, appointmentId?: number) {
    const refreshed = await reload()
    if (!refreshed) {
      setModal(undefined)
      setError('Изменения сохранены. Не удалось обновить список. Повторите загрузку данных.')
      return
    }
    setToast(message)
    if (appointmentId !== undefined) openAppointment(appointmentId)
  }

  const closeModal = () => setModal(undefined)
  const openAppointment = (id: number) => setModal({ type: 'appointment', id })
  const openPatient = (id: number) => setModal({ type: 'patient', id })
  const openBooking = (patientId?: number) => setModal({ type: 'booking', patientId })
  const visit = modal && 'id' in modal && modal.type !== 'patient' ? byId(data.appointments, modal.id) : undefined
  const patient = modal?.type === 'patient' ? byId(data.patients, modal.id) : undefined

  return <div className="app-shell">
    <a className="skip-link" href="#main-content" onClick={event => {
      event.preventDefault()
      document.getElementById('main-content')?.focus()
    }}>Перейти к содержимому</a>
    <div className="app-main">
      <header className="portal-head">
        <div className="portal-bar">
          <a className="portal-brand" href="#overview"><Cross size={31} strokeWidth={3} />MEDICA</a>
          <nav aria-label="Основная навигация">
            {allowedSections.map(({ id, name }) => <a key={id} href={'#' + id}
              aria-current={activeSection.id === id ? 'page' : undefined}>{name}</a>)}
          </nav>
          {isDemo && <small>Демо</small>}
          {role !== 'analyst' && <button className="portal-search" title="Поиск пациента (Ctrl K)" aria-label="Поиск пациента"
            onClick={() => setModal({ type: 'search' })} disabled={!loaded}><Search size={20} /></button>}
          <label className="role-select" title="Переключение рабочих экранов"><Avatar name={roles[role]} /><select aria-label="Роль" value={role} onChange={event => changeRole(event.target.value as Role)}>
            {Object.entries(roles).map(([id, name]) => <option key={id} value={id}>{name}</option>)}
          </select><ChevronDown size={15} /></label>
        </div>
      </header>
      <main className="main-content" id="main-content" tabIndex={-1}>
        {error && <div className="load-error"><Alert message={error} /><Button variant="secondary" onClick={() => void reload()}>Повторить</Button></div>}
        {!loaded ? <section className="panel"><Empty title={error ? 'Данные не загружены' : 'Загружаем рабочее пространство'}
          body={error ? 'Восстановите подключение и повторите загрузку.' : 'Это займёт несколько секунд.'} /></section> : <>
          {activeSection.id === 'overview' && <BookingPage data={data} onSelect={slot => setModal({ type: 'booking', slot })}
            onRecords={() => setModal({ type: 'search' })} onSetup={() => goTo('directories')} />}
          {activeSection.id === 'dashboard' && <Dashboard data={data} role={role} onBook={() => openBooking()}
            onSchedule={() => { setDay(currentDay()); goTo('schedule') }} onPatients={() => goTo('patients')} onClinical={() => goTo('clinical')} onReports={() => goTo('reports')} onOpen={openAppointment} />}
          {(activeSection.id === 'schedule' || activeSection.id === 'clinical') && <Appointments key={activeSection.id} data={data} day={day} onDay={setDay} canBook={canBook}
            clinical={activeSection.id === 'clinical'} onBook={() => openBooking()} onOpen={openAppointment} />}
          {(activeSection.id === 'patients' || activeSection.id === 'directories') && <DirectoryPage key={activeSection.id} data={data}
            patientsOnly={activeSection.id === 'patients'} canEdit={role === 'registrar'} onChanged={onChanged} onPatient={openPatient} />}
          {activeSection.id === 'reports' && <ReportsPage data={data} />}
        </>}
      </main>
    </div>
    {modal?.type === 'search' && <PatientSearch patients={data.patients} onSelect={openPatient} onClose={closeModal} />}
    {modal?.type === 'booking' && canBook && <BookingDialog data={data} day={day} selectedPatient={modal.patientId} slot={modal.slot} onClose={closeModal}
      onBook={async booking => {
        const id = await gateway.book(booking)
        setDay(dateKey(booking.scheduledAt))
        closeModal()
        goTo('schedule')
        await onChanged('Пациент записан на приём', id)
      }} />}
    {patient && <PatientDetails patient={patient} data={data} canBook={canBook} onClose={closeModal} onBook={() => openBooking(patient.id)} onOpen={openAppointment} />}
    {visit && modal?.type === 'appointment' && <AppointmentDetails visit={visit} data={data} role={role} onClose={closeModal} onPatient={openPatient}
      onReschedule={() => setModal({ type: 'reschedule', id: visit.id })} onCancel={() => setModal({ type: 'cancel', id: visit.id })}
      onComplete={() => setModal({ type: 'complete', id: visit.id })} />}
    {visit && modal?.type === 'reschedule' && <RescheduleDialog visit={visit} onClose={() => openAppointment(visit.id)} onSave={async time => {
      await gateway.reschedule(visit.id, time)
      setDay(dateKey(time.scheduledAt))
      await onChanged('Приём перенесён', visit.id)
    }} />}
    {visit && modal?.type === 'cancel' && <Dialog title="Отменить приём?" description={fullTime(visit.scheduledAt)} onClose={() => openAppointment(visit.id)}>
      <ActionForm danger action="Подтвердить отмену" onCancel={() => openAppointment(visit.id)} onSubmit={async () => {
        await gateway.cancel(visit.id)
        await onChanged('Приём отменён', visit.id)
      }}><p className="confirmation">Запись останется в истории, а время освободится для другого пациента.</p></ActionForm>
    </Dialog>}
    {visit && modal?.type === 'complete' && <ClinicalDialog visit={visit} data={data} onClose={() => openAppointment(visit.id)} onSave={async result => {
      await gateway.close(visit.id, result)
      await onChanged('Результаты приёма сохранены', visit.id)
    }} />}
    {toast && <div className="toast" role="status"><CheckCircle2 size={20} />{toast}</div>}
  </div>
}
