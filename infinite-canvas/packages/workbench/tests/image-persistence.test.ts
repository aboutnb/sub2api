import { test } from "node:test";
import assert from "node:assert/strict";
import { initializeStorage } from "../src/services/storage/runtime.ts";
import { initializeNetwork } from "../src/services/network/runtime.ts";
import { createMemoryStorage } from "./helpers/storage";

// Exercise the production persistence path with deterministic decode/storage
// adapters. Actual browser decoding and IndexedDB remain separate acceptance.
const originals = new Map<string, Blob>();
const previews = new Map<string, Blob>();
const collection = (values: Map<string, Blob>) => ({
    async getItem(key: string) { return values.get(key) ?? null; },
    async setItem(key: string, value: Blob) { values.set(key, value); return value; },
});
initializeStorage({ ...createMemoryStorage(), images: collection(originals), previews: collection(previews) } as never);
initializeNetwork({ kind: "browser", url: (url) => url });
const { useConfigStore } = await import("../src/stores/use-config-store");
const { prepareImageResult } = await import("../src/pages/create/image-result");
const { persistImageOriginal, readImageBlob } = await import("../src/services/image-storage");
Object.assign(globalThis, {
    window: globalThis,
    Image: class {
        naturalWidth = 1024;
        naturalHeight = 1024;
        onload?: () => void;
        set src(_url: string) { queueMicrotask(() => this.onload?.()); }
    },
    createImageBitmap: async () => ({ width: 1024, height: 1024, close() {} }),
    document: {
        createElement: () => ({
            getContext: () => ({ drawImage() {} }),
            toBlob: (callback: (blob: Blob) => void) => callback(new Blob(["thumbnail"])),
        }),
    },
});

test("inline image results retain original bytes for history and asset reads", async () => {
    const source = "data:image/png;base64,iVBORw0KGgo=";
    const result = await prepareImageResult("result-1", source, performance.now());
    assert.ok(result.storageKey);
    assert.equal(result.dataUrl, undefined);
    assert.equal(result.bytes, 8);
    assert.equal(previews.has(result.storageKey), false);
    const { config } = useConfigStore.getState();
    useConfigStore.setState({ config: { ...config, generateImageThumbnails: true } });
    try {
        const second = await prepareImageResult("result-2", source, performance.now());
        assert.ok(second.storageKey && previews.has(second.storageKey));
    } finally {
        useConfigStore.setState({ config });
    }
    for (let read = 0; read < 2; read++) {
        const blob = await readImageBlob(result.storageKey, undefined);
        assert.equal(Buffer.from(await blob.arrayBuffer()).toString("base64"), "iVBORw0KGgo=");
    }
});

test("an expired original fails once without pretending the thumbnail is original", async (t) => {
    let calls = 0;
    t.mock.method(globalThis, "fetch", async () => {
        calls++;
        return new Response(null, { status: 404 });
    });
    await assert.rejects(
        prepareImageResult("expired", "https://example.com/expired.png", performance.now()),
        { name: "ImageResponseError" },
    );
    assert.equal(calls, 1);
    previews.set("missing-original", new Blob(["thumbnail"]));
    await assert.rejects(readImageBlob("missing-original", undefined));
});

test("an aborted generation result is not persisted", async () => {
    const count = originals.size;
    const controller = new AbortController();
    controller.abort();
    await assert.rejects(prepareImageResult("aborted", "data:image/png;base64,iVBORw0KGgo=", performance.now(), controller.signal));
    assert.equal(originals.size, count);
});

test("saving a remote asset stores original bytes and reuses an existing original", async (t) => {
    t.mock.method(globalThis, "fetch", async () => new Response(new Blob(["original"], { type: "image/png" })));
    const saved = await persistImageOriginal(undefined, "https://example.com/image.png");
    assert.ok(saved.storageKey);
    assert.equal(saved.bytes, 8);
    assert.equal(saved.mimeType, "image/png");
    const count = originals.size;
    const again = await persistImageOriginal(saved.storageKey, undefined);
    assert.equal(again.storageKey, saved.storageKey);
    assert.equal(originals.size, count);
    assert.equal(await (await readImageBlob(saved.storageKey, undefined)).text(), "original");
});

test("saving a missing original does not report success or create another asset", async (t) => {
    const count = originals.size;
    t.mock.method(globalThis, "fetch", async () => new Response(null, { status: 404 }));
    await assert.rejects(persistImageOriginal(undefined, "https://example.com/gone.png"), { name: "ImageResponseError" });
    assert.equal(originals.size, count);
});
