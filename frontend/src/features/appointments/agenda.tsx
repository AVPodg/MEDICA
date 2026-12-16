import { ArrowUpRight } from 'lucide-react'
import type { Appointment, ClinicData } from '../../data/model'
import { byId } from '../../data/model'
import { clockTime, dateKey, dateLabel } from '../../data/dates'
import { Avatar, Badge, Button, DataTable } from '../../shared/ui'

export function AgendaTable({ visits, data, onOpen, showDate = false, pageSize = 8, sort, direction }: {
  visits: Appointment[]; data: ClinicData; onOpen: (appointmentId: number) => void; showDate?: boolean; pageSize?: number
  sort?: () => void; direction?: 'ascending' | 'descending'
}) {
  return <div className="agenda-table"><DataTable pageSize={pageSize} emptyTitle="Нет приёмов" columns={[
    { label: 'Время', sort, direction }, { label: 'Пациент' }, { label: 'Врач' }, { label: 'Статус' }, { label: 'Открыть', align: 'right' },
  ]} rows={visits.map(visit => {
    const patientName = byId(data.patients, visit.patientId)?.fullName ?? 'Пациент'
    const doctor = byId(data.doctors, visit.doctorId)
    return { key: visit.id, cells: [
      <div className="cell-stack"><strong className="time-text">{clockTime(visit.scheduledAt)}</strong><small>{showDate ? dateLabel(dateKey(visit.scheduledAt), { day: 'numeric', month: 'short' }) + ' · ' : ''}{visit.duration} мин</small></div>,
      <div className="identity"><Avatar name={patientName} /><div className="cell-stack"><strong>{patientName}</strong><small>{byId(data.patients, visit.patientId)?.recordNumber}</small></div></div>,
      <div className="cell-stack"><strong>{doctor?.fullName ?? '—'}</strong><small>{byId(data.specialties, doctor?.specialtyId ?? 0)?.name}</small></div>,
      <Badge status={visit.status} />,
      <Button variant="ghost" className="icon-btn row-open" onClick={() => onOpen(visit.id)} aria-label={'Открыть приём — ' + patientName}><ArrowUpRight size={17} /></Button>,
    ] }
  })} /></div>
}
