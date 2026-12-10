import { Children, cloneElement, isValidElement, useEffect, useId, useRef, useState } from 'react'
import type { FormEvent, ReactNode, ButtonHTMLAttributes } from 'react'
import { ArrowDownUp, ChevronLeft, ChevronRight, CircleAlert, Inbox, X } from 'lucide-react'
import { errorMessage, statuses } from '../data/model'
import type { Status } from '../data/model'

export function Button({ children, variant = 'primary', className = '', ...props }: ButtonHTMLAttributes<HTMLButtonElement> & { variant?: 'primary' | 'secondary' | 'ghost' | 'danger' | 'light' }) {
  return <button type="button" className={'button button--' + variant + ' ' + className} {...props}>{children}</button>
}

export function Badge({ status }: { status: Status }) {
  return <span className={'badge badge--' + status}><i />{statuses[status]}</span>
}

export function Avatar({ name }: { name: string }) {
  const initials = name.trim().split(/\s+/).slice(0, 2).map(part => part[0]).join('')
  const shade = name.length % 4
  return <span aria-hidden="true" className={'avatar avatar--' + shade}>{initials}</span>
}

export function Empty({ title = 'Записей нет', body = 'Измените фильтры или выберите другую дату.' }: { title?: string; body?: string }) {
  return <div className="empty"><span className="empty-icon"><Inbox size={24} /></span><strong>{title}</strong><p>{body}</p></div>
}

export function Alert({ message }: { message: string }) {
  return <div className="alert" role="alert"><CircleAlert size={18} /><span>{message}</span></div>
}

export function Field({ label, children }: { label: string; children: ReactNode }) {
  const controlId = useId()
  return <div className="field"><label htmlFor={controlId}>{label}</label>{labelControl(children, controlId)}</div>
}

function labelControl(children: ReactNode, id: string): ReactNode {
  return Children.map(children, child => {
    if (!isValidElement<{ id?: string; children?: ReactNode }>(child)) return child
    if (child.type === 'input' || child.type === 'select' || child.type === 'textarea') {
      return cloneElement(child, { id })
    }
    if (child.type !== 'div') return child
    return cloneElement(child, {}, labelControl(child.props.children, id))
  })
}

export function Heading({ title, description, action }: { title: string; description: string; action?: ReactNode }) {
  return <div className="page-heading"><div><h1>{title}</h1><p>{description}</p></div>{action}</div>
}

export function Dialog({ title, description, children, onClose, wide = false }: { title: string; description?: string; children: ReactNode; onClose: () => void; wide?: boolean }) {
  const dialogRef = useRef<HTMLDialogElement>(null)
  useEffect(() => {
    const dialog = dialogRef.current
    dialog?.showModal()
    return () => { dialog?.close() }
  }, [])
  return <dialog ref={dialogRef} className={wide ? 'dialog dialog--wide' : 'dialog'} aria-label={title} onCancel={event => {
    event.preventDefault()
    onClose()
  }}>
    <div className="dialog-heading">
      <div><h2>{title}</h2>{description && <p>{description}</p>}</div>
      <Button variant="ghost" className="icon-btn" aria-label="Закрыть окно" onClick={onClose}><X size={20} /></Button>
    </div>
    {children}
  </dialog>
}

export function ActionForm({ children, onSubmit, onCancel, action, danger = false }: {
  children: ReactNode; onSubmit: (form: FormData) => Promise<void>; onCancel: () => void; action: string; danger?: boolean
}) {
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (busy) return
    setBusy(true)
    setError('')
    try {
      await onSubmit(new FormData(event.currentTarget))
    } catch (reason) {
      setError(errorMessage(reason))
    } finally {
      setBusy(false)
    }
  }
  return <form className="action-form" onSubmit={submit}>
    <fieldset className="form-body" disabled={busy}>{children}</fieldset>
    {error && <div className="form-error"><Alert message={error} /></div>}
    <div className="dialog-actions">
      <Button variant="secondary" onClick={onCancel} disabled={busy}>Назад</Button>
      <Button variant={danger ? 'danger' : 'primary'} type="submit" disabled={busy}>{busy ? 'Сохранение…' : action}</Button>
    </div>
  </form>
}

export function DataTable({ columns, rows, pageSize = 8, emptyTitle, emptyBody }: {
  columns: { label: string; align?: 'right'; sort?: () => void; direction?: 'ascending' | 'descending' }[]
  rows: { key: string | number; cells: ReactNode[] }[]
  pageSize?: number
  emptyTitle?: string
  emptyBody?: string
}) {
  const [requestedPage, setPage] = useState(0)
  const totalPages = Math.max(1, Math.ceil(rows.length / pageSize))
  const page = Math.min(requestedPage, totalPages - 1)
  if (!rows.length) return <Empty title={emptyTitle} body={emptyBody} />
  const first = page * pageSize
  return <>
    <div className="table-scroll" tabIndex={0} role="region" aria-label="Таблица данных">
      <table role="table">
        <thead role="rowgroup"><tr role="row">{columns.map(column => <th key={column.label} role="columnheader" scope="col" className={column.align} aria-sort={column.direction}>
          {column.sort ? <button className="sort-button" onClick={() => { column.sort?.(); setPage(0) }}>{column.label}<ArrowDownUp size={13} /></button> : column.label}
        </th>)}</tr></thead>
        <tbody role="rowgroup">{rows.slice(first, first + pageSize).map(row => <tr key={row.key} role="row">
          {row.cells.map((cell, index) => <td key={index} role="cell" className={columns[index]?.align}>{cell}</td>)}
        </tr>)}</tbody>
      </table>
    </div>
    {totalPages > 1 && <div className="pagination">
      <span>{first + 1}–{Math.min(first + pageSize, rows.length)} из {rows.length}</span>
      <div>
        <Button variant="secondary" className="icon-btn" aria-label="Предыдущая страница" onClick={() => setPage(page - 1)} disabled={page === 0}><ChevronLeft size={17} /></Button>
        <span>{page + 1} / {totalPages}</span>
        <Button variant="secondary" className="icon-btn" aria-label="Следующая страница" onClick={() => setPage(page + 1)} disabled={page + 1 >= totalPages}><ChevronRight size={17} /></Button>
      </div>
    </div>}
  </>
}

export const fieldText = (form: FormData, name: string) => String(form.get(name) ?? '').trim()
export const fieldNumber = (form: FormData, name: string) => Number(form.get(name))
