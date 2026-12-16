import type { Role } from '../data/model'

export const sections = [
  { id: 'overview', name: 'Запись к врачу', roles: ['registrar'] },
  { id: 'dashboard', name: 'Обзор', roles: ['registrar', 'doctor', 'analyst'] },
  { id: 'schedule', name: 'Расписание', roles: ['registrar', 'doctor', 'analyst'] },
  { id: 'patients', name: 'Пациенты', roles: ['registrar', 'doctor'] },
  { id: 'clinical', name: 'Приём врача', roles: ['doctor'] },
  { id: 'reports', name: 'Отчёты', roles: ['analyst'] },
  { id: 'directories', name: 'Справочники', roles: ['registrar'] },
] as const

export type Page = (typeof sections)[number]['id']
export function readPage(): Page {
  const page = window.location.hash.slice(1)
  return sections.find(section => section.id === page)?.id ?? 'overview'
}

export function readRole(): Role {
  const role = localStorage.getItem('medica.workspace.role') ?? import.meta.env.VITE_WORKSPACE_ROLE
  return role === 'doctor' || role === 'analyst' ? role : 'registrar'
}
