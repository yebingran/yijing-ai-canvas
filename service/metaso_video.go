package service

import (
	"encoding/json"
	"math"
	"slices"
	"strings"
)

// NormalizeMetasoHappyWanBody 校验秘塔统一视频接口的 HappyWan 请求。
func NormalizeMetasoHappyWanBody(body []byte) ([]byte, error) {
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, safeMessageError{message: "秘塔 HappyWan 请求必须是 JSON"}
	}
	duration, ok := payload["duration"].(float64)
	if !ok || duration != math.Trunc(duration) || duration < 2 || duration > 45 {
		return nil, safeMessageError{message: "秘塔 HappyWan 时长须为 2–45 的整数秒，不支持自动时长"}
	}
	resolution, _ := payload["resolution"].(string)
	resolution = strings.ToLower(strings.TrimSpace(resolution))
	if resolution == "" { resolution = "720p" }
	if !slices.Contains([]string{"480p", "720p", "1080p"}, resolution) {
		return nil, safeMessageError{message: "秘塔 HappyWan 仅支持 480p、720p、1080p"}
	}
	ratio, _ := payload["ratio"].(string)
	if ratio == "" { ratio = "adaptive" }
	if !slices.Contains([]string{"adaptive", "21:9", "16:9", "4:3", "1:1", "3:4", "9:16"}, ratio) {
		return nil, safeMessageError{message: "秘塔 HappyWan 画面比例不受支持"}
	}
	content, _ := payload["content"].([]any)
	counts := map[string]int{}
	for _, raw := range content {
		item, _ := raw.(map[string]any)
		kind, _ := item["type"].(string)
		if kind == "text" {
			text, _ := item["text"].(string)
			if strings.TrimSpace(text) == "" { return nil, safeMessageError{message: "秘塔 HappyWan 提示词不能为空"} }
			counts["text"]++
			continue
		}
		role, _ := item["role"].(string)
		valid := kind == "image_url" && slices.Contains([]string{"first_frame", "last_frame", "reference_image"}, role) || kind == "video_url" && role == "reference_video" || kind == "audio_url" && role == "reference_audio"
		media, _ := item[kind].(map[string]any)
		address, _ := media["url"].(string)
		if !valid || strings.TrimSpace(address) == "" {
			return nil, safeMessageError{message: "秘塔 HappyWan 素材类型、角色或地址无效"}
		}
		counts[role]++
	}
	if counts["text"] != 1 { return nil, safeMessageError{message: "秘塔 HappyWan 必须包含一条提示词"} }
	if counts["first_frame"] > 1 || counts["last_frame"] > 1 || counts["reference_image"] > 50 || counts["reference_video"] > 10 || counts["reference_audio"] > 10 {
		return nil, safeMessageError{message: "秘塔 HappyWan 素材数量超过限制（图片 50、视频 10、音频 10，首尾帧各一张）"}
	}
	if counts["first_frame"]+counts["last_frame"] > 0 && counts["reference_image"]+counts["reference_video"]+counts["reference_audio"] > 0 {
		return nil, safeMessageError{message: "秘塔 HappyWan 首尾帧不能与参考图片、视频或音频混用"}
	}
	if params, exists := payload["model_parameters"]; exists {
		values, ok := params.(map[string]any)
		if !ok { return nil, safeMessageError{message: "秘塔 HappyWan 扩展参数必须是对象"} }
		if audio, exists := values["generate_audio"]; exists {
			if _, ok := audio.(bool); !ok { return nil, safeMessageError{message: "秘塔 HappyWan 声音开关必须是布尔值"} }
		}
		if seed, exists := values["seed"]; exists {
			value, ok := seed.(float64)
			if !ok || value != math.Trunc(value) || value < 0 || value > 2147483647 { return nil, safeMessageError{message: "秘塔 HappyWan seed 须为 0–2147483647 的整数"} }
		}
		if format, exists := values["output_format"]; exists && format != "mp4" { return nil, safeMessageError{message: "秘塔 HappyWan 仅支持 mp4 格式"} }
	}
	payload["model"], payload["resolution"], payload["ratio"] = "happywan", resolution, ratio
	return json.Marshal(payload)
}
