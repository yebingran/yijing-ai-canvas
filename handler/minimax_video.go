package handler

import (
	"encoding/json"

	"github.com/tigerowo/infinite-canvas/model"
	"github.com/tigerowo/infinite-canvas/service"
)

func isMiniMaxVideoChannel(channel model.ModelChannel, modelName string) bool {
	return service.IsMiniMaxChannel(channel) && (service.IsMiniMaxH3ModelName(modelName) || service.IsMetasoHappyWanChannel(channel, modelName))
}

func readMiniMaxVideoError(payload []byte, channel model.ModelChannel, modelName string) string {
	if !isMiniMaxVideoChannel(channel, modelName) { return "" }
	var root struct {
		BaseResp struct { Code int `json:"status_code"`; Message string `json:"status_msg"` } `json:"base_resp"`
	}
	if json.Unmarshal(payload, &root) == nil && root.BaseResp.Code != 0 { return firstNonEmpty(root.BaseResp.Message, "秘塔 / MiniMax 视频请求失败") }
	return ""
}

func transformMiniMaxVideoTaskResponse(payload []byte) ([]byte, bool) {
	var root struct {
		Task map[string]any `json:"task"`
	}
	if json.Unmarshal(payload, &root) != nil || root.Task == nil {
		return nil, false
	}
	root.Task["task_id"] = readStringPath(root.Task, "id")
	root.Task["video_url"] = readStringPath(root.Task, "content.url")
	root.Task["size"] = readStringPath(root.Task, "resolution")
	if root.Task["status"] == "cancelled" {
		root.Task["status"] = "failed"
		root.Task["error"] = map[string]any{"message": "秘塔视频任务已取消"}
	}
	transformed, err := json.Marshal(root.Task)
	return transformed, err == nil
}
