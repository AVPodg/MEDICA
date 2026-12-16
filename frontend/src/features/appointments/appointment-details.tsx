import { CalendarClock, CalendarX, ClipboardPenLine } from 'lucide-react'
import type { Appointment, ClinicData, Role } from '../../data/model'
import { byId } from '../../data/model'
import { fullTime } from '../../data/dates'
import { Avatar, Badge, Button, Dialog } from '../../shared/ui'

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
