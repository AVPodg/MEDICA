export type Role = 'patient' | 'registrar' | 'doctor' | 'analyst'
export type Status = 'scheduled' | 'completed' | 'cancelled'

export const roles: Record<Role, string> = {
  patient: 'Пациент',
  registrar: 'Регистратор',
  doctor: 'Врач',
  analyst: 'Аналитик',
}

export const statuses: Record<Status, string> = {
  scheduled: 'Запланирован',
  completed: 'Завершён',
  cancelled: 'Отменён',
}

export interface Slot {
  doctorId: number
  specialtyId: number
  day: string
  time: string
}

export interface Patient {
  id: number
  fullName: string
  recordNumber: string
  birthDate: string
  phone: string
}

export interface Specialty {
  id: number
  name: string
}

export interface Doctor {
  id: number
  fullName: string
  licenseNumber: string
  specialtyId: number
  active: boolean
}

export interface Diagnosis {
  id: number
  code: string
  name: string
}

export interface VisitDiagnosis {
  diagnosisId: number
  primary: boolean
  note: string
}

export interface Prescription {
  medication: string
  dose: number
  unit: string
  timesPerDay: number
  days: number
  instructions: string
}

export interface AppointmentResult {
  conclusion: string | null
  diagnoses: VisitDiagnosis[]
  prescriptions: Prescription[]
}

export interface ClinicalResult extends AppointmentResult {
  conclusion: string
}

export interface BookingTime {
  scheduledAt: string
  duration: number
}

export interface Appointment extends BookingTime {
  id: number
  patientId: number
  doctorId: number
  status: Status
  complaint: string
  result?: AppointmentResult | null
}

export interface ClinicData {
  patients: Patient[]
  doctors: Doctor[]
  specialties: Specialty[]
  diagnoses: Diagnosis[]
  appointments: Appointment[]
}

export type Directory = 'patients' | 'doctors' | 'specialties' | 'diagnoses'
export type NewRecord<K extends Directory> = Omit<ClinicData[K][number], 'id'>
export type Booking = BookingTime & {
  patient: { id: number } | { registration: NewRecord<'patients'> }
  doctorId: number
  complaint: string
}

export type ReportId = 'doctor-schedule' | 'patient-history' | 'without-booking' |
  'without-conclusion' | 'frequent-diagnoses' | 'prescriptions' | 'weekly-workload' | 'monthly-diagnoses'

export interface ReportFilters {
  from?: string
  to?: string
  specialtyId?: number
  doctorId?: number
  patientId?: number
  medication?: string
  minimum?: number
  asOf?: string
}

export interface ReportResult {
  columns: string[]
  rows: (string | number | null)[][]
  total: number
}

export const reportPageSize = 20

export type Card = Pick<Patient, 'recordNumber' | 'birthDate'>
export interface SelfGateway {
  register(input: Omit<Patient, 'id' | 'recordNumber'>): Promise<Patient>
  identify(card: Card): Promise<Patient>
  visits(card: Card): Promise<Appointment[]>
  slots(card: Card, doctorId: number, day: string, appointmentId?: number): Promise<string[]>
  book(card: Card, doctorId: number, scheduledAt: string, complaint: string): Promise<void>
  move(card: Card, id: number, scheduledAt: string): Promise<void>
  cancel(card: Card, id: number): Promise<void>
}

export interface ClinicGateway {
  load(role?: Role): Promise<ClinicData>
  save<K extends Directory>(directory: K, record: NewRecord<K>, id?: number): Promise<number>
  remove(directory: Directory, id: number): Promise<void>
  book(booking: Booking): Promise<number>
  reschedule(id: number, time: BookingTime): Promise<void>
  cancel(id: number): Promise<void>
  close(id: number, result: ClinicalResult): Promise<void>
  report(id: ReportId, filters: ReportFilters, offset?: number): Promise<ReportResult>
}

export const emptyClinic: ClinicData = {
  patients: [], doctors: [], specialties: [], diagnoses: [], appointments: [],
}

export const byId = <T extends { id: number }>(records: T[], id: number) =>
  records.find(record => record.id === id)

export class ClinicError extends Error {
  constructor(public readonly code: string, message: string) {
    super(message)
    this.name = 'ClinicError'
  }
}

export const errorMessage = (error: unknown) =>
  error instanceof Error ? error.message : 'Не удалось выполнить действие.'
