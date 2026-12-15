import { useState } from 'react'
import { Plus, Search, Trash2 } from 'lucide-react'
import type { Appointment, Booking, BookingTime, ClinicData, ClinicalResult, Patient, Slot } from '../data/model'
import { byId } from '../data/model'
import { atClinicTime, clockTime, dateKey, fullTime } from '../data/dates'
import { ActionForm, Button, Dialog, Field, fieldNumber, fieldText } from './ui'

function readTime(form: FormData): BookingTime {
  return {
    scheduledAt: atClinicTime(fieldText(form, 'day'), fieldText(form, 'time')),
    duration: fieldNumber(form, 'duration'),
  }
}

function TimeFields({ day, time = '14:00', duration = 30 }: { day: string; time?: string; duration?: number }) {
  return <div className="form-grid form-grid--three">
    <Field label="Дата приёма"><input name="day" type="date" defaultValue={day} required /></Field>
    <Field label="Время по Москве"><input name="time" type="time" defaultValue={time} required /></Field>
    <Field label="Длительность, мин"><input name="duration" type="number" defaultValue={duration} min={10} max={240} step={1} required /></Field>
  </div>
}

export function PatientFields({ patient }: { patient?: Patient }) {
  return <div className="form-grid">
    <Field label="ФИО"><input name="fullName" defaultValue={patient?.fullName} maxLength={200} required placeholder="Имя и фамилия" pattern=".*\S.*" /></Field>
    <Field label="Номер медкарты"><input name="recordNumber" defaultValue={patient?.recordNumber} required maxLength={20} placeholder="МК-0001" pattern=".*\S.*" /></Field>
    <Field label="Дата рождения"><input name="birthDate" type="date" defaultValue={patient?.birthDate} max={dateKey()} required /></Field>
    <Field label="Телефон"><input name="phone" type="tel" defaultValue={patient?.phone} maxLength={20} placeholder="+7 000 000-00-00" /></Field>
  </div>
}

export const readPatient = (form: FormData) => ({
  fullName: fieldText(form, 'fullName'), recordNumber: fieldText(form, 'recordNumber'),
  birthDate: fieldText(form, 'birthDate'), phone: fieldText(form, 'phone'),
})

export function BookingDialog({ data, day, selectedPatient, slot, onClose, onBook }: {
  data: ClinicData; day: string; selectedPatient?: number; slot?: Slot; onClose: () => void; onBook: (booking: Booking) => Promise<void>
}) {
  const [patientMode, setPatientMode] = useState<'existing' | 'new'>(data.patients.length ? 'existing' : 'new')
  const [search, setSearch] = useState('')
  const [patientId, setPatientId] = useState(selectedPatient ?? 0)
  const [specialtyId, setSpecialtyId] = useState(slot?.specialtyId ?? 0)
  const [doctorId, setDoctorId] = useState(slot?.doctorId ?? 0)
  const matches = data.patients.filter(patient => patient.id === patientId || (patient.fullName + ' ' + patient.recordNumber)
    .toLocaleLowerCase('ru').includes(search.trim().toLocaleLowerCase('ru')))
  const doctors = data.doctors.filter(doctor => doctor.active && (!specialtyId || doctor.specialtyId === specialtyId))

  return <Dialog title="Записать пациента" onClose={onClose} wide>
    <ActionForm action="Создать запись" onCancel={onClose} onSubmit={async form => {
      await onBook({
        ...readTime(form), doctorId, complaint: fieldText(form, 'complaint'),
        patient: patientMode === 'new' ? { registration: readPatient(form) } : { id: patientId },
      })
    }}>
      <div className="booking-fields">
        <div className="form-section">
          <h3>Пациент</h3>
          <div className="segmented">
            <Button variant="ghost" className={patientMode === 'existing' ? 'selected' : ''} aria-pressed={patientMode === 'existing'} onClick={() => setPatientMode('existing')}>Найти по карте</Button>
            <Button variant="ghost" className={patientMode === 'new' ? 'selected' : ''} aria-pressed={patientMode === 'new'} onClick={() => setPatientMode('new')}>Новый пациент</Button>
          </div>
          {patientMode === 'new' ? <PatientFields /> : <div className="form-grid">
            <Field label="Поиск по номеру карты или ФИО"><div className="input-icon"><Search size={16} /><input value={search} onChange={event => {
              setSearch(event.target.value)
              setPatientId(0)
            }} placeholder="Например, МК-0041" /></div></Field>
            <Field label="Пациент"><select name="patientId" value={patientId || ''} onChange={event => setPatientId(Number(event.target.value))} required>
              <option value="">{matches.length ? 'Выберите пациента' : 'Пациенты не найдены'}</option>
              {matches.map(patient => <option key={patient.id} value={patient.id}>{patient.fullName} · {patient.recordNumber}</option>)}
            </select></Field>
          </div>}
        </div>
        <div className="form-section">
          <h3>Врач и время</h3>
          <div className="form-grid">
            <Field label="Специальность"><select value={specialtyId} onChange={event => { setSpecialtyId(Number(event.target.value)); setDoctorId(0) }}>
              <option value={0}>Все специальности</option>
              {data.specialties.map(specialty => <option key={specialty.id} value={specialty.id}>{specialty.name}</option>)}
            </select></Field>
            <Field label="Врач"><select value={doctorId || ''} onChange={event => setDoctorId(Number(event.target.value))} required>
              <option value="">{doctors.length ? 'Выберите врача' : 'Нет активных врачей'}</option>
              {doctors.map(doctor => <option key={doctor.id} value={doctor.id}>{doctor.fullName}</option>)}
            </select></Field>
          </div>
          <TimeFields day={slot?.day ?? day} time={slot?.time} />
          <Field label="Жалоба или причина обращения"><textarea name="complaint" rows={2} placeholder="При необходимости" /></Field>
        </div>
      </div>
    </ActionForm>
  </Dialog>
}

export function RescheduleDialog({ visit, onClose, onSave }: {
  visit: Appointment; onClose: () => void; onSave: (time: BookingTime) => Promise<void>
}) {
  return <Dialog title="Перенести приём" description={'Текущее время — ' + fullTime(visit.scheduledAt)} onClose={onClose}>
    <ActionForm action="Перенести" onCancel={onClose} onSubmit={form => onSave(readTime(form))}>
      <TimeFields day={dateKey(visit.scheduledAt)} time={clockTime(visit.scheduledAt)} duration={visit.duration} />
    </ActionForm>
  </Dialog>
}

const newPrescription = { medication: '', dose: 1, unit: '', timesPerDay: 1, days: 1, instructions: '' }

export function ClinicalDialog({ visit, data, onClose, onSave }: {
  visit: Appointment; data: ClinicData; onClose: () => void; onSave: (result: ClinicalResult) => Promise<void>
}) {
  const [diagnoses, setDiagnoses] = useState<(ClinicalResult['diagnoses'][number] & { key: number })[]>([])
  const [prescriptions, setPrescriptions] = useState<(ClinicalResult['prescriptions'][number] & { key: number })[]>([])
  const patient = byId(data.patients, visit.patientId)
  const previous = data.appointments.filter(item => item.patientId === visit.patientId && item.id !== visit.id)
    .sort((left, right) => Date.parse(right.scheduledAt) - Date.parse(left.scheduledAt))
  const nextDiagnosisKey = () => Math.max(0, ...diagnoses.map(item => item.key)) + 1
  const nextPrescriptionKey = () => Math.max(0, ...prescriptions.map(item => item.key)) + 1
  return <Dialog title="Оформить результаты приёма" description={patient?.fullName} onClose={onClose} wide>
    <ActionForm action="Завершить приём" onCancel={onClose} onSubmit={async form => {
      await onSave({
        conclusion: fieldText(form, 'conclusion'),
        diagnoses: diagnoses.map(item => ({ diagnosisId: item.diagnosisId, primary: item.primary, note: fieldText(form, 'note-' + item.key) })),
        prescriptions: prescriptions.map(({ key }) => ({
          medication: fieldText(form, 'medication-' + key), dose: fieldNumber(form, 'dose-' + key),
          unit: fieldText(form, 'unit-' + key), timesPerDay: fieldNumber(form, 'times-' + key),
          days: fieldNumber(form, 'days-' + key), instructions: fieldText(form, 'instructions-' + key),
        })),
      })
    }}>
      <div className="form-section">
        {visit.complaint && <p className="info-box">Причина обращения: {visit.complaint}</p>}
        <details className="info-box">
          <summary>История пациента · {previous.length}</summary>
          {previous.length ? <ul className="mini-history">{previous.map(item => <li key={item.id}>
            <strong>{fullTime(item.scheduledAt)} · {byId(data.doctors, item.doctorId)?.fullName}</strong>
            <span>{item.result?.conclusion ?? 'Заключение отсутствует'}</span>
          </li>)}</ul> : <p>Других приёмов нет.</p>}
        </details>
        <Field label="Заключение"><textarea name="conclusion" rows={4} required placeholder="Результаты осмотра и рекомендации" /></Field>
      </div>
      <div className="form-section">
        <div className="form-section-title"><h3>Диагнозы</h3><Button variant="secondary" disabled={diagnoses.length >= data.diagnoses.length} onClick={() =>
          setDiagnoses([...diagnoses, { key: nextDiagnosisKey(), diagnosisId: 0, primary: diagnoses.length === 0, note: '' }])}><Plus size={16} />Добавить</Button></div>
        {!diagnoses.length && <p>Можно завершить приём без диагнозов.</p>}
        {diagnoses.map(item => <div className="form-repeat" key={item.key}>
          <div className="form-grid">
            <Field label="Диагноз"><select value={item.diagnosisId || ''} required onChange={event => setDiagnoses(diagnoses.map(value => value.key === item.key ? { ...value, diagnosisId: Number(event.target.value) } : value))}>
              <option value="">Выберите из справочника</option>
              {data.diagnoses.filter(diagnosis => diagnosis.id === item.diagnosisId || !diagnoses.some(value => value.diagnosisId === diagnosis.id))
                .map(diagnosis => <option key={diagnosis.id} value={diagnosis.id}>{diagnosis.code} · {diagnosis.name}</option>)}
            </select></Field>
            <Field label="Примечание"><input name={'note-' + item.key} placeholder="При необходимости" /></Field>
          </div>
          <div className="form-section-title">
            <label className="choice"><input type="radio" name="primaryDiagnosis" checked={item.primary} onChange={() => setDiagnoses(diagnoses.map(value => ({ ...value, primary: value.key === item.key })))} />Основной диагноз</label>
            <Button className="icon-btn" variant="ghost" aria-label="Убрать диагноз" onClick={() => {
              const remaining = diagnoses.filter(value => value.key !== item.key)
              setDiagnoses(item.primary ? remaining.map((value, index) => ({ ...value, primary: index === 0 })) : remaining)
            }}><Trash2 size={16} /></Button>
          </div>
        </div>)}
      </div>
      <div className="form-section">
        <div className="form-section-title"><h3>Назначения</h3><Button variant="secondary" onClick={() =>
          setPrescriptions([...prescriptions, { ...newPrescription, key: nextPrescriptionKey() }])}><Plus size={16} />Добавить</Button></div>
        {!prescriptions.length && <p>Можно завершить приём без назначений.</p>}
        {prescriptions.map((item, index) => <div className="form-repeat" key={item.key}>
          <div className="form-section-title"><strong>Назначение {index + 1}</strong>
            <Button variant="ghost" className="icon-btn" aria-label="Убрать назначение" onClick={() => setPrescriptions(prescriptions.filter(value => value.key !== item.key))}><Trash2 size={16} /></Button>
          </div>
          <Field label="Препарат"><input name={'medication-' + item.key} required pattern=".*\S.*" /></Field>
          <div className="form-grid">
            <Field label="Разовая доза"><input name={'dose-' + item.key} type="number" min="0.01" max="999999.99" step="0.01" defaultValue={item.dose} required /></Field>
            <Field label="Единица дозы"><input name={'unit-' + item.key} placeholder="мг, мл" required pattern=".*\S.*" /></Field>
            <Field label="Раз в сутки"><input name={'times-' + item.key} type="number" min={1} max={12} defaultValue={item.timesPerDay} required /></Field>
            <Field label="Дней курса"><input name={'days-' + item.key} type="number" min={1} max={365} defaultValue={item.days} required /></Field>
          </div>
          <Field label="Указания"><input name={'instructions-' + item.key} /></Field>
        </div>)}
      </div>
    </ActionForm>
  </Dialog>
}
