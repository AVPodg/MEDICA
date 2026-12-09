import type { Appointment, ClinicData, ReportFilters, ReportId, ReportResult } from './model'
import { byId, ClinicError, statuses } from './model'
import { atClinicTime, dateKey, fullTime, shiftDay } from './dates'

export const reportCatalog: Record<ReportId, { title: string; description: string; filters: (keyof ReportFilters)[]; columns: string[] }> = {
  'weekly-workload': { title: 'Нагрузка врачей', description: 'Приёмы, минуты и доля отмен по неделям', filters: ['from', 'to', 'specialtyId'], columns: ['Неделя с', 'Врач', 'Специальность', 'Всего', 'Завершено', 'Отменено', 'Доля отмен', 'Минут', 'Ранг'] },
  'monthly-diagnoses': { title: 'Динамика диагнозов', description: 'Основные диагнозы по месяцам и их изменение', filters: ['from', 'to', 'specialtyId'], columns: ['Месяц', 'Код', 'Диагноз', 'Визитов', 'Изменение'] },
  'doctor-schedule': { title: 'Расписание врача', description: 'Приёмы выбранного врача за период', filters: ['from', 'to', 'doctorId'], columns: ['Дата и время', 'Пациент', 'Врач', 'Минут', 'Статус'] },
  'patient-history': { title: 'История пациента', description: 'Визиты, заключения и основные диагнозы', filters: ['patientId'], columns: ['Дата и время', 'Врач', 'Статус', 'Заключение', 'Основной диагноз'] },
  'without-booking': { title: 'Без будущей записи', description: 'Пациенты, которые уже посещали поликлинику', filters: ['asOf'], columns: ['Медкарта', 'Пациент'] },
  'without-conclusion': { title: 'Без заключения', description: 'Завершённые приёмы без заключения', filters: [], columns: ['Дата и время', 'Пациент', 'Врач'] },
  'frequent-diagnoses': { title: 'Частые диагнозы', description: 'Основные диагнозы с заданной частотой', filters: ['from', 'to', 'specialtyId', 'minimum'], columns: ['Код', 'Диагноз', 'Визитов'] },
  'prescriptions': { title: 'Назначения за период', description: 'Поиск по препарату и специальности', filters: ['from', 'to', 'specialtyId', 'medication'], columns: ['Дата и время', 'Пациент', 'Врач', 'Препарат', 'Доза', 'Раз в сутки', 'Дней', 'Указания'] },
}

const orderByTime = (left: Appointment, right: Appointment) =>
  Date.parse(left.scheduledAt) - Date.parse(right.scheduledAt) || left.id - right.id

function weekStart(day: string) {
  const weekday = new Date(atClinicTime(day, '12:00')).getUTCDay()
  return shiftDay(day, -((weekday + 6) % 7))
}

function nextMonth(month: string) {
  const date = new Date(month + '-01T00:00:00Z')
  date.setUTCMonth(date.getUTCMonth() + 1)
  return date.toISOString().slice(0, 7)
}

export function calculateReport(data: ClinicData, report: ReportId, filters: ReportFilters): ReportResult {
  const { columns } = reportCatalog[report]
  const { from, to, specialtyId, doctorId, patientId, minimum, medication, asOf } = filters
  if (from && to && from > to) throw new ClinicError('validation', 'Начало периода не может быть позже окончания.')
  const visits = [...data.appointments].sort(orderByTime)
  const doctorName = (id: number) => byId(data.doctors, id)?.fullName ?? '—'
  const patientName = (id: number) => byId(data.patients, id)?.fullName ?? '—'
  const inPeriod = (day: string) => (!from || day >= from) && (!to || day <= to)
  const withSpecialty = visits.filter(visit => byId(data.doctors, visit.doctorId)?.specialtyId === specialtyId)
  const primaryId = (visit: Appointment) => visit.result?.diagnoses.find(item => item.primary)?.diagnosisId
  const completedInPeriod = withSpecialty.filter(visit => visit.status === 'completed' && inPeriod(dateKey(visit.scheduledAt)))
  let rows: ReportResult['rows']

  switch (report) {
    case 'doctor-schedule':
      rows = visits.filter(visit => visit.doctorId === doctorId && inPeriod(dateKey(visit.scheduledAt)))
        .map(visit => [fullTime(visit.scheduledAt), patientName(visit.patientId), doctorName(visit.doctorId), visit.duration, statuses[visit.status]])
      break
    case 'patient-history':
      rows = visits.filter(visit => visit.patientId === patientId).reverse().map(visit => [
        fullTime(visit.scheduledAt), doctorName(visit.doctorId), statuses[visit.status],
        visit.result?.conclusion ?? null, byId(data.diagnoses, primaryId(visit) ?? 0)?.name ?? null,
      ])
      break
    case 'without-booking': {
      const checkpoint = Date.parse(asOf ?? new Date().toISOString())
      const pastPatients = new Set(visits.filter(visit => visit.status === 'completed').map(visit => visit.patientId))
      const bookedPatients = new Set(visits.filter(visit => visit.status === 'scheduled' && Date.parse(visit.scheduledAt) > checkpoint)
        .map(visit => visit.patientId))
      rows = data.patients.filter(patient => pastPatients.has(patient.id) && !bookedPatients.has(patient.id))
        .map(patient => [patient.recordNumber, patient.fullName])
      break
    }
    case 'without-conclusion':
      rows = visits.filter(visit => visit.status === 'completed' && !visit.result?.conclusion).reverse()
        .map(visit => [fullTime(visit.scheduledAt), patientName(visit.patientId), doctorName(visit.doctorId)])
      break
    case 'frequent-diagnoses': {
      const counts = new Map<number, number>()
      for (const visit of completedInPeriod) {
        const id = primaryId(visit)
        if (id !== undefined) counts.set(id, (counts.get(id) ?? 0) + 1)
      }
      rows = data.diagnoses.map(diagnosis => ({ ...diagnosis, count: counts.get(diagnosis.id) ?? 0 }))
        .filter(diagnosis => diagnosis.count >= (minimum ?? 1))
        .sort((left, right) => right.count - left.count || left.code.localeCompare(right.code))
        .map(diagnosis => [diagnosis.code, diagnosis.name, diagnosis.count])
      break
    }
    case 'prescriptions':
      rows = withSpecialty.filter(visit => inPeriod(dateKey(visit.scheduledAt))).flatMap(visit =>
        (visit.result?.prescriptions ?? []).filter(item => item.medication === medication).map(item => [
          fullTime(visit.scheduledAt), patientName(visit.patientId), doctorName(visit.doctorId), item.medication,
          item.dose + ' ' + item.unit, item.timesPerDay, item.days, item.instructions,
        ]))
      break
    case 'weekly-workload': {
      type WeeklyTotal = { week: string; doctorId: number; total: number; complete: number; cancelled: number; minutes: number }
      const totals = new Map<string, WeeklyTotal>()
      for (const visit of withSpecialty) {
        const week = weekStart(dateKey(visit.scheduledAt))
        if (!inPeriod(week)) continue
        const key = week + '/' + visit.doctorId
        const row = totals.get(key) ?? { week, doctorId: visit.doctorId, total: 0, complete: 0, cancelled: 0, minutes: 0 }
        row.total++
        if (visit.status === 'completed') row.complete++
        if (visit.status === 'cancelled') row.cancelled++
        else row.minutes += visit.duration
        totals.set(key, row)
      }
      const specialty = byId(data.specialties, specialtyId ?? 0)?.name ?? '—'
      let currentWeek = '', previousMinutes = -1, orderInWeek = 0, rank = 0
      rows = [...totals.values()].sort((left, right) => left.week.localeCompare(right.week) ||
        right.minutes - left.minutes || left.doctorId - right.doctorId).map(row => {
        if (row.week !== currentWeek) {
          currentWeek = row.week
          previousMinutes = -1
          orderInWeek = 0
        }
        orderInWeek++
        if (row.minutes !== previousMinutes) rank = orderInWeek
        previousMinutes = row.minutes
        return [row.week, doctorName(row.doctorId), specialty, row.total, row.complete, row.cancelled,
          (row.cancelled / row.total).toLocaleString('ru', { style: 'percent', maximumFractionDigits: 1 }), row.minutes, rank]
      })
      break
    }
    case 'monthly-diagnoses': {
      const months: string[] = []
      for (let month = from?.slice(0, 7) ?? ''; month && to && month <= to.slice(0, 7); month = nextMonth(month)) {
        months.push(month)
      }
      const counts = new Map<string, number>()
      for (const visit of completedInPeriod) {
        const key = primaryId(visit) + '/' + dateKey(visit.scheduledAt).slice(0, 7)
        counts.set(key, (counts.get(key) ?? 0) + 1)
      }
      rows = [...data.diagnoses].sort((left, right) => left.code.localeCompare(right.code)).flatMap(diagnosis => {
        let previous: number | null = null
        return months.map(month => {
          const count = counts.get(diagnosis.id + '/' + month) ?? 0
          const change: number | null = previous === null ? null : count - previous
          previous = count
          return [month, diagnosis.code, diagnosis.name, count, change]
        })
      })
      break
    }
  }
  return { columns, rows }
}
