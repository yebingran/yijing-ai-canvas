import assert from "node:assert/strict";
import test from "node:test";
import { defaultConfig } from "@/stores/use-config-store";
import { isMetasoBaseUrl, isMetasoHappyWanConfig, isMiniMaxVideoConfig, miniMaxBaseUrl } from "./minimax-video";
import { supportsVideoFrameReferences } from "./video-model-capabilities";

test("Metaso root and prefixed URLs resolve to one API prefix without changing other providers", () => {
    for (const base of ["https://metaso.cn", "https://metaso.cn/", "https://metaso.cn/api/minimax/"]) {
        assert.equal(isMetasoBaseUrl(base), true);
        assert.equal(miniMaxBaseUrl(base), "https://metaso.cn/api/minimax");
    }
    for (const base of ["https://api.minimax.cn", "https://cp.compshare.cn", "https://metaso.cn.example", "https://metaso.cn/api/openai"]) {
        assert.equal(isMetasoBaseUrl(base), false);
        assert.equal(miniMaxBaseUrl(base), base);
    }
});

test("HappyWan routes by selected protocol, retaining APIMart and H3 behavior", () => {
    const config = { ...defaultConfig, channelMode: "remote" as const, model: "happywan", videoModel: "happywan", videoChannelId: "metaso", publicChannels: [
        { id: "metaso", protocol: "minimax" as const, name: "秘塔", baseUrl: "https://metaso.cn", models: ["happywan"], weight: 1, timeout: 600 },
        { id: "apimart", protocol: "apimart" as const, name: "APIMart", baseUrl: "https://api.apimart.ai", models: ["happywan"], weight: 1, timeout: 600 },
    ] };
    assert.equal(isMetasoHappyWanConfig(config, "happywan"), true);
    assert.equal(isMiniMaxVideoConfig(config, "happywan"), true);
    assert.equal(isMiniMaxVideoConfig({ ...config, videoChannelId: "apimart" }, "happywan"), false);
    assert.equal(isMiniMaxVideoConfig({ ...config, model: "MiniMax-H3", videoModel: "MiniMax-H3" }, "MiniMax-H3"), true);
    assert.equal(supportsVideoFrameReferences("happywan", "minimax"), true);
    assert.equal(supportsVideoFrameReferences("happywan", "apimart"), true);
});
