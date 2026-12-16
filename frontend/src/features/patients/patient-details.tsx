import { Plus } from 'lucide-react'
import type { ClinicData, Patient } from '../../data/model'
import { dateLabel } from '../../data/dates'
import { AgendaTable } from '../appointments/agenda'
import { Avatar, Button, Dialog } from '../../shared/ui'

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
