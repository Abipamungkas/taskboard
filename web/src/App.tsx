import { useCallback, useEffect, useState, type FormEvent } from 'react'
import { api, COLUMNS, neighbour, type Task } from './api'

export default function App() {
  const [tasks, setTasks] = useState<Task[]>([])
  const [error, setError] = useState<string | null>(null)
  const [loading, setLoading] = useState(true)

  const guard = useCallback(async (action: () => Promise<void>) => {
    try {
      setError(null)
      await action()
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Something went wrong')
    }
  }, [])

  useEffect(() => {
    void guard(async () => setTasks(await api.list())).finally(() => setLoading(false))
  }, [guard])

  function onAdd(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const form = e.currentTarget
    const title = String(new FormData(form).get('title')).trim()
    if (!title) return
    void guard(async () => {
      const t = await api.create(title)
      setTasks((prev) => [...prev, t])
      form.reset()
    })
  }

  const move = (t: Task, dir: -1 | 1) => {
    const next = neighbour(t.status, dir)
    if (!next) return
    void guard(async () => {
      const updated = await api.setStatus(t.id, next)
      setTasks((prev) => prev.map((x) => (x.id === t.id ? updated : x)))
    })
  }

  const remove = (t: Task) =>
    void guard(async () => {
      await api.remove(t.id)
      setTasks((prev) => prev.filter((x) => x.id !== t.id))
    })

  return (
    <main>
      <h1>Taskboard</h1>
      <p className="muted">React + TypeScript frontend talking to a Go REST API.</p>

      <form onSubmit={onAdd} className="row">
        <input name="title" placeholder="New task…" maxLength={200} aria-label="New task" />
        <button type="submit">Add</button>
      </form>

      {error && <p role="alert" className="error">{error}</p>}
      {loading && <p className="muted">Loading…</p>}

      <div className="board">
        {COLUMNS.map((col) => {
          const items = tasks.filter((t) => t.status === col.status)
          return (
            <section key={col.status} className="col" aria-label={col.label}>
              <h2>{col.label} <span className="muted">{items.length}</span></h2>
              {items.map((t) => (
                <article key={t.id} className="task">
                  <span>{t.title}</span>
                  <div className="actions">
                    <button className="ghost" onClick={() => move(t, -1)} disabled={!neighbour(t.status, -1)} aria-label={`Move ${t.title} left`}>←</button>
                    <button className="ghost" onClick={() => move(t, 1)} disabled={!neighbour(t.status, 1)} aria-label={`Move ${t.title} right`}>→</button>
                    <button className="ghost" onClick={() => remove(t)} aria-label={`Delete ${t.title}`}>✕</button>
                  </div>
                </article>
              ))}
              {!items.length && <p className="muted">Empty</p>}
            </section>
          )
        })}
      </div>
    </main>
  )
}
