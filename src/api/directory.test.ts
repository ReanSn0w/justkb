import { afterEach, expect, it, vi } from 'vitest'
import { directoryApi } from './index'
afterEach(() => vi.unstubAllGlobals())
it('reorders columns through POST and accepts an empty 204 response', async () => {
  const fetch = vi.fn().mockResolvedValue(new Response(null, { status: 204 }))
  vi.stubGlobal('fetch', fetch)
  await expect(directoryApi.reorderColumns(['a', 'b'])).resolves.toBeUndefined()
  expect(fetch).toHaveBeenCalledWith(
    '/api/v1/columns/reorder',
    expect.objectContaining({ method: 'POST', body: JSON.stringify({ column_ids: ['a', 'b'] }) }),
  )
})
