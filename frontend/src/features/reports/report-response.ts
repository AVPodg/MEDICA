import type { ClinicData, ReportId, ReportResult, Status } from '../../data/model'
import { byId, statuses } from '../../data/model'
import { fullTime } from '../../data/dates'
import { reportCatalog } from '../../data/reports'

export function presentReport(id: ReportId, result: ReportResult, data: ClinicData): ReportResult {
  const rows = result.rows.map(values => {
    const row = Object.fromEntries(result.columns.map((column, index) => [column, values[index]]))
    const patientName = () => byId(data.patients, Number(row.patientId))?.fullName ?? 'Пациент #' + row.patientId
    const doctorName = () => byId(data.doctors, Number(row.doctorId))?.fullName ?? 'Врач #' + row.doctorId
    const scheduledAt = () => fullTime(String(row.scheduledAt))
    const status = () => statuses[row.status as Status] ?? row.status

    switch (id) {
      case 'doctor-schedule':
        return [scheduledAt(), row.patientName, row.doctorName, row.duration, status()]
      case 'patient-history':
        return [scheduledAt(), row.doctorName, status(), row.conclusion,
          row.primaryDiagnosisCode ? row.primaryDiagnosisCode + ' · ' + row.primaryDiagnosisName : null]
      case 'without-booking':
        return [row.recordNumber, row.fullName]
      case 'without-conclusion':
        return [scheduledAt(), patientName(), doctorName()]
      case 'frequent-diagnoses':
        return [row.code, row.name, row.visitCount]
      case 'prescriptions':
        return [scheduledAt(), patientName(), row.doctorName, row.medication,
          row.dose + ' ' + row.unit, row.timesPerDay, row.days, row.instructions]
      case 'weekly-workload':
        return [row.weekStart, row.doctorName, row.specialtyName, row.totalAppointments,
          row.completedAppointments, row.cancelledAppointments,
          Number(row.cancellationRate).toLocaleString('ru', { style: 'percent', maximumFractionDigits: 1 }),
          row.bookedMinutes, row.workloadRank]
      case 'monthly-diagnoses':
        return [String(row.monthStart).slice(0, 7), row.diagnosisCode, row.diagnosisName, row.visitCount, row.visitCountChange]
    }
  })
  return { columns: reportCatalog[id].columns, rows, total: result.total }
}
