import { createVideoProtocolScript } from './video-template.js';

export const miniMaxH3Video = createVideoProtocolScript(
    'minimax-h3-video', 'MiniMax-H3 视频（本站网关）', '/v1',
    'POST {root}/videos · JSON 视频任务', { logo: '/icons/hailuo.svg' },
    {
        query: String.raw`if (taskId) {
    const state = await utils.request({ method: "get", url: root + "/videos/" + encodeURIComponent(taskId), headers });
    if (["queued", "pending", "processing", "running", "in_progress"].includes(state.status)) return { status: "pending" };
    if (state.status === "completed" && /^https:\/\//i.test(state.metadata?.url || "")) {
        return { status: "completed", result: { url: state.metadata.url } };
    }
    return { status: "failed" };
}`,
        create: String.raw`const seconds = String(options.seconds);
if (!/^(?:[1-9]|1[0-5])$/.test(seconds)) throw new Error("H3 视频时长须为 1 至 15 秒");
const reference = options.mode === "reference" || videos.length > 0 || audios.length > 0;
if (!reference && images.length > 2) throw new Error("SCRIPT_VIDEO_REFERENCES_UNSUPPORTED");
const content = [];
for (const [index, image] of images.entries()) {
    const url = /^https?:/.test(image) ? await utils.toPublicUrl(image) : await utils.toDataUrl(image);
    content.push({ type: "image_url", image_url: { url }, role: reference ? "reference_image" : index ? "last_frame" : "first_frame" });
}
for (const video of videos) content.push({ type: "video_url", video_url: { url: await utils.toPublicUrl(video) }, role: "reference_video" });
for (const audio of audios) content.push({ type: "audio_url", audio_url: { url: await utils.toPublicUrl(audio) }, role: "reference_audio" });
const metadata = { ratio: options.ratio, resolution: options.resolution, generate_audio: options.generateAudio };
if (content.length) metadata.content = content;
const data = { model, prompt, seconds, metadata };
if (options.size) data.size = options.size;
const created = await utils.request({ method: "post", url: root + "/videos", headers, data });
const id = created.id || created.task_id;
if (typeof id !== "string" || !id.trim()) throw new Error("H3 未返回任务 ID");
return { id };`,
    },
);
