import { demoGateway, demoSelf } from './demo'
import type { SelfGateway, ClinicData, ClinicGateway, Directory, NewRecord, ReportFilters, ReportId, ReportResult } from './model'
import { ClinicError, reportPageSize } from './model'
import { atClinicTime, shiftDay, weekStart } from './dates'

const baseUrl = (import.meta.env.VITE_API_BASE_URL || '/api').replace(/\/$/, '')
export const isDemo = import.meta.env.VITE_DATA_MODE === 'demo'

const serverErrors: Record<string, string> = {
  doctor_busy: 'Врач уже занят в это время. Выберите другой интервал.',
  patient_busy: 'У пациента уже есть приём в это время.',
  invalid_status: 'Статус приёма изменился. Обновите данные.',
  linked_record: 'У записи есть связанные данные. Удаление недоступно.',
  inactive_doctor: 'Врач больше не ведёт приём. Выберите другого врача.',
  duplicate_record: 'Запись с таким номером или кодом уже существует.',
}

async function request<T>(path: string, method = 'GET', body?: unknown): Promise<T> {
  let response: Response
  try {
    response = await fetch(baseUrl + path, {
      method, credentials: 'same-origin', signal: AbortSignal.timeout(10_000),
      headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
      body: body === undefined ? undefined : JSON.stringify(body),
    })
  } catch {
    throw new ClinicError('network', 'Сервер недоступен. Проверьте подключение и повторите попытку.')
  }
  if (!response.ok) {
    const error = await response.json().catch(() => ({})) as { code?: string; message?: string }
    const fallback = response.status === 404 ? 'Запись или маршрут API не найдены.' :
      response.status === 422 ? 'Проверьте заполненные поля.' :
      response.status === 401 || response.status === 403 ? 'Недостаточно прав для этого действия.' :
      'Сервер не смог выполнить запрос.'
    throw new ClinicError(error.code ?? String(response.status), serverErrors[error.code ?? ''] ?? error.message ?? fallback)
  }
  if (response.status === 204) return undefined as T
  try {
    return await response.json() as T
  } catch {
    throw new ClinicError('invalid_response', 'Сервер вернул ответ в неподдерживаемом формате.')
  }
}

async function list<K extends keyof ClinicData>(resource: K): Promise<ClinicData[K]> {
  const items = []
  const pageSize = 100
  for (let offset = 0; ; offset += pageSize) {
    const page = await request<{ items: ClinicData[K]; total: number }>('/' + resource + '?limit=' + pageSize + '&offset=' + offset + '&sort=id')
    if (!Array.isArray(page.items) || !Number.isSafeInteger(page.total) || page.total < 0) {
      throw new ClinicError('invalid_response', 'Не удалось прочитать список ' + resource + '.')
    }
    items.push(...page.items)
    if (items.length >= page.total || page.items.length < pageSize) return items as ClinicData[K]
  }
}

const httpGateway: ClinicGateway = {
  async load(role) {
    if (role === 'patient' || role === 'registrar') {
      const [doctors, specialties, diagnoses] = await Promise.all([
        list('doctors'), list('specialties'), role === 'registrar' ? list('diagnoses') : [],
      ])
      return { doctors, specialties, diagnoses, patients: [], appointments: [] }
    }
    const [patients, doctors, specialties, diagnoses, appointments] = await Promise.all([
      list('patients'), list('doctors'), list('specialties'), list('diagnoses'), list('appointments'),
    ])
    return { patients, doctors, specialties, diagnoses, appointments }
  },
  async save<K extends Directory>(directory: K, record: NewRecord<K>, id?: number) {
    const url = '/' + directory
    if (id === undefined) return (await request<{ id: number }>(url, 'POST', record)).id
    await request(url + '/' + id, 'PATCH', record)
    return id
  },
  async remove(directory, id) {
    await request('/' + directory + '/' + id, 'DELETE')
  },
  async book(booking) {
    const { patient, ...details } = booking
    const result = 'id' in patient
      ? await request<{ id: number }>('/appointments', 'POST', { ...details, patientId: patient.id })
      : await request<{ id: number }>('/appointments/register-and-book', 'POST', { ...details, patient: patient.registration })
    return result.id
  },
  async reschedule(id, time) {
    await request('/appointments/' + id + '/reschedule', 'POST', time)
  },
  async cancel(id) {
    await request('/appointments/' + id + '/cancel', 'POST')
  },
  async close(id, result) {
    await request('/appointments/' + id + '/close', 'POST', result)
  },
  async report(id: ReportId, filters: ReportFilters, offset = 0) {
    const query = new URLSearchParams()
    for (const [key, value] of Object.entries(filters)) {
      if (value !== undefined && value !== '') query.set(key, String(value))
    }
    if (filters.from && filters.to) {
      if (id === 'weekly-workload') {
        query.set('from', weekStart(filters.from))
        query.set('to', shiftDay(weekStart(filters.to), 7))
      } else {
        query.set('from', atClinicTime(filters.from, '00:00'))
        query.set('to', atClinicTime(shiftDay(filters.to, 1), '00:00'))
      }
    }
    query.set('limit', String(reportPageSize))
    query.set('offset', String(offset))
    const result = await request<ReportResult>('/reports/' + id + '?' + query)
    if (!Array.isArray(result.columns) || !Array.isArray(result.rows) || !Number.isSafeInteger(result.total)) {
      throw new ClinicError('invalid_response', 'Сервер вернул отчёт в неподдерживаемом формате.')
    }
    return result
  },
}

const httpSelf: SelfGateway = {
  register: input => request('/self/register', 'POST', input),
  identify: ({ recordNumber }) => request('/self/identify', 'POST', { recordNumber }),
  async visits({ recordNumber }) {
    return (await request<{ items: ClinicData['appointments'] }>('/self/appointments/list', 'POST', { recordNumber })).items
  },
  async slots({ recordNumber }, doctorId, day, appointmentId) {
    return (await request<{ slots: string[] }>('/self/slots', 'POST', { recordNumber, doctorId, day, appointmentId })).slots
  },
  async book({ recordNumber }, doctorId, scheduledAt, complaint) {
    await request('/self/appointments', 'POST', { recordNumber, doctorId, scheduledAt, complaint })
  },
  async move({ recordNumber }, id, scheduledAt) {
    await request('/self/appointments/' + id + '/reschedule', 'POST', { recordNumber, scheduledAt })
  },
  async cancel({ recordNumber }, id) {
    await request('/self/appointments/' + id + '/cancel', 'POST', { recordNumber })
  },
}

export const selfGateway = isDemo ? demoSelf : httpSelf
export const gateway = isDemo ? demoGateway : httpGateway
