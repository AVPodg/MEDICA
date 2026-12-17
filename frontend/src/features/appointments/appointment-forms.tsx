import { useState } from 'react'
import { Plus, Trash2 } from 'lucide-react'
import type { Appointment, ClinicData, ClinicalResult } from '../../data/model'
import { byId } from '../../data/model'
import { fullTime } from '../../data/dates'
import { ActionForm, Button, Dialog, Field, fieldNumber, fieldText } from '../../shared/ui'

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
