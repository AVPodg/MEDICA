import { useState } from 'react'
import { ArrowRight, Search } from 'lucide-react'
import type { ClinicData } from '../../data/model'
import { Avatar, Dialog, Empty } from '../../shared/ui'

export function PatientSearch({ patients, onSelect, onClose }: {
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
