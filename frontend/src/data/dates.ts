export const clinicZone = 'Europe/Moscow'

export function dateKey(date: Date | string = new Date()) {
  return new Intl.DateTimeFormat('sv-SE', {
    timeZone: clinicZone, year: 'numeric', month: '2-digit', day: '2-digit',
  }).format(new Date(date))
}

export function shiftDay(day: string, step: number) {
  const date = new Date(day + 'T12:00:00+03:00')
  date.setUTCDate(date.getUTCDate() + step)
  return dateKey(date)
}

export function weekStart(day: string) {
  const weekday = new Date(day + 'T12:00:00+03:00').getUTCDay()
  return shiftDay(day, -((weekday + 6) % 7))
}

export const atClinicTime = (day: string, time: string) => day + 'T' + time + ':00+03:00'

export const clockTime = (date: string) =>
  new Intl.DateTimeFormat('ru-RU', {
    timeZone: clinicZone, hour: '2-digit', minute: '2-digit', hourCycle: 'h23',
  }).format(new Date(date))

export const dateLabel = (day: string, options: Intl.DateTimeFormatOptions = { day: 'numeric', month: 'long', year: 'numeric' }) =>
  new Intl.DateTimeFormat('ru-RU', { ...options, timeZone: clinicZone })
    .format(new Date(day + 'T12:00:00+03:00'))

export const fullTime = (iso: string) => dateLabel(dateKey(iso)) + ', ' + clockTime(iso)

export const currentDay = () => dateKey()
