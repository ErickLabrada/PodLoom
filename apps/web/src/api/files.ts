import { createRequester, type ApiClient } from './request'

// Files are private: they are fetched with the access token instead of being
// linked to. Paths are relative to the API, such as /users/<id>/avatar.
export function createFilesApi(client: ApiClient) {
  const { send } = createRequester(client)
  const images = new Map<string, Promise<string>>()

  const blobUrl = async (path: string) => URL.createObjectURL(await (await send(path)).blob())

  return {
    // A picture's path changes with the picture, so each is loaded once.
    imageUrl(path: string): Promise<string> {
      let url = images.get(path)
      if (!url) {
        url = blobUrl(path)
        images.set(path, url)
        url.catch(() => images.get(path) === url && images.delete(path))
      }
      return url
    },

    async download(path: string, name: string): Promise<void> {
      const url = await blobUrl(path)
      const link = document.createElement('a')
      link.href = url
      link.download = name
      link.click()
      setTimeout(() => URL.revokeObjectURL(url), 10_000)
    },

    clear() {
      for (const url of images.values()) url.then((u) => URL.revokeObjectURL(u)).catch(() => {})
      images.clear()
    },
  }
}

export type FilesApi = ReturnType<typeof createFilesApi>
