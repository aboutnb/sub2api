import type { ReadonlyCanvasNode } from "@infinite-canvas/plugin-sdk";
import type { CanvasNodeData } from "@infinite-canvas/shared/canvas/schema/canvas";
import type { ModelCallKind, ModelCallRequest, ModelCallUpstream } from "@infinite-canvas/shared/model-calls";
import { ModelExecutionError, modelErrorMessages } from "@infinite-canvas/shared/model-http";
import { PluginError, pluginErrorMessages } from "@infinite-canvas/shared/plugins";
import { formatErrorDebugReport } from "@workbench/lib/error-debug";

export type ModelCallDebugContext = {
    kind: ModelCallKind;
    model: string;
    scriptId?: string;
    channelId?: string;
    channelName?: string;
    groupId?: string;
    groupName?: string;
    request?: ModelCallRequest;
    upstream?: ModelCallUpstream[];
    durationMs?: number;
};

export type NodeErrorDebugRecord = {
    timestamp: string;
    recordedAt: number;
    projectId?: string;
    nodeId: string;
    slotId?: string;
    pluginId?: string;
    commandId?: string;
    action?: string;
    displayedError?: string;
    error?: unknown;
    model?: Pick<ModelCallDebugContext, "kind" | "durationMs">;
    upstream?: Pick<ModelCallUpstream, "status">[];
};

export type RecordNodeErrorInput = Omit<NodeErrorDebugRecord, "timestamp" | "recordedAt" | "model" | "upstream"> & {
    timestamp?: string;
    input?: unknown;
    model?: ModelCallDebugContext;
    upstream?: ModelCallUpstream[];
    request?: Record<string, unknown>;
};

const MAX_RECORDS = 200;
const MERGE_WINDOW_MS = 10_000;

const attachedModelCalls = new WeakMap<object, ModelCallDebugContext>();
const recordedErrorNodes = new WeakMap<object, string>();
const records = new Map<string, NodeErrorDebugRecord>();

function recordKey(projectId: string | undefined, nodeId: string, slotId?: string) {
    return `${projectId ?? ""}\u0000${nodeId}\u0000${slotId ?? ""}`;
}

export function attachErrorDebugContext(error: unknown, context: ModelCallDebugContext) {
    if (error && typeof error === "object") {
        attachedModelCalls.set(error, context);
    }
}

export function extractErrorDebugContext(error: unknown): ModelCallDebugContext | undefined {
    let current: unknown = error;
    const seen = new Set<unknown>();
    for (let depth = 0; depth < 6 && current && typeof current === "object"; depth += 1) {
        if (seen.has(current)) break;
        seen.add(current);
        const found = attachedModelCalls.get(current);
        if (found) return found;
        current = (current as { cause?: unknown }).cause;
    }
    return undefined;
}

function findRecordedErrorNodeId(error: unknown): string | undefined {
    let current: unknown = error;
    const seen = new Set<unknown>();
    for (let depth = 0; depth < 6 && current && typeof current === "object"; depth += 1) {
        if (seen.has(current)) break;
        seen.add(current);
        const nodeId = recordedErrorNodes.get(current);
        if (nodeId) return nodeId;
        current = (current as { cause?: unknown }).cause;
    }
    return undefined;
}

function hasModelErrorSignal(error: unknown, model?: ModelCallDebugContext, upstream?: ModelCallUpstream[]): boolean {
    if (model || upstream?.length) return true;
    let current: unknown = error;
    const seen = new Set<unknown>();
    for (let depth = 0; depth < 6 && current && typeof current === "object"; depth += 1) {
        if (seen.has(current)) break;
        seen.add(current);
        if (current instanceof ModelExecutionError) return true;
        current = (current as { cause?: unknown }).cause;
    }
    return false;
}

function isGenericPluginWrapper(error: unknown, existingError?: unknown): boolean {
    if (!(error instanceof PluginError) || error.code !== "PLUGIN_OPERATION_FAILED") return false;
    return error.cause === undefined || (existingError !== undefined && error.cause === existingError);
}

function setBoundedRecord(key: string, value: NodeErrorDebugRecord) {
    if (records.has(key)) records.delete(key);
    records.set(key, value);
    if (records.size > MAX_RECORDS) {
        const oldest = records.keys().next().value;
        if (oldest !== undefined) records.delete(oldest);
    }
}

export function recordNodeErrorDebug(entry: RecordNodeErrorInput) {
    if (entry.action === "command") {
        const recordedNodeId = findRecordedErrorNodeId(entry.error);
        if (recordedNodeId && recordedNodeId !== entry.nodeId) return;
    } else if (entry.error && typeof entry.error === "object") {
        recordedErrorNodes.set(entry.error, entry.nodeId);
    }

    const now = Date.now();
    const key = recordKey(entry.projectId, entry.nodeId, entry.slotId);
    const existing = records.get(key);
    const extracted = entry.model ?? extractErrorDebugContext(entry.error);
    const incomingUpstream = entry.upstream?.length ? entry.upstream : extracted?.upstream;
    const withinWindow = Boolean(existing && now - existing.recordedAt < MERGE_WINDOW_MS);

    if (
        entry.action === "command" &&
        existing &&
        existing.action &&
        existing.action !== "command" &&
        !hasModelErrorSignal(entry.error, extracted, incomingUpstream)
    ) {
        const sameCommand = !entry.commandId || !existing.commandId || entry.commandId === existing.commandId;
        if (!withinWindow || !sameCommand) return;
    }

    const keepExistingError =
        withinWindow &&
        Boolean(existing?.error) &&
        !isGenericPluginWrapper(existing?.error) &&
        (entry.error === undefined || isGenericPluginWrapper(entry.error, existing?.error));

    const merged: NodeErrorDebugRecord = {
        timestamp: entry.timestamp ?? (keepExistingError && existing ? existing.timestamp : new Date(now).toISOString()),
        recordedAt: now,
        projectId: entry.projectId ?? existing?.projectId,
        nodeId: entry.nodeId,
        slotId: entry.slotId,
        pluginId: entry.pluginId ?? (withinWindow ? existing?.pluginId : undefined),
        commandId: entry.commandId ?? (withinWindow ? existing?.commandId : undefined),
        action: entry.action && entry.action !== "command"
            ? entry.action
            : (withinWindow ? existing?.action : undefined) ?? entry.action,
        displayedError: entry.displayedError ?? (withinWindow ? existing?.displayedError : undefined),
        error: keepExistingError ? existing!.error : (entry.error ?? (withinWindow ? existing?.error : undefined)),
        model: extracted ? { kind: extracted.kind, durationMs: extracted.durationMs } : (withinWindow ? existing?.model : undefined),
        upstream: incomingUpstream?.map(({ status }) => ({ status })) ?? (withinWindow ? existing?.upstream : undefined),
    };
    setBoundedRecord(key, merged);
}

export function clearNodeErrorDebug(
    projectId: string | undefined,
    nodeId: string,
    slotId?: string,
    options?: { clearNodeLevel?: boolean },
) {
    if (slotId !== undefined) {
        records.delete(recordKey(projectId, nodeId, slotId));
        if (options?.clearNodeLevel) records.delete(recordKey(projectId, nodeId));
        return;
    }
    const prefix = `${projectId ?? ""}\u0000${nodeId}\u0000`;
    for (const key of [...records.keys()]) {
        if (key.startsWith(prefix)) records.delete(key);
    }
}

export function getNodeErrorDebug(projectId: string | undefined, nodeId: string, slotId?: string): NodeErrorDebugRecord | undefined {
    if (slotId !== undefined) {
        const slotRecord = records.get(recordKey(projectId, nodeId, slotId));
        if (slotRecord) return slotRecord;
    }
    return records.get(recordKey(projectId, nodeId));
}

export function resetNodeErrorDebugStore() {
    records.clear();
}

// Embedded clipboard reports must not include open-ended data. Prompts, arbitrary
// exception text, media and signed links can occur in any request or response field.
function diagnosticError(error: unknown, displayedError?: string) {
    let current = error;
    const messages = { ...modelErrorMessages, ...pluginErrorMessages };
    for (let depth = 0; depth < 6 && current instanceof Error; depth += 1) {
        if (current instanceof ModelExecutionError || current instanceof PluginError) {
            const code = current.code;
            if (code !== "PLUGIN_OPERATION_FAILED" && Object.hasOwn(messages, code)) {
                return { code, message: messages[code] };
            }
        }
        current = current.cause;
    }
    const known = Object.entries(messages).find(([, message]) => message === displayedError);
    if (known) return { code: known[0], message: known[1] };
    const code = error instanceof PluginError ? "PLUGIN_OPERATION_FAILED" : "MODEL_FAILED";
    return { code, message: messages[code] };
}

export function buildNodeErrorDebugText(
    node: ReadonlyCanvasNode | CanvasNodeData,
    options?: { projectId?: string; slotId?: string },
): string {
    const { projectId, slotId } = options ?? {};
    const record = getNodeErrorDebug(projectId, node.id, slotId);
    const slotError = slotId
        ? node.metadata?.images?.find((item) => item.id === slotId)?.errorDetails
            ?? node.metadata?.texts?.find((item) => item.id === slotId)?.errorDetails
        : undefined;
    const duration = record?.model?.durationMs;
    const kind = record?.model?.kind;
    return formatErrorDebugReport({
        timestamp: new Date(record?.recordedAt ?? Date.now()).toISOString(),
        appVersion: typeof __APP_VERSION__ !== "undefined" ? __APP_VERSION__ : undefined,
        node: {
            type: ["image", "video", "audio", "text", "group"].includes(node.type) ? node.type : "custom",
            status: "error",
            metadata: {
                referenceCount: Array.isArray(node.metadata?.references) ? node.metadata.references.length : 0,
                batchSlot: slotId !== undefined,
            },
        },
        model: {
            kind: kind && ["image", "video", "video-query", "audio", "text", "chat", "summary"].includes(kind) ? kind : undefined,
            durationMs: typeof duration === "number" && Number.isFinite(duration) ? Math.round(duration) : undefined,
        },
        error: diagnosticError(record?.error, slotError ?? node.metadata?.errorDetails ?? record?.displayedError),
        upstream: record?.upstream?.map(({ status }) => ({ status: typeof status === "number" ? status : undefined })),
    });
}
