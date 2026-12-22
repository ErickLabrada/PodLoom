import { render, screen, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import Avatar from '../components/Avatar'
import { DEFAULT_AVATAR_URL } from '../constants'
import { FilesContext } from '../hooks/useFiles'
import { API_URL } from './auth'
import { createFilesApi } from './files'

let created = 0
beforeEach(() => {
  created = 0
  vi.stubGlobal('URL', Object.assign(URL, { createObjectURL: vi.fn(() => `blob:${++created}`), revokeObjectURL: vi.fn() }))
})

function setup(status = 200) {
  const fetchMock = vi.fn(async (_url: string, _init?: RequestInit) => new Response('bytes', { status }))
  vi.stubGlobal('fetch', fetchMock)
  return { fetchMock, files: createFilesApi({ getToken: () => 'token', renew: async () => null }) }
}

describe('files api', () => {
  it('loads private images with the access token, once each', async () => {
    const { fetchMock, files } = setup()
    const path = '/users/u1/avatar?v=a'

    expect(await Promise.all([files.imageUrl(path), files.imageUrl(path)])).toEqual(['blob:1', 'blob:1'])
    expect(fetchMock).toHaveBeenCalledOnce()
    const [url, init] = fetchMock.mock.calls[0]
    expect(url).toBe(API_URL + path)
    expect(new Headers(init?.headers).get('Authorization')).toBe('Bearer token')
  })

  it('tries again after a failure', async () => {
    const { fetchMock, files } = setup(404)
    await expect(files.imageUrl('/x')).rejects.toThrow()
    await expect(files.imageUrl('/x')).rejects.toThrow()
    expect(fetchMock).toHaveBeenCalledTimes(2)
  })

  it('forgets the images on sign out', async () => {
    const { fetchMock, files } = setup()
    await files.imageUrl('/x')
    files.clear()
    await waitFor(() => expect(URL.revokeObjectURL).toHaveBeenCalledWith('blob:1'))
    await files.imageUrl('/x')
    expect(fetchMock).toHaveBeenCalledTimes(2)
  })

  it('downloads a file under its name', async () => {
    const { files } = setup()
    const click = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function (this: HTMLAnchorElement) {
      expect(this.download).toBe('Plan.pdf')
      expect(this.href).toBe('blob:1')
    })
    await files.download('/projects/p1/documents/d1/file', 'Plan.pdf')
    expect(click).toHaveBeenCalledOnce()
    click.mockRestore()
  })
})

describe('Avatar with a private picture', () => {
  it('shows the initial while loading, then the picture', async () => {
    const { files } = setup()
    render(
      <FilesContext.Provider value={files}>
        <Avatar name="dev" src="/users/u1/avatar?v=a" />
      </FilesContext.Provider>,
    )
    expect(screen.getByText('D')).toBeInTheDocument()
    expect(await screen.findByRole('img', { name: 'dev' })).toHaveAttribute('src', 'blob:1')
  })

  it('falls back to the default picture', async () => {
    const { files } = setup(404)
    render(
      <FilesContext.Provider value={files}>
        <Avatar name="dev" src="/users/u1/avatar?v=a" />
      </FilesContext.Provider>,
    )
    expect(await screen.findByRole('img', { name: 'dev' })).toHaveAttribute('src', DEFAULT_AVATAR_URL)
  })
})
