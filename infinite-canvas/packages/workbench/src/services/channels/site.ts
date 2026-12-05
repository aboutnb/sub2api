import type { ModelChannel, ModelGroup } from '@infinite-canvas/shared/channels';

export const siteChannelId = 'aivoza-site';
export const siteGroupsPath = '/api/v1/infinite-canvas/groups';

export function groupConnection(channel: ModelChannel, group: Pick<ModelGroup, 'id'>): ModelChannel {
    if (channel.id !== siteChannelId) return channel;
    const match = /^aivoza-([1-9]\d*)$/.exec(group.id);
    if (!match) throw new Error('本站分组无效，请重新选择分组');
    // Keep the connection identity used by pending videos from before groups shared one channel.
    return { ...channel, id: group.id, baseUrl: `${location.origin}${siteGroupsPath}/${match[1]}` };
}
