import type { Appointment, ClinicData, ClinicalResult, Status } from './model'
import { atClinicTime, currentDay, shiftDay } from './dates'

const patients = [
  ['Мария Соколова', '1986-04-12'], ['Алексей Орлов', '1979-08-03'],
  ['Анна Кузнецова', '1993-02-25'], ['Илья Смирнов', '1989-10-14'],
  ['Софья Белова', '1999-06-08'], ['Никита Романов', '1984-12-19'],
  ['Виктория Миронова', '1995-03-16'], ['Артём Васильев', '1975-07-26'],
  ['Дарья Андреева', '1997-09-10'], ['Павел Козлов', '1988-01-27'],
  ['Ольга Фёдорова', '1981-05-04'], ['Роман Егоров', '1991-04-02'],
].map(([fullName, birthDate], index) => ({
  id: index + 1, fullName, birthDate,
  recordNumber: 'МК-' + String(index + 41).padStart(4, '0'),
  phone: '+7 000 000-00-' + String(index + 1).padStart(2, '0'),
}))

const specialties = [
  { id: 1, name: 'Терапия' }, { id: 2, name: 'Кардиология' },
  { id: 3, name: 'Неврология' }, { id: 4, name: 'Офтальмология' },
]

const doctors = [
  { id: 1, fullName: 'Елена Морозова', licenseNumber: 'Л-1001', specialtyId: 1, active: true },
  { id: 2, fullName: 'Дмитрий Волков', licenseNumber: 'Л-1002', specialtyId: 2, active: true },
  { id: 3, fullName: 'Ольга Лебедева', licenseNumber: 'Л-1003', specialtyId: 3, active: true },
  { id: 4, fullName: 'Сергей Ковалёв', licenseNumber: 'Л-1004', specialtyId: 1, active: true },
  { id: 5, fullName: 'Наталья Зайцева', licenseNumber: 'Л-1005', specialtyId: 4, active: false },
]

const diagnoses = [
  { id: 1, code: 'J06.9', name: 'Острая инфекция верхних дыхательных путей' },
  { id: 2, code: 'I10', name: 'Эссенциальная гипертензия' },
  { id: 3, code: 'G44.2', name: 'Головная боль напряжённого типа' },
  { id: 4, code: 'Z00.0', name: 'Общий медицинский осмотр' },
]

const clinical = (diagnosisId: number, prescriptions: ClinicalResult['prescriptions'] = []): ClinicalResult => ({
  conclusion: 'Осмотр проведён. Результаты и рекомендации обсуждены с пациентом.',
  diagnoses: [{ diagnosisId, primary: true, note: '' }],
  prescriptions,
})

export function createDemoClinic(day = currentDay()): ClinicData {
  const appointments: Appointment[] = []
  function add(date: string, time: string, patientId: number, doctorId: number, status: Status, result?: ClinicalResult, complaint = '') {
    appointments.push({
      id: appointments.length + 1, patientId, doctorId, status, result, complaint,
      scheduledAt: atClinicTime(date, time), duration: 30,
    })
  }
  add(day, '09:00', 1, 1, 'completed', clinical(1), 'Плановый осмотр')
  add(day, '09:30', 2, 1, 'completed', clinical(4))
  add(day, '10:00', 3, 2, 'scheduled', undefined, 'Повторный приём')
  add(day, '10:30', 4, 3, 'scheduled', undefined, 'Консультация')
  add(day, '11:15', 5, 1, 'cancelled')
  add(day, '11:30', 6, 4, 'scheduled')
  add(day, '12:00', 7, 2, 'completed', clinical(2))
  add(day, '13:00', 8, 1, 'scheduled')
  add(shiftDay(day, 1), '09:00', 3, 1, 'scheduled')
  add(shiftDay(day, 2), '11:00', 4, 3, 'scheduled')
  add(shiftDay(day, 3), '10:30', 9, 2, 'scheduled')
  add(shiftDay(day, -9), '09:00', 1, 1, 'completed', clinical(4))
  add(shiftDay(day, -7), '09:30', 10, 4, 'completed')
  add(shiftDay(day, -6), '11:00', 11, 2, 'completed', clinical(2))
  add(shiftDay(day, -5), '12:00', 12, 3, 'completed', clinical(3))
  add(shiftDay(day, -3), '11:30', 2, 1, 'completed', clinical(4, [{ medication: 'Тестовый препарат', dose: 1, unit: 'мг', timesPerDay: 1, days: 5, instructions: 'Демонстрационная запись' }]))
  const [year, month] = day.split('-').map(Number)
  for (const [offset, count] of [[-2, 2], [0, 2]]) {
    const reportMonth = new Date(Date.UTC(year, month - 1 + offset, 1)).toISOString().slice(0, 7)
    for (let index = 0; index < count; index++) {
      add(reportMonth + '-01', '15:' + String(index * 30).padStart(2, '0'), index + 10, 4, 'completed', clinical(1))
    }
  }
  return structuredClone({ patients, specialties, doctors, diagnoses, appointments })
}
