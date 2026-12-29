// @vitest-environment jsdom
import { beforeEach, afterEach, describe, expect, it, vi } from 'vitest'
import { DEFAULT_PARAMS } from './types'
import { DEFAULT_SETTINGS, normalizeSettings } from './store/settingsSchema'
import { createDefaultOpenAIProfile } from './providers/profileConfig'
import { callImageApi, pollProviderAsyncJob } from './providers/registry'
import { clearTasks, clearImages, clearAgentConversations, putTask as putDbTask } from './lib/db'
import { optimizeStudioPrompt, validateStudioImageInputs } from './lib/studioBridge'
import { initStore, useStore, submitTask, retryTask, stopTask, removeTask, removeMultipleTasks, taskMatchesSearchQuery } from './store'
import { deferred, task } from './test/storeTestHarness'
import { getPersistableTask } from './store/persistence'

vi.mock('./lib/db', async () => {
  const { dbMock } = await import('./test/storeTestHarness')
  return { ...dbMock, putTask: vi.fn(dbMock.putTask) }
})
vi.mock('./providers/registry', async (importOriginal) => ({
  ...await importOriginal<typeof import('./providers/registry')>(),
  callImageApi: vi.fn(),
  pollProviderAsyncJob: vi.fn(),
}))
vi.mock('./lib/studioBridge', async (importOriginal) => ({
  ...await importOriginal<typeof import('./lib/studioBridge')>(),
  studioConfig: () => ({
    enabled: true,
    async_enabled: true,
    storage_namespace: 'image-studio-user-3',
    groups: [{ id: 3, models: [{ id: 'drawing' }] }],
  }),
  studioStorageNamespace: () => 'image-studio-user-3',
  optimizeStudioPrompt: vi.fn(),
  validateStudioImageInputs: vi.fn(),
}))

describe('studio task lifecycle', () => {
  const studioProfile = {
    ...createDefaultOpenAIProfile(),
    id: 'studio:3:drawing:async',
    name: 'Image channel / drawing',
    provider: 'sb2api-async',
    model: 'drawing',
    baseUrl: 'https://site.test/image-studio/groups/3/',
  }

  beforeEach(async () => {
    await clearTasks()
    await clearImages()
    await clearAgentConversations()
    vi.mocked(callImageApi).mockReset().mockResolvedValue({ images: [] })
    vi.mocked(optimizeStudioPrompt).mockReset().mockImplementation(async (_profile, prompt) => ({ prompt, optimized: false }))
    vi.mocked(validateStudioImageInputs).mockReset().mockResolvedValue()
    vi.mocked(pollProviderAsyncJob).mockReset().mockResolvedValue({ images: [] })
    useStore.setState({
      settings: normalizeSettings({ ...DEFAULT_SETTINGS, profiles: [studioProfile], activeProfileId: studioProfile.id }),
      tasks: [], prompt: '一只猫', params: { ...DEFAULT_PARAMS }, inputImages: [], maskDraft: null,
      reusedTaskApiProfileId: null, reusedTaskApiProfileMissing: false, galleryInputDraft: null,
      agentConversations: [], agentInputDrafts: {}, appMode: 'gallery', showToast: vi.fn(), detailTaskId: null,
    })
  })

  afterEach(async () => {
    await removeMultipleTasks(useStore.getState().tasks.map((item) => item.id))
    vi.useRealTimers()
  })

  it('isolates persisted settings, ignores stale profiles and keeps cloud sync disabled', () => {
    const key = 'image-studio-user-3'
    const saved = JSON.parse(localStorage.getItem(key)!)
    expect(saved.state.settings.activeProfileId).toBe(studioProfile.id)
    expect(localStorage.getItem('gpt-image-playground')).toBeNull()
    saved.state.settings.profiles = []
    saved.state.syncConfig = { enabled: true }
    saved.state.imageSourceUrls = { sample: 'https://site.test/one.png' }
    const newValue = JSON.stringify(saved)
    window.dispatchEvent(new StorageEvent('storage', { key: 'image-studio-user-8', newValue }))
    expect(useStore.getState().imageSourceUrls.sample).toBeUndefined()
    window.dispatchEvent(new StorageEvent('storage', { key, newValue }))
    expect(useStore.getState().imageSourceUrls.sample).toBe(saved.state.imageSourceUrls.sample)
    expect(useStore.getState().settings.activeProfileId).toBe(studioProfile.id)
    expect(useStore.getState().syncConfig.enabled).toBe(false)
    useStore.getState().setSyncConfig({ enabled: true })
    expect(useStore.getState().syncConfig.enabled).toBe(false)
  })

  it('does not re-submit to an unavailable historical profile', async () => {
    const removed = { ...studioProfile, id: 'studio:8:removed:async', model: 'removed' }
    useStore.getState().setSettings({ profiles: [studioProfile, removed] })
    const original = task({ apiProfileId: removed.id, apiProvider: removed.provider, apiModel: removed.model, status: 'error' })
    useStore.setState({ tasks: [original] })
    await retryTask(original)
    expect(useStore.getState().tasks[0].error).toContain('已不可用')
    expect(callImageApi).not.toHaveBeenCalled()
    expect(optimizeStudioPrompt).not.toHaveBeenCalled()
  })

  it.each(['stop', 'delete'])('does not generate after %s during prompt optimization even if the optimizer completes late', async (action) => {
    const optimization = deferred<{ prompt: string; optimized: boolean }>()
    vi.mocked(optimizeStudioPrompt).mockReturnValueOnce(optimization.promise)
    await submitTask()
    await vi.waitFor(() => expect(optimizeStudioPrompt).toHaveBeenCalledTimes(1))
    const current = useStore.getState().tasks[0]
    const signal = vi.mocked(optimizeStudioPrompt).mock.calls[0][2]
    expect(current.promptOptimizing).toBe(true)
    expect(getPersistableTask(current)).not.toHaveProperty('promptOptimizing')
    if (action === 'stop') stopTask(current.id)
    else await removeTask(current)
    expect(signal?.aborted).toBe(true)
    optimization.resolve({ prompt: 'rewritten cat', optimized: true })
    await optimization.promise
    await Promise.resolve()
    expect(callImageApi).not.toHaveBeenCalled()
    if (action === 'stop') expect(useStore.getState().tasks[0]).toMatchObject({ status: 'error', promptOptimizing: false, prompt: '一只猫' })
    else expect(useStore.getState().tasks).toEqual([])
  })

  it('preserves optimizer errors without submitting a generation request', async () => {
    vi.mocked(optimizeStudioPrompt).mockRejectedValueOnce(new Error('余额不足'))
    await submitTask()
    await vi.waitFor(() => expect(useStore.getState().tasks[0]?.status).toBe('error'))
    expect(useStore.getState().tasks[0]?.error).toContain('余额不足')
    expect(useStore.getState().tasks[0]?.promptOptimizing).toBe(false)
    expect(callImageApi).not.toHaveBeenCalled()
  })

  it('rejects invalid reference images before charging for prompt optimization', async () => {
    vi.mocked(validateStudioImageInputs).mockRejectedValueOnce(new Error('单张图片超过本站上传限制'))
    await submitTask()
    await vi.waitFor(() => expect(useStore.getState().tasks[0]?.status).toBe('error'))
    expect(useStore.getState().tasks[0]?.error).toContain('上传限制')
    expect(optimizeStudioPrompt).not.toHaveBeenCalled()
    expect(callImageApi).not.toHaveBeenCalled()
  })

  it('ignores duplicate generate clicks while the first task is being saved', async () => {
    const first = submitTask()
    const second = submitTask()
    await Promise.all([first, second])
    await vi.waitFor(() => expect(callImageApi).toHaveBeenCalledTimes(1))
    expect(useStore.getState().tasks).toHaveLength(1)
  })

  it('does not leave a visible running task when IndexedDB cannot save it', async () => {
    vi.mocked(putDbTask).mockRejectedValueOnce(new Error('quota exceeded'))
    await submitTask()
    expect(useStore.getState().tasks).toEqual([])
    expect(callImageApi).not.toHaveBeenCalled()
    expect(useStore.getState().showToast).toHaveBeenCalledWith(expect.stringContaining('无法保存'), 'error')
  })

  it('retries using the original channel and model after the current selection changes', async () => {
    const otherProfile = { ...studioProfile, id: 'studio:8:other:async', model: 'other', name: 'Other channel' }
    useStore.getState().setSettings({ profiles: [studioProfile, otherProfile], activeProfileId: otherProfile.id })
    const original = task({ apiProfileId: studioProfile.id, apiProvider: studioProfile.provider, apiModel: studioProfile.model, status: 'error' })
    useStore.setState({ tasks: [original] })
    await retryTask(original)
    await vi.waitFor(() => expect(callImageApi).toHaveBeenCalledTimes(1))
    expect(vi.mocked(callImageApi).mock.calls[0][0].settings.activeProfileId).toBe(studioProfile.id)
    expect(useStore.getState().tasks[0]?.apiModel).toBe('drawing')
  })

  it('resumes the original asynchronous task after stopping without submitting again', async () => {
    const original = task({
      id: 'stopped-async', apiProfileId: studioProfile.id, apiProvider: studioProfile.provider,
      customTaskId: 'imgtask_existing', status: 'error', error: '已停止等待。已提交的任务可能仍在生成并计费。',
    })
    useStore.setState({ tasks: [original] })
    await retryTask(original)
    await vi.waitFor(() => expect(useStore.getState().tasks[0]?.status).toBe('done'))
    expect(pollProviderAsyncJob).toHaveBeenCalledTimes(1)
    expect(vi.mocked(pollProviderAsyncJob).mock.calls[0][2].jobId).toBe('imgtask_existing')
    expect(callImageApi).not.toHaveBeenCalled()
    expect(optimizeStudioPrompt).not.toHaveBeenCalled()
    expect(useStore.getState().tasks).toHaveLength(1)
  })

  it('keeps the original prompt searchable and does not bill for optimization on retry', async () => {
    vi.mocked(optimizeStudioPrompt).mockResolvedValueOnce({ prompt: 'rewritten cat', optimized: true, model: 'optimized-model', group: 'group-1' })
    await submitTask()
    await vi.waitFor(() => expect(useStore.getState().tasks[0]?.status).toBe('done'))
    const current = useStore.getState().tasks[0]
    expect(taskMatchesSearchQuery(current, '一只猫')).toBe(true)
    expect(taskMatchesSearchQuery(current, 'optimized-model')).toBe(true)
    await retryTask(current)
    await vi.waitFor(() => expect(callImageApi).toHaveBeenCalledTimes(2))
    expect(vi.mocked(callImageApi).mock.calls[1][0].prompt).toBe('rewritten cat')
    expect(optimizeStudioPrompt).toHaveBeenCalledTimes(1)
  })

  it('resumes a newly queued job by ID without submitting twice after stopping', async () => {
    vi.mocked(callImageApi).mockImplementationOnce(({ onCustomTaskEnqueued, signal }) => {
      onCustomTaskEnqueued?.({ taskId: 'imgtask_new' })
      return new Promise((_resolve, reject) => {
        signal?.addEventListener('abort', () => reject(new DOMException('Aborted', 'AbortError')), { once: true })
      })
    })
    await submitTask()
    await vi.waitFor(() => expect(useStore.getState().tasks[0]?.asyncJob?.jobId).toBe('imgtask_new'))
    const original = useStore.getState().tasks[0]
    stopTask(original.id)
    expect(useStore.getState().tasks[0].asyncJob?.recoverable).toBe(false)
    await Promise.all([retryTask(original), retryTask(original)])
    await vi.waitFor(() => expect(useStore.getState().tasks[0]?.status).toBe('done'))
    expect(callImageApi).toHaveBeenCalledTimes(1)
    expect(pollProviderAsyncJob).toHaveBeenCalledTimes(1)
    expect(vi.mocked(pollProviderAsyncJob).mock.calls[0][2].jobId).toBe('imgtask_new')
  })

  it('aborts restored polling when its task is deleted', async () => {
    vi.mocked(pollProviderAsyncJob).mockImplementationOnce(async (_settings, _profile, _job, _params, signal) => new Promise((_resolve, reject) => {
      signal?.addEventListener('abort', () => reject(new DOMException('Aborted', 'AbortError')), { once: true })
    }))
    await putDbTask(task({ id: 'restored-async', apiProfileId: studioProfile.id, apiProvider: studioProfile.provider, customTaskId: 'imgtask_restored', status: 'running' }))
    await initStore()
    await vi.waitFor(() => expect(pollProviderAsyncJob).toHaveBeenCalledTimes(1))
    const signal = vi.mocked(pollProviderAsyncJob).mock.calls[0][4]
    await removeTask(useStore.getState().tasks[0])
    expect(signal?.aborted).toBe(true)
    expect(callImageApi).not.toHaveBeenCalled()
  })
})
