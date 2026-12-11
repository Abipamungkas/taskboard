export type Status = 'todo' | 'doing' | 'done'

export interface Task {
  id: number
  title: string
  status: Status
  createdAt: string
}

export class ApiError extends Error {
  readonly status: number
  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, {
    ...init,
    headers: { 'Content-Type': 'application/json', ...init?.headers },
  })
  if (res.status === 204) return undefined as T
  const body = (await res.json().catch(() => ({}))) as { error?: string }
  if (!res.ok) throw new ApiError(res.status, body.error ?? `Request failed (${res.status})`)
  return body as T
}

export const api = {
  list: () => request<Task[]>('/api/tasks'),
  create: (title: string) => request<Task>('/api/tasks', { method: 'POST', body: JSON.stringify({ title }) }),
  setStatus: (id: number, status: Status) =>
    request<Task>(`/api/tasks/${id}`, { method: 'PATCH', body: JSON.stringify({ status }) }),
  remove: (id: number) => request<void>(`/api/tasks/${id}`, { method: 'DELETE' }),
}

export const COLUMNS: { status: Status; label: string }[] = [
  { status: 'todo', label: 'To do' },
  { status: 'doing', label: 'In progress' },
  { status: 'done', label: 'Done' },
]

/** The neighbouring column in a direction, or null at the edge. */
export function neighbour(status: Status, dir: -1 | 1): Status | null {
  const i = COLUMNS.findIndex((c) => c.status === status) + dir
  return COLUMNS[i]?.status ?? null
}
