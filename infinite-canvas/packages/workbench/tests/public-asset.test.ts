import { test } from "node:test";
import assert from "node:assert/strict";
import { publicAsset } from "../src/lib/public-asset.ts";
import { resolveModelIcon, isMonochromeModelIcon } from "../src/lib/model-utils.ts";

test("public assets follow root and nested deployment paths", () => {
    for (const base of ["/", "/infinite-canvas-app/", "/nested/canvas/"]) {
        assert.equal(publicAsset("/agents/codex-color.svg", base), `${base}agents/codex-color.svg`);
        assert.equal(publicAsset("logo.svg", base), `${base}logo.svg`);
    }
});

test("model icon theme classification survives deployment path resolution", () => {
    assert.ok(isMonochromeModelIcon(resolveModelIcon("gpt-4")));
    assert.ok(!isMonochromeModelIcon(resolveModelIcon("gemini")));
    assert.equal(resolveModelIcon("custom-unknown"), "");
});
