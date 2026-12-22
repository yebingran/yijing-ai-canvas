import { miniMaxTtsModels } from "@/lib/minimax-tts";
import { normalizeSeedanceRatio } from "@/lib/seedance-video";
import { channelProtocolForConfig, type AiConfig } from "@/stores/use-config-store";

export const MINIMAX_CHANNEL_PROTOCOL = "minimax" as const;
export const miniMaxModels = ["MiniMax-H3", ...miniMaxTtsModels] as const;

export function isMiniMaxChannel(channel?: { protocol?: string }) {
    return channel?.protocol === MINIMAX_CHANNEL_PROTOCOL;
}

export function isMiniMaxH3Config(config: AiConfig, modelName: string) {
    const model = modelName.trim();
    return model.toLowerCase() === "minimax-h3"
        && channelProtocolForConfig({ ...config, model, videoModel: model }) === MINIMAX_CHANNEL_PROTOCOL;
}

export function isMetasoBaseUrl(baseUrl = "") {
    try {
        const url = new URL(baseUrl.trim());
        return url.protocol === "https:" && url.host === "metaso.cn" && ["", "/api/minimax"].includes(url.pathname.replace(/\/+$/, ""));
    } catch { return false; }
}

export function miniMaxBaseUrl(baseUrl: string) {
    return isMetasoBaseUrl(baseUrl) ? "https://metaso.cn/api/minimax" : baseUrl.trim().replace(/\/+$/, "");
}

export function isMetasoHappyWanConfig(config: AiConfig, modelName: string) {
    return modelName.trim().toLowerCase() === "happywan" && channelProtocolForConfig({ ...config, model: modelName, videoModel: modelName }) === MINIMAX_CHANNEL_PROTOCOL;
}

export function isMiniMaxVideoConfig(config: AiConfig, modelName: string) {
    return isMiniMaxH3Config(config, modelName) || isMetasoHappyWanConfig(config, modelName);
}

export function normalizeMiniMaxH3Resolution(value: string) {
    const resolution = value.trim().toLowerCase().replace(/p$/, "");
    return ["480", "1080"].includes(resolution) ? `${resolution}P` : ["2k", "4k"].includes(resolution) ? "2K" : "768P";
}

export function normalizeMiniMaxH3Duration(value: string) {
    const seconds = Math.floor(Number(value) || 5);
    return Math.max(4, Math.min(15, seconds));
}

export function normalizeMiniMaxH3Ratio(value: string) {
    return normalizeSeedanceRatio(value);
}
