import assert from "node:assert/strict";
import test from "node:test";
import axios from "axios";
import { defaultConfig, type AiConfig } from "@/stores/use-config-store";
import { useUserStore } from "@/stores/use-user-store";
import { useChannelTranslationStore } from "@/stores/use-channel-translation-store";
import { createVideoGenerationTask, pollVideoGenerationTaskStatus, type VideoReferenceInput } from "./video";

function configFor(baseUrl: string): AiConfig {
    return { ...defaultConfig, channelMode: "local", model: "happywan", videoModel: "happywan", activeChannelId: "metaso", videoChannelId: "metaso", baseUrl, apiKey: "fixture-key", videoSeconds: "45", vquality: "1080", size: "720x1280", videoGenerateAudio: "false", videoWatermark: "true", localChannels: [{ id: "metaso", protocol: "minimax", name: "秘塔", baseUrl, apiKey: "fixture-key", models: ["happywan"] }] };
}

test("HappyWan creation and polling follow official URLs, body and status contracts", async (t) => {
    const original = axios.defaults.adapter;
    const originalUser = useUserStore.getState();
    const originalTranslations = useChannelTranslationStore.getState().accounts;
    useUserStore.setState({ token: "", user: null });
    useChannelTranslationStore.setState({ accounts: { guest: {} } });
    t.after(() => { axios.defaults.adapter = original; useUserStore.setState(originalUser); useChannelTranslationStore.setState({ accounts: originalTranslations }); });
    let calls = 0;
    let status = "running";
    let expectedRole = "";
    axios.defaults.adapter = async (request) => {
        calls++;
        assert.equal(request.headers.get("Authorization"), "Bearer fixture-key");
        let data: unknown;
        if (request.method === "post") {
            assert.equal(request.url, "https://metaso.cn/api/minimax/v2/video_generation");
            const body = JSON.parse(request.data);
            assert.equal(body.model, "happywan");
            assert.equal(body.duration, 45);
            assert.equal(body.resolution, "1080p");
            assert.equal(body.ratio, "9:16");
            assert.equal(body.aigc_watermark, true);
            assert.deepEqual(body.model_parameters, { generate_audio: false, output_format: "mp4" });
            assert.deepEqual(body.content[0], { type: "text", text: "湖面" });
            if (expectedRole) assert.equal(body.content[1].role, expectedRole);
            data = { task_id: "2130563439135961088", base_resp: { status_code: 0, status_msg: "success" } };
        } else {
            assert.equal(request.method, "get");
            assert.equal(request.url, "https://metaso.cn/api/minimax/v2/query/video_generation/2130563439135961088");
            data = { task: { id: "2130563439135961088", status, ...(status === "succeeded" ? { content: { url: "https://media.invalid/video.mp4" }, storageKey: "server:stored" } : {}), ...(status === "failed" ? { error: { message: "素材不符合要求" } } : {}) } };
        }
        return { data, status: 200, statusText: "OK", headers: {}, config: request };
    };
    for (const base of ["https://metaso.cn/", "https://metaso.cn/api/minimax"]) {
        const config = configFor(base);
        const created = await createVideoGenerationTask(config, "湖面");
        assert.equal(created.task.id, "2130563439135961088");
        assert.equal(created.pollId, "2130563439135961088");
        for (const next of ["running", "succeeded", "failed", "cancelled"]) {
            status = next;
            const result = await pollVideoGenerationTaskStatus(config, created.task);
            assert.equal(result.status, next === "cancelled" ? "failed" : next);
            if (next === "succeeded") assert.equal(result.video_url, "https://media.invalid/video.mp4");
            if (next === "failed") assert.equal(result.error?.message, "素材不符合要求");
        }
        for (const [role, input] of [
            ["last_frame", { lastFrame: { id: "frame", name: "尾帧", type: "image/png", dataUrl: "", url: "https://media.invalid/last.png" } }],
            ["reference_audio", { audioReferences: [{ id: "audio", name: "音频", type: "audio/mpeg", url: "https://media.invalid/a.mp3", durationMs: 45000 }] }],
        ] as Array<[string, VideoReferenceInput]>) {
            expectedRole = role;
            await createVideoGenerationTask(config, "湖面", input);
        }
        expectedRole = "";
        const before = calls;
        for (const patch of [{ videoSeconds: "-1" }, { videoSeconds: "46" }, { videoSeconds: "2.5" }, { vquality: "4k" }]) {
            await assert.rejects(createVideoGenerationTask({ ...config, ...patch }, "湖面"), /秘塔 HappyWan/);
        }
        await assert.rejects(createVideoGenerationTask(config, "湖面", { firstFrame: { id: "frame", name: "首帧", type: "image/png", dataUrl: "", url: "https://media.invalid/first.png" }, audioReferences: [{ id: "a", name: "音频", type: "audio/mpeg", url: "https://media.invalid/a.mp3" }] }), /首尾帧不能/);
        assert.equal(calls, before, "invalid parameters must not submit a task");
    }
});
