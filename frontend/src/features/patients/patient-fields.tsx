import type { Patient } from '../../data/model'
import { dateKey } from '../../data/dates'
import { Field, fieldText } from '../../shared/ui'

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
