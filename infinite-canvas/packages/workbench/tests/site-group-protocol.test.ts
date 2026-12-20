import assert from 'node:assert/strict';
import { test } from 'node:test';
import localforage from 'localforage';
import { modelConnectionFingerprint } from '@infinite-canvas/shared/channels';
import { createBrowserChannels } from '../src/services/channels/browser';
import { initializeChannels } from '../src/services/channels/runtime';
import { initializeStorage } from '../src/services/storage/runtime';
import { createMemoryCollection, createMemoryStorage } from './helpers/storage';

test('site calls, model lists and pending videos retain their authorized group', async t => {
    const memory = new Map<string, string>();
    Object.assign(globalThis, { localStorage: { getItem: (key: string) => memory.get(key) ?? null, setItem: (key: string, value: string) => memory.set(key, value), removeItem: (key: string) => memory.delete(key) } });
    t.after(() => Reflect.deleteProperty(globalThis, 'localStorage'));
    initializeStorage(createMemoryStorage());
    const { defaultConfig, resolveModelRequestConfig, loadChannelConfig, useConfigStore } = await import('../src/stores/use-config-store');
    const { videoChannelFingerprint } = await import('../src/services/api/video');
    const origin = 'https://canvas.test';
    Object.assign(globalThis, { window: { name: 'aivoza-canvas-42', localStorage }, location: new URL(origin) });
    t.after(() => { Reflect.deleteProperty(globalThis, 'window'); Reflect.deleteProperty(globalThis, 'location'); });
    const baseUrl = `${origin}/api/v1/infinite-canvas/groups`;
    const store = createMemoryCollection();
    t.mock.method(localforage, 'createInstance', () => store);
    const adapter = createBrowserChannels();
    const legacy = { id: 'aivoza-7', name: 'A', baseUrl: `${baseUrl}/7`, groups: [{ id: 'aivoza-7', name: 'A', apiKey: 'aivoza-session', models: [{ name: 'shared', capability: 'text' as const, scriptId: 'openai-chat-text' }] }] };
    const legacyModels = [
        ...legacy.groups[0].models,
        { name: 'Seedance', capability: 'video', scriptId: 'openai-video' },
        { name: 'MiniMax-H3', capability: 'text', scriptId: 'openai-chat-text' },
        { name: 'seedance-fast', capability: 'video', scriptId: 'my-script' },
    ];
    await store.setItem('channels', [{ ...legacy, groups: [{ ...legacy.groups[0], models: legacyModels }] }]);
    let ids = [7, 8, 7];
    let requested = '';
    let listedModels = legacyModels.map(({ name }) => ({ id: name }));
    t.mock.method(globalThis, 'fetch', async (path: string, init?: RequestInit) => {
        requested = path;
        if (!path.includes('/metadata?')) assert.equal(init?.cache, 'no-store');
        if (path.endsWith('/bootstrap')) return Response.json({ data: { user_id: 42, groups: ids.map(id => ({ id, name: `G${id}`, platform: 'openai', rate_multiplier: id === 7 ? 12 : id })) } });
        if (path.includes('/metadata?')) return Response.json({ data: {} });
        assert.ok(ids.some(id => path === `${baseUrl}/${id}/v1/models`));
        return Response.json({ data: listedModels });
    });
    const channels = (await adapter.load())!;
    useConfigStore.setState({ channelLoadStatus: 'ready' });
    assert.equal(channels.length, 1);
    const [site] = channels;
    assert.deepEqual(site.groups[0].models.map(model => model.scriptId), ['openai-chat-text', 'seedance-video', 'minimax-h3-video', 'my-script']);
    assert.deepEqual(site.groups.map(group => group.id), ['aivoza-7', 'aivoza-8']);
    const config = { ...defaultConfig, channels };
    for (const [index, id] of [7, 8].entries()) {
        const call = resolveModelRequestConfig(config, `aivoza-${id}::shared`);
        assert.equal(call.baseUrl, `${baseUrl}/${id}`);
        assert.equal(call.scriptId, id === 7 ? 'openai-chat-text' : 'openai-text');
        await adapter.listModels(site, site.groups[index], 'openai');
        assert.equal(requested, `${baseUrl}/${id}/v1/models`);
    }
    assert.throws(() => resolveModelRequestConfig(config, 'shared'));
    assert.equal(await videoChannelFingerprint(config, 'aivoza-7::shared', 'task'), await modelConnectionFingerprint('task', legacy, legacy.groups[0]));
    await adapter.save(channels);
    const seedance = site.groups[0].models.find(m => m.name === 'Seedance')!;
    seedance.scriptId = 'openai-video';
    await adapter.save(channels);
    assert.equal((await adapter.load())![0].groups[0].models.find(m => m.name === 'Seedance')?.scriptId, 'openai-video');
    ids = [8];
    const afterRemoval = { ...config, channels: (await adapter.load())! };
    assert.throws(() => resolveModelRequestConfig(afterRemoval, 'aivoza-7::shared'), /分组已不存在/);
    initializeChannels(adapter);
    const originalLoad = adapter.load;
    let release!: () => void;
    adapter.load = async () => { await new Promise<void>(resolve => { release = resolve; }); return channels; };
    const pending = loadChannelConfig();
    assert.equal(useConfigStore.getState().channelLoadStatus, 'loading');
    const { createBrowserModels } = await import('../src/services/api/models/browser');
    const modelAdapter = createBrowserModels();
    await assert.rejects(modelAdapter.generateImages({ call: { model: 'shared', baseUrl, apiKey: 'aivoza-session' }, images: [], prompt: '', options: {} } as never), /模型列表尚未就绪/);
    release();
    await pending;
    assert.equal(useConfigStore.getState().channelLoadStatus, 'ready');
    adapter.load = async () => { throw new Error('offline'); };
    await assert.rejects(loadChannelConfig(), /offline/);
    assert.equal(useConfigStore.getState().channelLoadStatus, 'error');
    await assert.rejects(modelAdapter.generateImages({ call: { model: 'shared', baseUrl, apiKey: 'aivoza-session' }, images: [], prompt: '', options: {} } as never), /模型列表尚未就绪/);
    adapter.load = originalLoad;
    useConfigStore.setState({ config: { ...config, textModel: 'aivoza-7::shared' } });
    listedModels = [{ id: 'replacement' }];
    await loadChannelConfig();
    assert.equal(useConfigStore.getState().config.textModel, 'aivoza-8::replacement');
    assert.deepEqual(useConfigStore.getState().config.models, ['aivoza-8::replacement']);
    ids = [];
    assert.deepEqual((await adapter.load())![0].groups, []);
    await loadChannelConfig();
    assert.equal(useConfigStore.getState().config.textModel, '');
    ids = [8, 9, 7, 10];
    listedModels = [{ id: 'gpt-image-2.9' }, { id: 'gpt-image-2.10' }, { id: 'gpt-6.1' }];
    await loadChannelConfig();
    const ranked = useConfigStore.getState().config;
    assert.deepEqual(ranked.channels[0].groups.map(group => group.id), ['aivoza-7', 'aivoza-10', 'aivoza-9']);
    assert.equal(ranked.imageModel, 'aivoza-7::gpt-image-2.10');
    assert.equal(ranked.textModel, 'aivoza-7::gpt-6.1');
});
