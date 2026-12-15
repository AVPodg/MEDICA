import { useCallback, useEffect, useState } from 'react'
import { Activity, ArrowRight, BarChart3, CalendarDays, CheckCircle2, ChevronDown, ClipboardList, LayoutGrid, Menu, Search, Stethoscope, UsersRound, X } from 'lucide-react'
import type { ClinicData, Role } from './data/model'
import { byId, emptyClinic, errorMessage, roles } from './data/model'
import { currentDay, dateKey, fullTime } from './data/dates'
import { gateway, isDemo } from './data/gateway'
import { ActionForm, Alert, Avatar, Button, Dialog, Empty } from './components/ui'
import { BookingDialog, ClinicalDialog, RescheduleDialog } from './components/appointment-forms'
import { AppointmentDetails, PatientDetails } from './components/records'
import { Dashboard } from './pages/dashboard'
import { Appointments } from './pages/appointments'
import { DirectoryPage } from './pages/directory'
import { ReportsPage } from './pages/reports'

const sections = [
  { id: 'overview', name: 'Обзор', icon: LayoutGrid, roles: ['registrar', 'doctor', 'analyst'] },
  { id: 'schedule', name: 'Расписание', icon: CalendarDays, roles: ['registrar', 'doctor', 'analyst'] },
  { id: 'patients', name: 'Пациенты', icon: UsersRound, roles: ['registrar', 'doctor'] },
  { id: 'clinical', name: 'Приём врача', icon: Stethoscope, roles: ['doctor'] },
  { id: 'reports', name: 'Отчёты', icon: BarChart3, roles: ['analyst'] },
  { id: 'directories', name: 'Справочники', icon: ClipboardList, roles: ['registrar'] },
] as const

type Page = (typeof sections)[number]['id']
type Modal = { type: 'booking'; patientId?: number } | { type: 'search' } |
  { type: 'patient' | 'appointment' | 'reschedule' | 'cancel' | 'complete'; id: number }

function readPage(): Page {
  const page = window.location.hash.slice(1)
  return sections.find(section => section.id === page)?.id ?? 'overview'
}

function readRole(): Role {
  const role = localStorage.getItem('medica.workspace.role') ?? import.meta.env.VITE_WORKSPACE_ROLE
  return role === 'doctor' || role === 'analyst' ? role : 'registrar'
}

export default function App() {
  const [role, setRole] = useState<Role>(readRole)
  const [page, setPage] = useState(readPage)
  const [day, setDay] = useState(currentDay)
  const [menuOpen, setMenuOpen] = useState(false)
  const [data, setData] = useState<ClinicData>(emptyClinic)
  const [loaded, setLoaded] = useState(false)
  const [error, setError] = useState('')
  const [toast, setToast] = useState('')
  const [modal, setModal] = useState<Modal>()
  const canBook = role === 'registrar'
  const allowedSections = sections.filter(section => section.roles.some(value => value === role))
  const activeSection = allowedSections.find(section => section.id === page) ?? sections[0]

  const goTo = useCallback((next: Page) => {
    window.location.hash = next
    setPage(next)
    setMenuOpen(false)
  }, [])

  const reload = useCallback(async () => {
    setError('')
    try {
      setData(await gateway.load())
      setLoaded(true)
      return true
    } catch (reason) {
      setLoaded(false)
      setError(errorMessage(reason))
      return false
    }
  }, [])

  useEffect(() => { void reload() }, [reload])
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
      if (event.key === 'Escape') setMenuOpen(false)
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
    {menuOpen && <button className="nav-overlay" aria-label="Закрыть меню" onClick={() => setMenuOpen(false)} />}
    <aside className={menuOpen ? 'sidebar sidebar--open' : 'sidebar'} id="navigation">
      <a className="brand" href="#overview" onClick={() => goTo('overview')}>
        <span className="brand-mark"><Activity size={26} strokeWidth={2.25} /></span>
        <span><strong>MEDICA</strong><small>ПОЛИКЛИНИКА</small></span>
      </a>
      <nav aria-label="Основная навигация">
        <p className="nav-label">Рабочее пространство</p>
        {allowedSections.map(({ id, name, icon: Icon }) => <a key={id} href={'#' + id}
          aria-current={activeSection.id === id ? 'page' : undefined} onClick={() => goTo(id)}>
          <Icon size={19} /><span>{name}</span>
        </a>)}
      </nav>
      <div className="sidebar-bottom">
        <div className="workspace-card">
          <span className="workspace-icon"><Stethoscope size={19} /></span>
          <div className="cell-stack"><strong>Поликлиника</strong><small>Рабочее пространство</small></div>
        </div>
      </div>
    </aside>
    <div className="app-main">
      <header className="topbar">
        <div className="topbar-leading">
          <Button variant="ghost" className="icon-btn menu-toggle" aria-label="Меню" aria-expanded={menuOpen} aria-controls="navigation" onClick={() => setMenuOpen(!menuOpen)}>{menuOpen ? <X size={22} /> : <Menu size={22} />}</Button>
          <div className="breadcrumbs"><span>Поликлиника</span><span className="crumb-divider">/</span><strong>{activeSection.name}</strong></div>
        </div>
        <div className="topbar-actions">
          {role !== 'analyst' && <button className="search-trigger" onClick={() => setModal({ type: 'search' })} disabled={!loaded} aria-label="Поиск пациента">
            <Search size={17} /><span>Поиск пациента</span><kbd>Ctrl K</kbd>
          </button>}
          <span className="mode-pill"><i />{isDemo ? 'Демо-режим' : 'Подключение к API'}</span>
          <label className="role-select" title="Переключение рабочих экранов"><Avatar name={roles[role]} /><select aria-label="Роль" value={role} onChange={event => changeRole(event.target.value as Role)}>
            {Object.entries(roles).map(([id, name]) => <option key={id} value={id}>{name}</option>)}
          </select><ChevronDown size={15} /></label>
        </div>
      </header>
      <main className="main-content" id="main-content" tabIndex={-1}>
        {error && <div className="load-error"><Alert message={error} /><Button variant="secondary" onClick={() => void reload()}>Повторить</Button></div>}
        {!loaded ? <section className="panel"><Empty title={error ? 'Данные не загружены' : 'Загружаем рабочее пространство'}
          body={error ? 'Восстановите подключение и повторите загрузку.' : 'Это займёт несколько секунд.'} /></section> : <>
          {activeSection.id === 'overview' && <Dashboard data={data} role={role} onBook={() => openBooking()}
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
    {modal?.type === 'booking' && canBook && <BookingDialog data={data} day={day} selectedPatient={modal.patientId} onClose={closeModal}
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

function PatientSearch({ patients, onSelect, onClose }: {
  patients: ClinicData['patients']; onSelect: (id: number) => void; onClose: () => void
}) {
  const [query, setQuery] = useState('')
  const matches = patients.filter(patient => (patient.fullName + ' ' + patient.recordNumber)
    .toLocaleLowerCase('ru').includes(query.trim().toLocaleLowerCase('ru'))).slice(0, 7)
  return <Dialog title="Поиск пациента" onClose={onClose}>
    <div className="dialog-content search-dialog">
      <div className="input-icon"><Search size={18} /><input type="search" autoFocus aria-label="ФИО или номер карты" placeholder="ФИО или номер карты" value={query} onChange={event => setQuery(event.target.value)} /></div>
      {matches.length ? <div className="search-results">
        {matches.map(patient => <button key={patient.id} className="shortcut" onClick={() => onSelect(patient.id)}>
          <Avatar name={patient.fullName} /><span><strong>{patient.fullName}</strong><small>{patient.recordNumber}</small></span><ArrowRight size={17} />
        </button>)}
      </div> : <Empty title="Пациенты не найдены" body="Проверьте ФИО или номер карты." />}
    </div>
  </Dialog>
}
