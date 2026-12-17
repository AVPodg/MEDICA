import { atClinicTime, clockTime } from './dates'
import type { Card, SelfGateway, Booking, BookingTime, ClinicData, ClinicGateway, ClinicalResult, Directory, NewRecord } from './model'
import { byId, ClinicError, reportPageSize } from './model'
import { createDemoClinic } from './seed'
import { calculateReport } from './reports'

const storageKey = 'medica.demo.v1'

function readDemoClinic() {
  const saved = localStorage.getItem(storageKey)
  if (saved) {
    try {
      return JSON.parse(saved) as ClinicData
    } catch {
      localStorage.removeItem(storageKey)
    }
  }
  const clinic = createDemoClinic()
  localStorage.setItem(storageKey, JSON.stringify(clinic))
  return clinic
}

function updateDemoClinic<T>(apply: (clinic: ClinicData) => T): T {
  const clinic = readDemoClinic()
  const result = apply(clinic)
  localStorage.setItem(storageKey, JSON.stringify(clinic))
  return result
}

const invalid = (message: string): never => { throw new ClinicError('validation', message) }
const nextId = (rows: { id: number }[]) => Math.max(0, ...rows.map(row => row.id)) + 1
const matches = (left: string, right: string) => left.toLocaleLowerCase('ru') === right.toLocaleLowerCase('ru')

function saveRecord<K extends Directory>(clinic: ClinicData, directory: K, record: NewRecord<K>, id?: number): number {
  const rows = clinic[directory] as (NewRecord<K> & { id: number })[]
  if (id !== undefined && !byId(rows, id)) throw new ClinicError('not_found', 'Запись не найдена.')
  const keys = { patients: 'recordNumber', doctors: 'licenseNumber', specialties: 'name', diagnoses: 'code' } as const
  const key = keys[directory]
  const value = (record as unknown as Record<string, string>)[key]
  const duplicate = rows.some(row => row.id !== id && matches((row as unknown as Record<string, string>)[key], value))
  if (duplicate) throw new ClinicError('duplicate', 'Запись с таким номером, кодом или названием уже существует.')
  const recordId = id ?? nextId(rows)
  if (id === undefined) rows.push({ ...record, id: recordId })
  else rows[rows.findIndex(row => row.id === id)] = { ...record, id: recordId }
  return recordId
}

function checkBookingTime(clinic: ClinicData, time: BookingTime, doctorId: number, patientId: number, ignoredId?: number) {
  const doctor = byId(clinic.doctors, doctorId)
  if (!doctor?.active) invalid('Выберите действующего врача.')
  const start = Date.parse(time.scheduledAt)
  if (!Number.isFinite(start) || !Number.isInteger(time.duration) || time.duration < 10 || time.duration > 240) {
    invalid('Укажите дату, время и длительность от 10 до 240 минут.')
  }
  const end = start + time.duration * 60_000
  const overlapping = clinic.appointments.filter(visit => {
    if (visit.id === ignoredId || visit.status === 'cancelled') return false
    const visitStart = Date.parse(visit.scheduledAt)
    return start < visitStart + visit.duration * 60_000 && visitStart < end
  })
  if (overlapping.some(visit => visit.doctorId === doctorId)) {
    throw new ClinicError('doctor_busy', 'Врач уже занят в это время. Выберите другой интервал.')
  }
  if (overlapping.some(visit => visit.patientId === patientId)) {
    throw new ClinicError('patient_busy', 'У пациента уже есть приём в это время.')
  }
}

function getScheduledAppointment(clinic: ClinicData, id: number) {
  const visit = byId(clinic.appointments, id)
  if (!visit) throw new ClinicError('not_found', 'Приём не найден.')
  if (visit.status !== 'scheduled') throw new ClinicError('invalid_status', 'Действие доступно для запланированного приёма.')
  return visit
}

function validateResult(clinic: ClinicData, result: ClinicalResult) {
  if (!result.conclusion.trim()) invalid('Заполните заключение.')
  const diagnosisIds = result.diagnoses.map(diagnosis => diagnosis.diagnosisId)
  if (diagnosisIds.some(id => !byId(clinic.diagnoses, id))) invalid('Выберите диагнозы из справочника.')
  if (new Set(diagnosisIds).size !== diagnosisIds.length) invalid('Диагнозы не должны повторяться.')
  if (diagnosisIds.length > 0 && result.diagnoses.filter(diagnosis => diagnosis.primary).length !== 1) {
    invalid('Укажите один основной диагноз.')
  }
  for (const prescription of result.prescriptions) {
    const valid = prescription.medication.trim() && prescription.unit.trim() &&
      prescription.dose >= 0.01 && prescription.dose <= 999999.99 &&
      Math.round(prescription.dose * 100) / 100 === prescription.dose &&
      Number.isInteger(prescription.timesPerDay) && prescription.timesPerDay >= 1 && prescription.timesPerDay <= 12 &&
      Number.isInteger(prescription.days) && prescription.days >= 1 && prescription.days <= 365
    if (!valid) invalid('Проверьте препарат, дозу, кратность и длительность назначения.')
  }
}

export const demoGateway: ClinicGateway = {
  async load(role) {
    const data = readDemoClinic()
    if (role === 'patient' || role === 'registrar') {
      return { ...data, patients: [], appointments: [], diagnoses: role === 'patient' ? [] : data.diagnoses }
    }
    return data
  },
  async save(directory, record, id) {
    return updateDemoClinic(clinic => saveRecord(clinic, directory, record, id))
  },
  async remove(directory, id) {
    updateDemoClinic(clinic => {
      const linked = {
        patients: () => clinic.appointments.some(visit => visit.patientId === id),
        doctors: () => clinic.appointments.some(visit => visit.doctorId === id),
        specialties: () => clinic.doctors.some(doctor => doctor.specialtyId === id),
        diagnoses: () => clinic.appointments.some(visit => visit.result?.diagnoses.some(item => item.diagnosisId === id)),
      }
      if (linked[directory]()) throw new ClinicError('linked_record', 'У записи есть связанные данные. Удаление недоступно.')
      const rows = clinic[directory]
      const index = rows.findIndex(row => row.id === id)
      if (index < 0) throw new ClinicError('not_found', 'Запись не найдена.')
      rows.splice(index, 1)
    })
  },
  async book(booking: Booking) {
    return updateDemoClinic(clinic => {
      const patientId = 'id' in booking.patient
        ? booking.patient.id
        : saveRecord(clinic, 'patients', booking.patient.registration)
      if (!byId(clinic.patients, patientId)) throw new ClinicError('not_found', 'Пациент не найден.')
      checkBookingTime(clinic, booking, booking.doctorId, patientId)
      const id = nextId(clinic.appointments)
      const { doctorId, complaint, duration, scheduledAt } = booking
      clinic.appointments.push({ id, patientId, doctorId, complaint, duration, scheduledAt, status: 'scheduled' })
      return id
    })
  },
  async reschedule(id, time) {
    updateDemoClinic(clinic => {
      const visit = getScheduledAppointment(clinic, id)
      checkBookingTime(clinic, time, visit.doctorId, visit.patientId, id)
      Object.assign(visit, time)
    })
  },
  async cancel(id) {
    updateDemoClinic(clinic => { getScheduledAppointment(clinic, id).status = 'cancelled' })
  },
  async close(id, result) {
    updateDemoClinic(clinic => {
      const visit = getScheduledAppointment(clinic, id)
      validateResult(clinic, result)
      visit.result = result
      visit.status = 'completed'
    })
  },
  async report(id, filters, offset = 0) {
    const result = calculateReport(readDemoClinic(), id, filters)
    return { ...result, rows: result.rows.slice(offset, offset + reportPageSize) }
  },
}

function identify(clinic: ClinicData, card: Card) {
  const patient = clinic.patients.find(p => p.recordNumber === card.recordNumber && p.birthDate === card.birthDate)
  if (!patient) throw new ClinicError('not_found', 'Проверьте номер медкарты и дату рождения.')
  return patient
}

function ownFutureVisit(clinic: ClinicData, card: Card, id: number) {
  const patient = identify(clinic, card)
  const visit = getScheduledAppointment(clinic, id)
  if (visit.patientId !== patient.id || Date.parse(visit.scheduledAt) <= Date.now()) invalid('Приём недоступен.')
  return visit
}

function validSlot(scheduledAt: string, duration: number) {
  const [hours, minutes] = clockTime(scheduledAt).split(':').map(Number)
  return Date.parse(scheduledAt) > Date.now() && Date.parse(scheduledAt) % 1800000 === 0 &&
    hours >= 8 && hours * 60 + minutes + duration <= 1200
}

export const demoSelf: SelfGateway = {
  async register(input) {
    return updateDemoClinic(clinic => {
      let number = nextId(clinic.patients)
      while (clinic.patients.some(p => p.recordNumber === 'МК-Д' + number)) number++
      const record = { ...input, recordNumber: 'МК-Д' + number }
      return { ...record, id: saveRecord(clinic, 'patients', record) }
    })
  },
  async identify(card) { return identify(readDemoClinic(), card) },
  async visits(card) {
    const clinic = readDemoClinic()
    const patient = identify(clinic, card)
    return clinic.appointments.filter(v => v.patientId === patient.id).map(v => ({ ...v, result: null }))
  },
  async slots(card, doctorId, day, appointmentId) {
    const clinic = readDemoClinic()
    const patient = identify(clinic, card)
    const visit = appointmentId === undefined ? undefined : ownFutureVisit(clinic, card, appointmentId)
    if (visit && visit.doctorId !== doctorId) invalid('Нельзя изменить врача.')
    const duration = visit?.duration ?? 30
    const times = []
    for (let i = 0; i < 24; i++) {
      const time = String(8 + Math.floor(i / 2)).padStart(2, '0') + (i % 2 ? ':30' : ':00')
      const scheduledAt = atClinicTime(day, time)
      if (!validSlot(scheduledAt, duration)) continue
      try {
        checkBookingTime(clinic, { scheduledAt, duration }, doctorId, patient.id, appointmentId)
        times.push(time)
      } catch (error) {
        if (!(error instanceof ClinicError && ['doctor_busy', 'patient_busy'].includes(error.code))) throw error
      }
    }
    return times
  },
  async book(card, doctorId, scheduledAt, complaint) {
    const { id } = identify(readDemoClinic(), card)
    if (!validSlot(scheduledAt, 30)) invalid('Выберите свободное время.')
    await demoGateway.book({ patient: { id }, doctorId, scheduledAt, complaint, duration: 30 })
  },
  async move(card, id, scheduledAt) {
    const { duration } = ownFutureVisit(readDemoClinic(), card, id)
    if (!validSlot(scheduledAt, duration)) invalid('Выберите свободное время.')
    await demoGateway.reschedule(id, { scheduledAt, duration })
  },
  async cancel(card, id) {
    ownFutureVisit(readDemoClinic(), card, id)
    await demoGateway.cancel(id)
  },
}
