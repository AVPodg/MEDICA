import { CalendarClock, CalendarX, ClipboardPenLine, Plus } from 'lucide-react'
import type { Appointment, ClinicData, Patient, Role } from '../data/model'
import { byId } from '../data/model'
import { dateLabel, fullTime } from '../data/dates'
import { AgendaTable } from './agenda'
import { Avatar, Badge, Button, Dialog } from './ui'

export function AppointmentDetails({ visit, data, role, onClose, onPatient, onReschedule, onCancel, onComplete }: {
  visit: Appointment; data: ClinicData; role: Role; onClose: () => void; onPatient: (id: number) => void; onReschedule: () => void
  onCancel: () => void; onComplete: () => void
}) {
  const patient = byId(data.patients, visit.patientId)
  const doctor = byId(data.doctors, visit.doctorId)
  return <Dialog title="Карточка приёма" description={fullTime(visit.scheduledAt) + ' · ' + visit.duration + ' мин'} onClose={onClose} wide>
    <div className="dialog-content stack">
      <div className="record-top">
        <div className="identity"><Avatar name={patient?.fullName ?? 'Пациент'} /><div className="cell-stack"><strong>{patient?.fullName ?? 'Пациент'}</strong>
          <small>{patient?.recordNumber} · {doctor?.fullName ?? 'Врач'} · {byId(data.specialties, doctor?.specialtyId ?? 0)?.name}</small>
        </div></div>
        <Badge status={visit.status} />
      </div>
      {role !== 'analyst' && visit.complaint && <section className="info-box"><h3>Причина обращения</h3><p>{visit.complaint}</p></section>}
      {role === 'doctor' && visit.status === 'completed' && <section className="info-box">
        <h3>Заключение</h3><p className="preserve-lines">{visit.result?.conclusion ?? 'Заключение отсутствует'}</p>
        {!!visit.result?.diagnoses.length && <>
          <h3>Диагнозы</h3>
          <ul className="mini-history">{visit.result.diagnoses.map(item => {
            const diagnosis = byId(data.diagnoses, item.diagnosisId)
            return <li key={item.diagnosisId}><strong>{diagnosis?.code} · {diagnosis?.name}</strong><span>{item.primary ? 'Основной диагноз' : 'Сопутствующий диагноз'}{item.note ? ' · ' + item.note : ''}</span></li>
          })}</ul>
        </>}
        {!!visit.result?.prescriptions.length && <>
          <h3>Назначения</h3>
          <ul className="mini-history">{visit.result.prescriptions.map((item, index) => <li key={index}><strong>{item.medication}</strong>
            <span>{item.dose} {item.unit} · {item.timesPerDay} раз в сутки · {item.days} дн.</span>
            {item.instructions && <span>{item.instructions}</span>}</li>)}</ul>
        </>}
      </section>}
    </div>
    <footer className="dialog-actions wrap-actions">
      {role !== 'analyst' && <Button variant="secondary" onClick={() => onPatient(visit.patientId)}>История пациента</Button>}
      {visit.status === 'scheduled' && role === 'registrar' && <>
        <Button variant="secondary" onClick={onReschedule}><CalendarClock size={17} />Перенести</Button>
        <Button variant="danger" onClick={onCancel}><CalendarX size={17} />Отменить приём</Button>
      </>}
      {visit.status === 'scheduled' && role === 'doctor' && <Button onClick={onComplete}><ClipboardPenLine size={17} />Оформить результаты</Button>}
    </footer>
  </Dialog>
}

export function PatientDetails({ patient, data, canBook, onClose, onBook, onOpen }: {
  patient: Patient; data: ClinicData; canBook: boolean; onClose: () => void; onBook: () => void; onOpen: (id: number) => void
}) {
  const visits = data.appointments.filter(visit => visit.patientId === patient.id)
    .sort((left, right) => Date.parse(right.scheduledAt) - Date.parse(left.scheduledAt))
  return <Dialog title={patient.fullName} description={'Медкарта ' + patient.recordNumber} onClose={onClose} wide>
    <div className="dialog-content stack">
      <div className="record-top patient-info">
        <div className="identity"><Avatar name={patient.fullName} /><div className="cell-stack"><strong>{dateLabel(patient.birthDate)}</strong><small>Дата рождения</small></div></div>
        <div className="cell-stack"><strong>{patient.phone || '—'}</strong><small>Телефон</small></div>
        {canBook && <Button onClick={onBook}><Plus size={16} />Записать</Button>}
      </div>
      <section className="panel">
        <header className="panel-header"><div><h2>История приёмов</h2><p>Визитов в карте: {visits.length}</p></div></header>
        <AgendaTable visits={visits} data={data} onOpen={onOpen} showDate pageSize={5} />
      </section>
    </div>
  </Dialog>
}
