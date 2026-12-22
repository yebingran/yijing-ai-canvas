package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tigerowo/infinite-canvas/model"
	"github.com/tigerowo/infinite-canvas/service"
)

func TestMetasoHappyWanRouteAndStatus(t *testing.T) {
	for _, base := range []string{"https://metaso.cn", "https://metaso.cn/api/minimax"} {
		channel := model.ModelChannel{Protocol: "minimax", BaseURL: base}
		for path, want := range map[string]string{"/videos":"/v2/video_generation", "/videos/task-42":"/v2/query/video_generation/task-42"} {
			resolved := resolveAIProxyPath(channel, "happywan", path)
			if resolved != want || service.BuildModelChannelURL(channel, resolved) != "https://metaso.cn/api/minimax"+want { t.Fatalf("path %s resolved to %s", path, resolved) }
		}
		request := httptest.NewRequest(http.MethodGet, service.BuildModelChannelURL(channel, "/v2/query/video_generation/task-42"), nil)
		for _, test := range []struct{ payload, status, video, message string }{
			{`{"task":{"id":"task-42","status":"running"}}`, "running", "", ""},
			{`{"task":{"id":"task-42","status":"succeeded","content":{"url":"https://media.invalid/video.mp4"}}}`, "succeeded", "https://media.invalid/video.mp4", ""},
			{`{"task":{"id":"task-42","status":"failed","error":{"message":"余额不足"}}}`, "failed", "", "余额不足"},
			{`{"task":{"id":"task-42","status":"cancelled"}}`, "failed", "", "秘塔视频任务已取消"},
		} {
			payload := transformVideoStatusPayload([]byte(test.payload), request, channel, "happywan")
			value := testDirectRecord(t, protocolJSON(t, string(payload)))
			if value["task_id"] != "task-42" || value["status"] != test.status || value["video_url"] != test.video { t.Fatalf("status response: %s", payload) }
			if got := readVideoStatusErrorMessage([]byte(test.payload), payload, channel, "happywan"); got != test.message { t.Fatalf("error=%q want=%q", got, test.message) }
		}
		if got := readVideoCreateErrorMessage([]byte(`{"base_resp":{"status_code":1008,"status_msg":"积分不足"}}`), nil, channel, "happywan"); got != "积分不足" { t.Fatal(got) }
	}
}
