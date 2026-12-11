import { afterEach, describe, expect, it, vi } from 'vitest'
import { api, ApiError, neighbour } from './api'

afterEach(() => vi.unstubAllGlobals())

function mockFetch(status: number, body: unknown) {
  const fn = vi.fn().mockResolvedValue(new Response(status === 204 ? null : JSON.stringify(body), { status }))
  vi.stubGlobal('fetch', fn)
  return fn
}

describe('api client', () => {
  it('sends the title as JSON when creating', async () => {
    const fn = mockFetch(201, { id: 1, title: 'a', status: 'todo', createdAt: '' })
    await api.create('a')
    const [url, init] = fn.mock.calls[0]
    expect(url).toBe('/api/tasks')
    expect(init.method).toBe('POST')
    expect(init.body).toBe('{"title":"a"}')
  })

  it('throws ApiError with the server message', async () => {
    mockFetch(400, { error: 'title is required' })
    await expect(api.create('')).rejects.toMatchObject({ status: 400, message: 'title is required' })
    await expect(api.create('')).rejects.toBeInstanceOf(ApiError)
  })

  it('handles 204 on delete', async () => {
    mockFetch(204, null)
    await expect(api.remove(1)).resolves.toBeUndefined()
  })
})

describe('neighbour', () => {
  it('moves between columns and stops at the edges', () => {
    expect(neighbour('todo', 1)).toBe('doing')
    expect(neighbour('doing', -1)).toBe('todo')
    expect(neighbour('todo', -1)).toBeNull()
    expect(neighbour('done', 1)).toBeNull()
  })
})
