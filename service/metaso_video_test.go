package service

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/tigerowo/infinite-canvas/model"
)

func TestMetasoEndpointsAndDiscovery(t *testing.T) {
	for _, base := range []string{"https://metaso.cn", "https://metaso.cn/", "https://metaso.cn/api/minimax/"} {
		channel := model.ModelChannel{Protocol: "minimax", BaseURL: base, APIKey: "fixture-key"}
		if got := BuildModelChannelURL(channel, "/v2/video_generation"); got != "https://metaso.cn/api/minimax/v2/video_generation" { t.Fatal(got) }
		stubProtocolAdminHTTP(t, func(r *http.Request) (*http.Response, error) {
			if r.Method != http.MethodGet || r.URL.String() != "https://metaso.cn/api/minimax/v1/models" || r.Header.Get("Authorization") != "Bearer fixture-key" { t.Fatalf("unexpected request: %s %s", r.Method, r.URL) }
			return protocolAdminResponse(`{"data":[{"id":"MiniMax-H3"},{"id":"happywan"},{"id":"MiniMax-H3-Image"}]}`), nil
		})
		models, err := AdminChannelModels(nil, channel)
		if err != nil || len(models) != 3 { t.Fatalf("models=%v err=%v", models, err) }
		if _, err := AdminTestChannelModel(nil, channel, "happywan"); err != nil { t.Fatal(err) }
		if _, err := AdminTestChannelModel(nil, channel, "happywan-prime"); err == nil { t.Fatal("model not in account must fail") }
		if !IsMiniMaxMetasoImageChannel(channel, "MiniMax-H3-Image") { t.Fatal("root URL must retain H3 image support") }
	}
	channel := model.ModelChannel{Protocol: "minimax", BaseURL: "https://api.minimax.cn"}
	if got := BuildModelChannelURL(channel, "/v2/video_generation"); got != "https://api.minimax.cn/v2/video_generation" { t.Fatal(got) }
}

func TestMetasoHappyWanRequestContract(t *testing.T) {
	base := `{"model":"happywan","content":[{"type":"text","text":"湖面"}],"duration":45,"resolution":"1080P","ratio":"9:16","model_parameters":{"generate_audio":false,"seed":42,"output_format":"mp4"}}`
	for _, test := range []struct{ name, body string; invalid bool }{
		{"text 45s", base, false},
		{"single last frame", strings.Replace(base, `"content":[`, `"content":[{"type":"image_url","image_url":{"url":"https://media.invalid/last.png"},"role":"last_frame"},`, 1), false},
		{"audio only", strings.Replace(base, `"content":[`, `"content":[{"type":"audio_url","audio_url":{"url":"https://media.invalid/a.mp3"},"role":"reference_audio"},`, 1), false},
		{"auto duration", strings.Replace(base, `"duration":45`, `"duration":-1`, 1), true},
		{"fractional duration", strings.Replace(base, `"duration":45`, `"duration":2.5`, 1), true},
		{"too long", strings.Replace(base, `"duration":45`, `"duration":46`, 1), true},
		{"unsupported resolution", strings.Replace(base, `1080P`, `4k`, 1), true},
		{"empty prompt", strings.Replace(base, `湖面`, ` `, 1), true},
		{"bad seed", strings.Replace(base, `"seed":42`, `"seed":2147483648`, 1), true},
		{"string audio flag", strings.Replace(base, `"generate_audio":false`, `"generate_audio":"false"`, 1), true},
		{"mixed frames and refs", strings.Replace(base, `"content":[`, `"content":[{"type":"image_url","image_url":{"url":"https://media.invalid/1.png"},"role":"first_frame"},{"type":"audio_url","audio_url":{"url":"https://media.invalid/a.mp3"},"role":"reference_audio"},`, 1), true},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := NormalizeMetasoHappyWanBody([]byte(test.body))
			if (err != nil) != test.invalid { t.Fatalf("payload=%s err=%v", got, err) }
			if err != nil { return }
			var value map[string]any
			if err := json.Unmarshal(got, &value); err != nil { t.Fatal(err) }
			if value["duration"] != float64(45) || value["resolution"] != "1080p" || value["ratio"] != "9:16" { t.Fatal(value) }
			if value["model_parameters"].(map[string]any)["generate_audio"] != false { t.Fatal("audio false must not be lost") }
		})
	}
}
