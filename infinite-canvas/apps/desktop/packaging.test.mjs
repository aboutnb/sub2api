import assert from "node:assert/strict";
import { createRequire } from "node:module";
import { test } from "node:test";
import { pathToFileURL } from "node:url";

const packager = createRequire(import.meta.url).resolve("@electron/packager");
const fromPackager = createRequire(packager);

// Load each installed consumer, not just the standalone plist module.
for (const [name, entry] of [
    ["packager", packager],
    ["osx-sign", fromPackager.resolve("@electron/osx-sign")],
    ["universal", fromPackager.resolve("@electron/universal")],
]) {
    test(`${name} imports its plist dependency and round-trips bundle metadata`, async () => {
        await import(pathToFileURL(entry).href);
        const path = createRequire(entry).resolve("plist");
        const { default: plist } = await import(pathToFileURL(path).href);
        const metadata = { CFBundleName: "Canvas", CFBundleVersion: "0.6.0", Flags: [1, true] };
        assert.deepEqual(plist.parse(plist.build(metadata)), metadata);
    });
}
