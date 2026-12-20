import { appDatabase } from "@workbench/utils/indexed-db";
import { network } from "@workbench/services/network/runtime";
import localforage from "localforage";
import { fetchChannelModels } from "@infinite-canvas/model-runtime/channels";
import { detectChannelModel } from "@workbench/lib/model-utils";
import { groupConnection, siteChannelId, siteGroupsPath } from './site';
import { creativeGroups } from "../../../../../../shared/creativeModels";

import type { ChannelAdapter } from "./runtime";
import type { ChannelModel, ModelChannel } from "@infinite-canvas/shared/channels";

function restoreSiteModel(detected: ChannelModel, previous?: ChannelModel): ChannelModel {
    if (detected.scriptId !== 'seedance-video' && detected.scriptId !== 'minimax-h3-video') return previous ?? detected;
    if (!previous) return { ...detected, siteVideoProtocolVersion: 1 };
    if (previous.siteVideoProtocolVersion === 1) return previous;
    const legacyVideo = previous.capability === 'video' && previous.scriptId === 'openai-video';
    const legacyText = previous.capability === 'text' && ['openai-text', 'openai-chat-text'].includes(previous.scriptId ?? '');
    if ((detected.scriptId === 'seedance-video' && legacyVideo) ||
        (detected.scriptId === 'minimax-h3-video' && (legacyVideo || legacyText))) {
        return { ...previous, capability: 'video', scriptId: detected.scriptId, siteVideoProtocolVersion: 1 };
    }
    return { ...previous, siteVideoProtocolVersion: 1 };
}

export function createBrowserChannels(): ChannelAdapter {
    const store = localforage.createInstance({ name: appDatabase, storeName: "channels", driver: localforage.INDEXEDDB });
    return {
        async load() {
            if (!/^aivoza-canvas-[1-9]\d*$/.test(window.name)) return store.getItem<ModelChannel[]>("channels");
            const response = await fetch('/api/v1/infinite-canvas/bootstrap', { cache: 'no-store', signal: AbortSignal.timeout(15000) });
            if (!response.ok) throw new Error('无法连接本站接口');
            const { data } = await response.json();
            if (`aivoza-canvas-${data.user_id}` !== window.name) throw new Error('登录用户已改变');
            const saved = await store.getItem<ModelChannel[]>("channels") || [];
            const site: ModelChannel = { id: siteChannelId, name: '本站渠道', baseUrl: `${location.origin}${siteGroupsPath}`, groups: [] };
            type SiteGroup = { id: number; name: string; platform: string; rate_multiplier?: number };
            const groups = new Map<number, SiteGroup>();
            for (const group of data.groups as SiteGroup[]) {
                if (Number.isSafeInteger(group.id) && group.id > 0 && !groups.has(group.id)) groups.set(group.id, group);
            }
            const loaded = await Promise.all(Array.from(groups.values(), async group => {
                const id = `aivoza-${group.id}`;
                const { baseUrl } = groupConnection(site, { id });
                // Model discovery must not prevent opening and editing local canvases.
                // Generation still goes through the gateway's billing and access checks.
                const modelsResponse = await fetch(`${baseUrl}/v1/models`, { cache: 'no-store', signal: AbortSignal.timeout(10000) }).catch(() => null);
                const payload = modelsResponse?.ok ? await modelsResponse.json().catch(() => null) : null;
                const available = Array.isArray(payload?.data) ? payload.data : [];
                const names: string[] = available.filter((item: { id?: unknown }) => typeof item?.id === 'string').map((item: { id: string }) => item.id);
                const metadata: Record<string, { output_modalities?: string[]; max_input_tokens?: number }> = {};
                // Descriptive metadata is optional: catalog outages never block the canvas.
                for (let offset = 0; offset < names.length; offset += 40) {
                    const query = new URLSearchParams();
                    names.slice(offset, offset + 40).forEach(name => query.append('model', name));
                    try {
                        const result = await fetch(`/api/v1/infinite-canvas/metadata?${query}`, { signal: AbortSignal.timeout(3000) });
                        if (result.ok) Object.assign(metadata, (await result.json()).data);
                    } catch { /* Keep model-name defaults when metadata is unavailable. */ }
                }
                const models = available.filter((item: unknown): item is { id: string } =>
                    typeof item === 'object' && item !== null && 'id' in item && typeof item.id === 'string'
                ).map((item: { id: string }) => {
                    const model = detectChannelModel(item.id, metadata[item.id]);
                    if (model.capability === 'text') {
                        model.scriptId = group.platform === 'anthropic' ? 'anthropic-text' : group.platform === 'gemini' || group.platform === 'antigravity' ? 'gemini-text' : group.platform === 'openai' ? 'openai-text' : 'openai-chat-text';
                    }
                    return model;
                });
                const previous = saved.find(channel => channel.id === siteChannelId || channel.id === id)?.groups.find(group => group.id === id)?.models || [];
                return { id, name: group.name, apiKey: 'aivoza-session', models: models.map((model: ChannelModel) => restoreSiteModel(model, previous.find(item => item.name === model.name))) };
            }));
            site.groups = creativeGroups<ChannelModel, typeof loaded[number]>(
                loaded, group => groups.get(Number(group.id.slice('aivoza-'.length)))?.rate_multiplier ?? 1,
                model => model.name, model => model.capability,
            );
            return [site];
        },
        async save(channels) {
            await store.setItem("channels", channels);
            return channels;
        },
        async listModels(channel, group, format, signal) {
            if (channel.id === siteChannelId) {
                const response = await fetch(`${groupConnection(channel, group).baseUrl}/v1/models`, { cache: 'no-store', signal });
                if (!response.ok) throw new Error('无法加载本站模型');
                const result = await response.json();
                return result.data.map((item: { id: string }) => item.id);
            }
            return fetchChannelModels(channel.baseUrl, group.apiKey, format, network.url, signal);
        },
    };
}
