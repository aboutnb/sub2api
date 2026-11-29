import { appDatabase } from "@workbench/utils/indexed-db";
import { network } from "@workbench/services/network/runtime";
import localforage from "localforage";
import { fetchChannelModels } from "@infinite-canvas/model-runtime/channels";
import { detectChannelModel } from "@workbench/lib/model-utils";

import type { ChannelAdapter } from "./runtime";
import type { ModelChannel } from "@infinite-canvas/shared/channels";

export function createBrowserChannels(): ChannelAdapter {
    const store = localforage.createInstance({ name: appDatabase, storeName: "channels", driver: localforage.INDEXEDDB });
    return {
        async load() {
            if (!/^aivoza-canvas-[1-9]\d*$/.test(window.name)) return store.getItem<ModelChannel[]>("channels");
            const response = await fetch('/api/v1/infinite-canvas/bootstrap');
            if (!response.ok) throw new Error('无法连接本站接口');
            const { data } = await response.json();
            if (`aivoza-canvas-${data.user_id}` !== window.name) throw new Error('登录用户已改变');
            const saved = await store.getItem<ModelChannel[]>("channels") || [];
            return Promise.all(data.groups.map(async (group: { id: number; name: string; platform: string }) => {
                const id = `aivoza-${group.id}`;
                const baseUrl = `${location.origin}/api/v1/infinite-canvas/groups/${group.id}`;
                const modelsResponse = await fetch(`${baseUrl}/v1/models`);
                if (!modelsResponse.ok) throw new Error(`无法加载分组 ${group.name} 的模型，请刷新重试`);
                const models = (await modelsResponse.json()).data.map((item: { id: string }) => {
                    const model = detectChannelModel(item.id);
                    if (model.capability === 'text') {
                        model.scriptId = group.platform === 'anthropic' ? 'anthropic-text' : group.platform === 'gemini' || group.platform === 'antigravity' ? 'gemini-text' : group.platform === 'openai' ? 'openai-text' : 'openai-chat-text';
                    }
                    return model;
                });
                const previous = saved.find(channel => channel.id === id)?.groups[0]?.models || [];
                return { id, name: group.name, baseUrl, groups: [{ id, name: group.name, apiKey: 'aivoza-session', models: models.map((model: { name: string }) => previous.find(item => item.name === model.name) || model) }] };
            }));
        },
        async save(channels) {
            await store.setItem("channels", channels);
            return channels;
        },
        async listModels(channel, group, format, signal) {
            if (channel.id.startsWith('aivoza-')) {
                const response = await fetch(`${channel.baseUrl}/v1/models`, { signal });
                if (!response.ok) throw new Error('无法加载本站模型');
                const result = await response.json();
                return result.data.map((item: { id: string }) => item.id);
            }
            return fetchChannelModels(channel.baseUrl, group.apiKey, format, network.url, signal);
        },
    };
}
