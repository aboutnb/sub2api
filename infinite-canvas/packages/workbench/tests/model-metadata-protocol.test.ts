import { test } from 'node:test';
import assert from 'node:assert/strict';
import { detectChannelModel } from '../src/lib/model-utils.ts';

test('known output modality selects the call protocol instead of the alias name', () => {
    const image = detectChannelModel('custom-alias', { output_modalities: ['image'], max_input_tokens: 16000 });
    assert.equal(image.capability, 'image');
    assert.equal(image.scriptId, 'openai-image');
    assert.equal(image.agentSettings?.contextWindow, 16000);
    assert.equal(detectChannelModel('grok-video-custom', { output_modalities: ['video'] }).scriptId, 'grok-video-generations');
    assert.equal(detectChannelModel('image-analysis', { output_modalities: ['text'] }).capability, 'text');
});

test('missing or unknown metadata preserves existing defaults', () => {
    assert.equal(detectChannelModel('doubao-seedance-2-0').scriptId, 'seedance-video');
    assert.equal(detectChannelModel('MiniMax-H3').scriptId, 'minimax-h3-video');
    assert.equal(detectChannelModel('minimax/MINIMAX-H3').capability, 'video');
    assert.equal(detectChannelModel('MiniMax-M3').capability, 'text');
    assert.equal(detectChannelModel('gemini-image').scriptId, 'gemini-image');
    assert.equal(detectChannelModel('custom', { output_modalities: ['unknown'], max_input_tokens: -1 }).agentSettings, undefined);
    assert.equal(detectChannelModel('custom', { max_input_tokens: Infinity }).agentSettings, undefined);
});
