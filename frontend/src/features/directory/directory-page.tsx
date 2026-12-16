import { useState } from 'react'
import { ArrowUpRight, Pencil, Plus, Search, Trash2 } from 'lucide-react'
import type { ClinicData, Diagnosis, Directory, Doctor, Patient, Specialty } from '../../data/model'
import { byId } from '../../data/model'
import { dateLabel } from '../../data/dates'
import { PatientFields, readPatient } from '../patients/patient-fields'
import { ActionForm, Avatar, Button, DataTable, Dialog, Field, Heading, fieldNumber, fieldText } from '../../shared/ui'
import { gateway } from '../../data/gateway'

type RecordRow = Patient | Doctor | Specialty | Diagnosis
type Catalog = Exclude<Directory, 'patients'>

const names: Record<Directory, string> = { patients: 'Пациенты', doctors: 'Врачи', specialties: 'Специальности', diagnoses: 'Диагнозы' }
const catalogTabs: Catalog[] = ['doctors', 'specialties', 'diagnoses']

export function DirectoryPage({ data, patientsOnly, canEdit, onChanged, onPatient }: {
  data: ClinicData; patientsOnly: boolean; canEdit: boolean; onChanged: (message: string) => Promise<void>; onPatient: (id: number) => void
}) {
  const [tab, setTab] = useState<Catalog>('doctors')
  const [query, setQuery] = useState('')
  const [ascending, setAscending] = useState(true)
  const [specialtyId, setSpecialtyId] = useState(0)
  const [activity, setActivity] = useState('')
  const [editing, setEditing] = useState<{ row?: RecordRow }>()
  const [removing, setRemoving] = useState<RecordRow>()
  const directory = patientsOnly ? 'patients' : tab
  const tableRows = [...data[directory]].filter(row => {
    const text = Object.values(row).filter(value => typeof value === 'string').join(' ').toLocaleLowerCase('ru')
    const doctorMatches = !('specialtyId' in row) ||
      ((!specialtyId || row.specialtyId === specialtyId) && (!activity || row.active === (activity === 'active')))
    return doctorMatches && text.includes(query.trim().toLocaleLowerCase('ru'))
  }).sort((left, right) => {
    const name = (row: RecordRow) => 'fullName' in row ? row.fullName : row.name
    return (ascending ? 1 : -1) * (name(left).localeCompare(name(right), 'ru') || left.id - right.id)
  })
  function resetFilters() {
    setQuery('')
    setSpecialtyId(0)
    setActivity('')
  }

  const identity = (name: string) => <div className="identity"><Avatar name={name} /><strong>{name}</strong></div>
  const columns = directory === 'patients' ? ['Пациент', 'Медкарта', 'Дата рождения', 'Телефон'] :
    directory === 'doctors' ? ['Врач', 'Специальность', 'Лицензия', 'Статус'] :
    directory === 'diagnoses' ? ['Название', 'Код'] : ['Название']

  function rowCells(row: RecordRow) {
    if ('recordNumber' in row) return [identity(row.fullName), row.recordNumber, dateLabel(row.birthDate), row.phone || '—']
    if ('specialtyId' in row) return [identity(row.fullName), byId(data.specialties, row.specialtyId)?.name ?? '—', row.licenseNumber,
      <span className={'badge badge--' + (row.active ? 'completed' : 'cancelled')}><i />{row.active ? 'Активен' : 'Неактивен'}</span>]
    if ('code' in row) return [<strong>{row.name}</strong>, row.code]
    return [<strong>{row.name}</strong>]
  }

  return <div className="stack">
    <Heading title={patientsOnly ? 'Пациенты' : 'Справочники'} description={patientsOnly
      ? 'Медицинские карты, контакты и история визитов.'
      : 'Управляйте списками врачей, специальностей и диагнозов.'}
      action={canEdit && <Button onClick={() => setEditing({})}><Plus size={18} />{patientsOnly ? 'Добавить пациента' : 'Добавить запись'}</Button>} />
    <section className="panel">
      {!patientsOnly && <div className="tabs" aria-label="Справочники">
        {catalogTabs.map(item => <button key={item} className={tab === item ? 'active' : ''} aria-pressed={tab === item} onClick={() => {
          setTab(item)
          resetFilters()
        }}>{names[item]} <span>{data[item].length}</span></button>)}
      </div>}
      <div className="filter-grid">
        <Field label="Поиск"><div className="input-icon"><Search size={16} /><input type="search" placeholder={patientsOnly ? 'ФИО или номер карты' : 'Введите название, ФИО или код'} value={query} onChange={event => setQuery(event.target.value)} /></div></Field>
        {directory === 'doctors' && <>
          <Field label="Специальность"><select value={specialtyId} onChange={event => setSpecialtyId(Number(event.target.value))}>
            <option value={0}>Все специальности</option>
            {data.specialties.map(specialty => <option key={specialty.id} value={specialty.id}>{specialty.name}</option>)}
          </select></Field>
          <Field label="Активность"><select value={activity} onChange={event => setActivity(event.target.value)}>
            <option value="">Все врачи</option><option value="active">Активные</option><option value="inactive">Неактивные</option>
          </select></Field>
        </>}
      </div>
      <div className="directory-summary">
        <span aria-live="polite">Найдено записей <strong>{tableRows.length}</strong> из {data[directory].length}</span>
        {(query || specialtyId !== 0 || activity) && <Button variant="secondary" onClick={resetFilters}>Сбросить фильтры</Button>}
      </div>
      <DataTable key={[directory, query, specialtyId, activity].join('/')} columns={[
        ...columns.map((label, index) => index === 0 ? { label, sort: () => setAscending(!ascending), direction: ascending ? 'ascending' as const : 'descending' as const } : { label }),
        { label: 'Действия', align: 'right' },
      ]} rows={tableRows.map(row => ({ key: row.id, cells: [...rowCells(row),
        <div className="row-actions">
          {directory === 'patients' && <Button variant="ghost" className="open-card" aria-label="Открыть карту" onClick={() => onPatient(row.id)}>Карта<ArrowUpRight size={17} /></Button>}
          {canEdit && <><Button variant="ghost" className="icon-btn" aria-label="Редактировать" onClick={() => setEditing({ row })}><Pencil size={16} /></Button>
            <Button variant="ghost" className="icon-btn" aria-label="Удалить" onClick={() => setRemoving(row)}><Trash2 size={16} /></Button></>}
        </div>,
      ] }))} />
    </section>
    {editing && <EditDirectoryDialog directory={directory} row={editing.row} data={data} onClose={() => setEditing(undefined)} onSaved={onChanged} />}
    {removing && <Dialog title="Удалить запись?" onClose={() => setRemoving(undefined)}>
      <ActionForm danger action="Удалить" onCancel={() => setRemoving(undefined)} onSubmit={async () => {
        await gateway.remove(directory, removing.id)
        setRemoving(undefined)
        await onChanged('Запись удалена')
      }}><p className="confirmation">Удалить запись «{'fullName' in removing ? removing.fullName : removing.name}»?</p></ActionForm>
    </Dialog>}
  </div>
}

function EditDirectoryDialog({ directory, row, data, onClose, onSaved }: {
  directory: Directory; row?: RecordRow; data: ClinicData; onClose: () => void; onSaved: (message: string) => Promise<void>
}) {
  const doctor = row && 'licenseNumber' in row ? row : undefined
  return <Dialog title={row ? 'Редактировать запись' : directory === 'patients' ? 'Новая карта пациента' : 'Новая запись'} description={names[directory]} onClose={onClose}>
    <ActionForm action="Сохранить" onCancel={onClose} onSubmit={async form => {
      if (directory === 'patients') await gateway.save('patients', readPatient(form), row?.id)
      if (directory === 'specialties') await gateway.save('specialties', { name: fieldText(form, 'name') }, row?.id)
      if (directory === 'diagnoses') await gateway.save('diagnoses', { name: fieldText(form, 'name'), code: fieldText(form, 'code') }, row?.id)
      if (directory === 'doctors') await gateway.save('doctors', {
        fullName: fieldText(form, 'fullName'), licenseNumber: fieldText(form, 'licenseNumber'),
        specialtyId: fieldNumber(form, 'specialtyId'), active: form.has('active'),
      }, row?.id)
      onClose()
      await onSaved('Запись сохранена')
    }}>
      {directory === 'patients' ? <PatientFields patient={row && 'recordNumber' in row ? row : undefined} /> :
        directory === 'doctors' ? <>
          <div className="form-grid">
            <Field label="ФИО"><input name="fullName" defaultValue={doctor?.fullName} required pattern=".*\S.*" /></Field>
            <Field label="Номер лицензии"><input name="licenseNumber" defaultValue={doctor?.licenseNumber} required maxLength={30} pattern=".*\S.*" /></Field>
            <Field label="Специальность"><select name="specialtyId" defaultValue={doctor?.specialtyId ?? ''} required>
              <option value="">Выберите специальность</option>
              {data.specialties.map(specialty => <option key={specialty.id} value={specialty.id}>{specialty.name}</option>)}
            </select></Field>
            <label className="choice"><input name="active" type="checkbox" defaultChecked={doctor?.active ?? true} />Врач ведёт приём</label>
          </div>
        </> : <>
          {directory === 'diagnoses' && <Field label="Код диагноза"><input name="code" defaultValue={row && 'code' in row ? row.code : ''} required maxLength={12} pattern=".*\S.*" /></Field>}
          <Field label="Название"><input name="name" defaultValue={row && 'name' in row ? row.name : ''} required pattern=".*\S.*" /></Field>
        </>}
    </ActionForm>
  </Dialog>
}
