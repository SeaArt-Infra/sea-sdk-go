package sa_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	sa "github.com/SeaArt-Infra/sea-sdk-go"
)

func TestMediaCreate_SubmitsRawBody(t *testing.T) {
	_, client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		if r.URL.Path != "/v1/generation" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}

		if got := r.Header.Get("X-Model"); got != "alibaba_wanx26_i2v_flash" {
			t.Fatalf("unexpected model header: %s", got)
		}
		body := extractBody(t, r)
		if _, ok := body["model"]; ok {
			t.Fatalf("model must not be in body: %v", body["model"])
		}
		if body["moderation"] != true {
			t.Fatalf("unexpected moderation: %v", body["moderation"])
		}

		input := body["input"].([]any)
		params := input[0].(map[string]any)["params"].(map[string]any)
		modelInput := params["input"].(map[string]any)
		if modelInput["img_url"] != "https://dashscope.oss-cn-beijing.aliyuncs.com/images/dog_and_girl.jpeg" {
			t.Fatalf("unexpected img_url: %v", modelInput["img_url"])
		}
		parameters := params["parameters"].(map[string]any)
		if parameters["duration"] != float64(5) {
			t.Fatalf("unexpected duration: %v", parameters["duration"])
		}

		writeJSON(w, 200, map[string]any{
			"id":     "task_create",
			"status": "in_progress",
			"model":  "alibaba_wanx26_i2v_flash",
		})
	})

	task, err := client.Modal.Create(context.Background(), sa.JSONMap{
		"moderation": true,
		"model":      "alibaba_wanx26_i2v_flash",
		"input": []map[string]any{
			{
				"params": map[string]any{
					"input": map[string]any{
						"img_url": "https://dashscope.oss-cn-beijing.aliyuncs.com/images/dog_and_girl.jpeg",
						"prompt":  "小狗和女孩在秋天的公园里快乐地玩耍",
					},
					"parameters": map[string]any{
						"resolution":    "720P",
						"duration":      5,
						"prompt_extend": true,
						"watermark":     false,
					},
				},
			},
		},
	}, sa.WithHeader("X-Trace-Id", "trace-123"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if task.ID != "task_create" {
		t.Fatalf("unexpected task id: %s", task.ID)
	}
	if task.Status != "in_progress" {
		t.Fatalf("unexpected status: %s", task.Status)
	}
	if task.Model != "alibaba_wanx26_i2v_flash" {
		t.Fatalf("unexpected model: %s", task.Model)
	}
}

func TestModalCreateComfyUITaskAndListTemplateSpecs(t *testing.T) {
	_, client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/template/specs" {
			if r.Method != http.MethodPost {
				t.Fatalf("unexpected template method: %s", r.Method)
			}
			body := extractBody(t, r)
			if body["type"] != "comfyui" {
				t.Fatalf("unexpected template type: %v", body["type"])
			}
			writeJSON(w, 200, map[string]any{
				"type": "comfyui",
				"templates": []any{map[string]any{
					"template_id": "template-1",
					"inputs":      []any{map[string]any{"field": "prompt", "required": true, "constraints": map[string]any{"default": "hello"}}},
					"outputs":     []any{map[string]any{"node_id": "3", "node_type": "SaveImage"}},
				}},
			})
			return
		}
		if r.URL.Path != "/v1/generation" || r.Header.Get("X-Model") != "comfyui" {
			t.Fatalf("unexpected generation request: %s model=%s", r.URL.Path, r.Header.Get("X-Model"))
		}
		body := extractBody(t, r)
		if _, ok := body["model"]; ok {
			t.Fatal("model must not be in body")
		}
		input := body["input"].([]any)
		params := input[0].(map[string]any)["params"].(map[string]any)
		if params["template_id"] != "template-1" || params["high_memory"] != true {
			t.Fatalf("unexpected params: %v", params)
		}
		writeJSON(w, 200, map[string]any{"id": "task-comfy", "status": "in_progress", "model": "comfyui"})
	})

	highMemory := true
	task, err := client.Modal.CreateComfyUITask(context.Background(), "template-1", []sa.ComfyUIInput{{Field: "prompt", Value: "hello"}}, &highMemory)
	if err != nil || task.ID != "task-comfy" {
		t.Fatalf("unexpected task: task=%v err=%v", task, err)
	}
	specs, err := client.Modal.ListComfyUITemplates(context.Background(), []string{"template-1"})
	if err != nil || len(specs.Templates) != 1 || specs.Templates[0].Inputs[0].Field != "prompt" {
		t.Fatalf("unexpected specs: specs=%v err=%v", specs, err)
	}
}

func TestModalPrecharge_ReturnsBillingPreview(t *testing.T) {
	_, client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		if r.URL.Path != "/v1/generation/precharge" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}

		if got := r.Header.Get("X-Model"); got != "volces_seedream_4_5" {
			t.Fatalf("unexpected model header: %s", got)
		}
		body := extractBody(t, r)
		if body["id"] != "d88pmute87128c73e9r0d0" {
			t.Fatalf("unexpected id: %v", body["id"])
		}
		if _, ok := body["model"]; ok {
			t.Fatalf("model must not be in body: %v", body["model"])
		}
		if body["moderation"] != false {
			t.Fatalf("unexpected moderation: %v", body["moderation"])
		}
		input := body["input"].([]any)
		params := input[0].(map[string]any)["params"].(map[string]any)
		if params["prompt"] != "A dog" {
			t.Fatalf("unexpected prompt: %v", params["prompt"])
		}

		writeJSON(w, 200, map[string]any{
			"data": map[string]any{
				"billing_model":  "volces_seedream_4_5",
				"cost":           "0.035714285714",
				"currency":       "USD",
				"discount":       0.7,
				"hash":           "v1:18a733f04d227d572950ed8f1f98a9ba4cd37c168c5c98c05a5e574984f58eaf",
				"model":          "volces_seedream_4_5",
				"original_model": "volces_seedream_4_5",
				"sample_count":   4,
				"updated_at":     1780633394064,
			},
			"status": "success",
		})
	})

	resp, err := client.Modal.Precharge(context.Background(), sa.JSONMap{
		"id":         "d88pmute87128c73e9r0d0",
		"model":      "volces_seedream_4_5",
		"input":      []map[string]any{{"params": map[string]any{"prompt": "A dog"}}},
		"moderation": false,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Status != "success" {
		t.Fatalf("unexpected status: %s", resp.Status)
	}
	if resp.Data == nil {
		t.Fatal("expected precharge data")
	}
	if resp.Data.BillingModel != "volces_seedream_4_5" {
		t.Fatalf("unexpected billing model: %s", resp.Data.BillingModel)
	}
	if resp.Data.Cost == nil || resp.Data.Cost.String() != "0.035714285714" {
		t.Fatalf("unexpected cost: %v", resp.Data.Cost)
	}
	if resp.Data.Currency != "USD" {
		t.Fatalf("unexpected currency: %s", resp.Data.Currency)
	}
	if resp.Data.SampleCount != 4 {
		t.Fatalf("unexpected sample count: %d", resp.Data.SampleCount)
	}
}

func TestModalPrecharge_SupportsCacheMissResponse(t *testing.T) {
	_, client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/generation/precharge" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		writeJSON(w, 200, map[string]any{
			"data": map[string]any{
				"cost":           nil,
				"hash":           "v1:02833b68895eeb61bf214d35fd669502ef788e4c8d58505893414ae9632ca8ab",
				"model":          "volces_seedream_4_5",
				"original_model": "volces_seedream_4_5",
				"reason":         "COST_CACHE_MISS",
			},
			"status": "failed",
		})
	})

	resp, err := client.Modal.Precharge(context.Background(), sa.JSONMap{
		"id":         "d88pmute87128c73e9r0d0",
		"model":      "volces_seedream_4_5",
		"input":      []map[string]any{{"params": map[string]any{"prompt": "A dog"}}},
		"moderation": false,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Status != "failed" {
		t.Fatalf("unexpected status: %s", resp.Status)
	}
	if resp.Data == nil {
		t.Fatal("expected precharge data")
	}
	if resp.Data.Cost != nil {
		t.Fatalf("expected nil cost, got %v", resp.Data.Cost)
	}
	if resp.Data.Reason != "COST_CACHE_MISS" {
		t.Fatalf("unexpected reason: %s", resp.Data.Reason)
	}
}

func TestMediaGet_ReturnsTask(t *testing.T) {
	_, client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		if r.URL.Path != "/v1/generation/task/task_abc123" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}

		writeJSON(w, 200, map[string]any{
			"id":       "task_abc123",
			"status":   "completed",
			"progress": 1.0,
			"model":    "vidu_q3_reference",
			"output": []map[string]any{
				{
					"content": []map[string]any{
						{"type": "video", "url": "https://example.com/out.mp4"},
					},
				},
			},
		})
	})

	task, err := client.Modal.Get(context.Background(), "task_abc123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if task.ID != "task_abc123" {
		t.Fatalf("unexpected task id: %s", task.ID)
	}
	if task.Status != "completed" {
		t.Fatalf("unexpected status: %s", task.Status)
	}
	if task.Progress != 1.0 {
		t.Fatalf("unexpected progress: %v", task.Progress)
	}
	if len(task.Output) != 1 {
		t.Fatalf("unexpected output count: %d", len(task.Output))
	}
}

func TestModalListModels_SearchesSkillModels(t *testing.T) {
	_, client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		if r.URL.Path != "/v1/models/skill/search" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Fatalf("unexpected authorization: %s", got)
		}
		if got := r.Header.Get("Accept"); got != "application/json" {
			t.Fatalf("unexpected accept: %s", got)
		}

		query := r.URL.Query()
		if query.Get("q") != "animate" {
			t.Fatalf("unexpected q: %s", query.Get("q"))
		}
		if query.Get("input") != "image" {
			t.Fatalf("unexpected input: %s", query.Get("input"))
		}
		if query.Get("output") != "video" {
			t.Fatalf("unexpected output: %s", query.Get("output"))
		}
		if query.Get("type") != "i2v" {
			t.Fatalf("unexpected type: %s", query.Get("type"))
		}
		if query.Get("provider") != "alibaba" {
			t.Fatalf("unexpected provider: %s", query.Get("provider"))
		}
		if query.Get("limit") != "2" {
			t.Fatalf("unexpected limit: %s", query.Get("limit"))
		}

		writeJSON(w, 200, map[string]any{
			"hits": []map[string]any{
				{
					"id":            "alibaba_animate_anyone_detect",
					"name":          "alibaba_animate_anyone_detect",
					"provider":      "alibaba",
					"input":         "image",
					"output":        "video",
					"media_type":    "video",
					"tags":          []string{"i2v"},
					"tags_abbr":     "i2v",
					"skill_content": "# alibaba_animate_anyone_detect",
				},
			},
			"query":              "animate",
			"limit":              2,
			"estimatedTotalHits": 1,
		})
	})

	resp, err := client.Modal.ListModels(context.Background(), sa.ModalModelSearchParams{
		Query:    "animate",
		Input:    "image",
		Output:   "video",
		Type:     "i2v",
		Provider: "alibaba",
		Limit:    2,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Query != "animate" {
		t.Fatalf("unexpected query: %s", resp.Query)
	}
	if resp.Limit != 2 {
		t.Fatalf("unexpected limit: %d", resp.Limit)
	}
	if resp.EstimatedTotalHits != 1 {
		t.Fatalf("unexpected total hits: %d", resp.EstimatedTotalHits)
	}
	if len(resp.Hits) != 1 {
		t.Fatalf("unexpected hit count: %d", len(resp.Hits))
	}
	if resp.Hits[0]["name"] != "alibaba_animate_anyone_detect" {
		t.Fatalf("unexpected hit name: %v", resp.Hits[0]["name"])
	}
}

func TestModalSearchModelsAlias(t *testing.T) {
	_, client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/models/skill/search" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.URL.Query().Get("q"); got != "" {
			t.Fatalf("unexpected q: %s", got)
		}
		if got := r.URL.Query().Get("limit"); got != "2" {
			t.Fatalf("unexpected limit: %s", got)
		}

		writeJSON(w, 200, map[string]any{
			"hits":  []map[string]any{},
			"query": "",
			"limit": 2,
		})
	})

	resp, err := client.Modal.SearchModels(context.Background(), sa.ModalModelSearchParams{Limit: 2})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Limit != 2 {
		t.Fatalf("unexpected limit: %d", resp.Limit)
	}
}

func TestModalGetModelSkill_ReturnsMarkdown(t *testing.T) {
	_, client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		if r.URL.Path != "/v1/models/skill/alibaba_animate_anyone_detect" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Fatalf("unexpected authorization: %s", got)
		}
		if got := r.Header.Get("Accept"); got != "application/json" {
			t.Fatalf("unexpected accept: %s", got)
		}

		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("# alibaba_animate_anyone_detect\n\nparameters"))
	})

	content, err := client.Modal.GetModelSkill(context.Background(), "alibaba_animate_anyone_detect")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if content != "# alibaba_animate_anyone_detect\n\nparameters" {
		t.Fatalf("unexpected content: %q", content)
	}
}

func TestModalGetModelSkill_RequiresModel(t *testing.T) {
	_, client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("request should not be sent: %s %s", r.Method, r.URL.Path)
	})

	_, err := client.Modal.GetModelSkill(context.Background(), " ")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestModalScanImage_PostsImageScanRequest(t *testing.T) {
	_, client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		if r.URL.Path != "/v1/image/scan" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Fatalf("unexpected authorization: %s", got)
		}
		if got := r.Header.Get("X-Trace-Id"); got != "trace-scan" {
			t.Fatalf("unexpected trace header: %s", got)
		}

		body := extractBody(t, r)
		if body["uri"] != "https://example.com/image.jpg" {
			t.Fatalf("unexpected uri: %v", body["uri"])
		}
		if body["detected_age"] != true {
			t.Fatalf("unexpected detected_age: %v", body["detected_age"])
		}
		if body["face_type"] != "monitor" {
			t.Fatalf("unexpected face_type: %v", body["face_type"])
		}
		if body["is_video"] != false {
			t.Fatalf("unexpected is_video: %v", body["is_video"])
		}
		if body["callback_url"] != "https://example.com/callback" {
			t.Fatalf("unexpected callback_url: %v", body["callback_url"])
		}
		callbackContext := body["callback_context"].(map[string]any)
		if callbackContext["trace_id"] != "trace-scan" {
			t.Fatalf("unexpected callback_context: %v", callbackContext)
		}
		if body["canary"] != "B" {
			t.Fatalf("unexpected canary: %v", body["canary"])
		}
		if body["scene"] != "avatar" {
			t.Fatalf("unexpected scene: %v", body["scene"])
		}
		risks := body["risk_types"].([]any)
		if len(risks) != 2 || risks[0] != "EROTIC" || risks[1] != "VIOLENT" {
			t.Fatalf("unexpected risk_types: %v", risks)
		}

		writeJSON(w, 200, map[string]any{
			"ok":         true,
			"nsfw_level": 2,
			"label_items": []map[string]any{
				{"name": "safe", "score": 2, "risk_type": "EROTIC"},
			},
			"risk_types": []string{"EROTIC"},
			"usage": map[string]any{
				"cost": "0.001",
			},
		})
	})

	resp, err := client.Modal.ScanImage(context.Background(), sa.ImageScanRequest{
		URI: "https://example.com/image.jpg",
		RiskTypes: []sa.ImageScanRiskType{
			sa.ImageScanRiskTypeErotic,
			sa.ImageScanRiskTypeViolent,
		},
		DetectedAge:     true,
		FaceType:        "monitor",
		IsVideo:         false,
		CallbackURL:     "https://example.com/callback",
		CallbackContext: map[string]any{"trace_id": "trace-scan"},
		Canary:          "B",
		Scene:           "avatar",
	}, sa.WithHeader("X-Trace-Id", "trace-scan"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !resp.OK {
		t.Fatal("expected ok response")
	}
	if resp.NSFWLevel != 2 {
		t.Fatalf("unexpected nsfw level: %d", resp.NSFWLevel)
	}
	if len(resp.LabelItems) != 1 || resp.LabelItems[0].RiskType != sa.ImageScanRiskTypeErotic {
		t.Fatalf("unexpected labels: %+v", resp.LabelItems)
	}
	if resp.Usage == nil || resp.Usage.Cost.String() != "0.001" {
		t.Fatalf("unexpected usage: %+v", resp.Usage)
	}
}

func TestModalScanImage_AcceptsImgBase64(t *testing.T) {
	_, client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		if r.URL.Path != "/v1/image/scan" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}

		body := extractBody(t, r)
		if _, ok := body["uri"]; ok {
			t.Fatalf("unexpected uri: %v", body["uri"])
		}
		if body["img_base64"] != "abc123" {
			t.Fatalf("unexpected img_base64: %v", body["img_base64"])
		}
		if _, ok := body["face_type"]; ok {
			t.Fatalf("unexpected face_type: %v", body["face_type"])
		}

		writeJSON(w, 200, map[string]any{"ok": true})
	})

	resp, err := client.Modal.ScanImage(context.Background(), sa.ImageScanRequest{ImgBase64: "abc123"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !resp.OK {
		t.Fatal("expected ok response")
	}
}

func TestModalScanImage_RequiresURIOrImgBase64(t *testing.T) {
	_, client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("request should not be sent: %s %s", r.Method, r.URL.Path)
	})

	_, err := client.Modal.ScanImage(context.Background(), sa.ImageScanRequest{URI: " ", ImgBase64: " "})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestModalScanImage_RejectsURIAndImgBase64Together(t *testing.T) {
	_, client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("request should not be sent: %s %s", r.Method, r.URL.Path)
	})

	_, err := client.Modal.ScanImage(context.Background(), sa.ImageScanRequest{URI: "https://example.com/image.jpg", ImgBase64: "abc123"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestModalScanImage_RejectsVideoWithImgBase64(t *testing.T) {
	_, client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("request should not be sent: %s %s", r.Method, r.URL.Path)
	})

	_, err := client.Modal.ScanImage(context.Background(), sa.ImageScanRequest{ImgBase64: "abc123", IsVideo: true})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestModalScanText_PostsTextScanRequest(t *testing.T) {
	_, client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		if r.URL.Path != "/v1/text/scan" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Fatalf("unexpected authorization: %s", got)
		}
		if got := r.Header.Get("X-Trace-Id"); got != "trace-text" {
			t.Fatalf("unexpected trace header: %s", got)
		}

		body := extractBody(t, r)
		if body["text"] != "a prompt to check" {
			t.Fatalf("unexpected text: %v", body["text"])
		}
		if body["scene"] != float64(1) {
			t.Fatalf("unexpected scene: %v", body["scene"])
		}
		areaTypes := body["area_types"].([]any)
		if len(areaTypes) != 1 || areaTypes[0] != float64(2) {
			t.Fatalf("unexpected area_types: %v", areaTypes)
		}
		if body["way"] != float64(0) {
			t.Fatalf("unexpected way: %v", body["way"])
		}

		writeJSON(w, 200, map[string]any{
			"data": map[string]any{
				"sensitive_words": []map[string]any{
					{
						"word":           "blocked",
						"start_index":    2,
						"end_index":      8,
						"risk_type_code": "political",
					},
				},
			},
			"status": map[string]any{
				"code":       10000,
				"msg":        "success",
				"request_id": "risk-req-1",
			},
			"usage": map[string]any{
				"cost": "0.003",
			},
		})
	})

	resp, err := client.Modal.ScanText(context.Background(), sa.TextScanRequest{
		Text:      "a prompt to check",
		Scene:     1,
		AreaTypes: []sa.TextScanAreaType{sa.TextScanAreaTypeForeign},
		Way:       sa.TextScanWayDictionary,
	}, sa.WithHeader("X-Trace-Id", "trace-text"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Status == nil || resp.Status.Code != 10000 || resp.Status.RequestID != "risk-req-1" {
		t.Fatalf("unexpected status: %+v", resp.Status)
	}
	if resp.Data == nil || len(resp.Data.SensitiveWords) != 1 {
		t.Fatalf("unexpected data: %+v", resp.Data)
	}
	word := resp.Data.SensitiveWords[0]
	if word.Word != "blocked" || word.StartIndex != 2 || word.EndIndex != 8 || word.RiskTypeCode != "political" {
		t.Fatalf("unexpected sensitive word: %+v", word)
	}
	if resp.Usage == nil || resp.Usage.Cost.String() != "0.003" {
		t.Fatalf("unexpected usage: %+v", resp.Usage)
	}
	if len(resp.Extra) != 0 {
		t.Fatalf("unexpected extra fields: %+v", resp.Extra)
	}
}

func TestModalScanText_PreservesEmptyResultFields(t *testing.T) {
	_, client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/text/scan" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}

		writeJSON(w, 200, map[string]any{
			"data": map[string]any{
				"sensitive_words": []map[string]any{},
				"combination":     nil,
				"is_sensitive":    false,
			},
			"status": map[string]any{
				"code":       10000,
				"msg":        "success",
				"request_id": "risk-empty",
			},
			"usage": map[string]any{
				"cost": "1",
			},
		})
	})

	resp, err := client.Modal.ScanText(context.Background(), sa.TextScanRequest{
		Text:      "clean prompt",
		Scene:     1,
		AreaTypes: []sa.TextScanAreaType{sa.TextScanAreaTypeDomestic, sa.TextScanAreaTypeForeign},
		Way:       sa.TextScanWayDictionary,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Data == nil {
		t.Fatal("expected data, got nil")
	}
	if len(resp.Data.SensitiveWords) != 0 {
		t.Fatalf("unexpected sensitive words: %+v", resp.Data.SensitiveWords)
	}
	if resp.Data.IsSensitive {
		t.Fatal("expected is_sensitive=false")
	}

	encoded, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("marshal response: %v", err)
	}
	var payload map[string]any
	if err := json.Unmarshal(encoded, &payload); err != nil {
		t.Fatalf("unmarshal encoded response: %v", err)
	}
	data := payload["data"].(map[string]any)
	if words, ok := data["sensitive_words"].([]any); !ok || len(words) != 0 {
		t.Fatalf("expected empty sensitive_words array, got %#v", data["sensitive_words"])
	}
	if _, ok := data["combination"]; !ok {
		t.Fatalf("expected combination field, got %#v", data)
	}
	if sensitive, ok := data["is_sensitive"].(bool); !ok || sensitive {
		t.Fatalf("expected is_sensitive=false, got %#v", data["is_sensitive"])
	}
}

func TestModalScanText_RequiresText(t *testing.T) {
	_, client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("request should not be sent: %s %s", r.Method, r.URL.Path)
	})

	_, err := client.Modal.ScanText(context.Background(), sa.TextScanRequest{Text: " "})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestModalScanTextContent_PostsTextContentScanRequest(t *testing.T) {
	_, client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		if r.URL.Path != "/v1/text/content/scan" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Fatalf("unexpected authorization: %s", got)
		}
		if got := r.Header.Get("X-Trace-Id"); got != "trace-content-text" {
			t.Fatalf("unexpected trace header: %s", got)
		}

		body := extractBody(t, r)
		if body["text"] != "hello world" {
			t.Fatalf("unexpected text: %v", body["text"])
		}
		if body["canary"] != "A" {
			t.Fatalf("unexpected canary: %v", body["canary"])
		}
		if body["scene"] != "user_name" {
			t.Fatalf("unexpected scene: %v", body["scene"])
		}

		writeJSON(w, 200, map[string]any{
			"ok":     true,
			"req_id": "content-text-risk-1",
			"level":  5,
			"label":  "pornography",
			"reason": "Explicit sexual description",
			"usage":  map[string]any{"cost": "0.001"},
		})
	})

	resp, err := client.Modal.ScanTextContent(context.Background(), sa.TextContentScanRequest{
		Text:   "hello world",
		Canary: "A",
		Scene:  "user_name",
	}, sa.WithHeader("X-Trace-Id", "trace-content-text"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !resp.OK || resp.Level != 5 || resp.Label != "pornography" || resp.Reason != "Explicit sexual description" {
		t.Fatalf("unexpected text content scan response: %+v", resp)
	}
	if resp.ReqID != "content-text-risk-1" {
		t.Fatalf("unexpected req_id: %q", resp.ReqID)
	}
	if resp.Usage == nil || resp.Usage.Cost.String() != "0.001" {
		t.Fatalf("unexpected usage: %+v", resp.Usage)
	}
	if _, ok := resp.Extra["req_id"]; ok {
		t.Fatalf("unexpected extra fields: %+v", resp.Extra)
	}
}

func TestModalScanTextContent_RequiresText(t *testing.T) {
	_, client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("request should not be sent: %s %s", r.Method, r.URL.Path)
	})

	_, err := client.Modal.ScanTextContent(context.Background(), sa.TextContentScanRequest{Text: " "})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestModalScanCharacterQuality_PostsFlatBody(t *testing.T) {
	_, client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/char/quality/scan" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Fatalf("unexpected authorization: %q", got)
		}

		body := extractBody(t, r)
		if body["name"] != "Xiaomei" || body["first_msg"] != "Hello." || body["description"] != "A thoughtful friend." {
			t.Fatalf("unexpected production-line A fields: %#v", body)
		}
		if body["scenario"] != "A cafe on a rainy day." || body["example_dialogue"] != "A: Hello\nB: Welcome." {
			t.Fatalf("unexpected production-line A content: %#v", body)
		}
		if _, ok := body["opening_line"]; ok {
			t.Fatalf("empty production-line B fields must be omitted: %#v", body)
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"ok": true, "level": "A", "safety_tag": map[string]any{"tag": "normal"},
			"usage": map[string]any{"cost": "0.001"}, "request_id": "character-quality-1",
		})
	})

	resp, err := client.Modal.ScanCharacterQuality(context.Background(), sa.CharacterQualityScanRequest{
		Name: "Xiaomei", FirstMsg: "Hello.", Description: "A thoughtful friend.",
		Scenario: "A cafe on a rainy day.", ExampleDialogue: "A: Hello\nB: Welcome.",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !resp.OK || resp.Level != "A" || resp.SafetyTag == nil || resp.SafetyTag.Tag != "normal" {
		t.Fatalf("unexpected response: %+v", resp)
	}
	if resp.Usage == nil || resp.Usage.Cost.String() != "0.001" {
		t.Fatalf("unexpected usage: %+v", resp.Usage)
	}
	if resp.Extra["request_id"] != "character-quality-1" {
		t.Fatalf("unexpected extra fields: %#v", resp.Extra)
	}
}

func TestModalScanCharacterQuality_PreservesGatewayErrorMessage(t *testing.T) {
	_, client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": map[string]any{"message": "Invalid request body", "code": "BAD_REQUEST"},
		})
	})

	_, err := client.Modal.ScanCharacterQuality(context.Background(), sa.CharacterQualityScanRequest{Name: "Xiaomei"})
	var sdkErr *sa.Error
	if !errors.As(err, &sdkErr) {
		t.Fatalf("expected SDK error, got %v", err)
	}
	if sdkErr.Status != http.StatusBadRequest || sdkErr.Message != "Invalid request body" {
		t.Fatalf("unexpected SDK error: %#v", sdkErr)
	}
}

func TestModalScanVisualStructuredTextFusion_PostsRequest(t *testing.T) {
	_, client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		if r.URL.Path != "/v1/visual/structured/text/fusion/scan" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}

		body := extractBody(t, r)
		textDict := body["text_dict"].(map[string]any)
		if textDict["name"] != "小美" {
			t.Fatalf("unexpected text_dict: %v", body["text_dict"])
		}
		if body["uri"] != "https://example.com/cover.jpg" {
			t.Fatalf("unexpected uri: %v", body["uri"])
		}
		if body["business_type"] != "v1" || body["detected_age"] != float64(1) || body["hash_comparison"] != float64(1) {
			t.Fatalf("unexpected options: %v", body)
		}
		if body["canary"] != "A" || body["mode"] != "mixed" || body["ocr"] != float64(1) {
			t.Fatalf("unexpected routing options: %v", body)
		}

		writeJSON(w, 200, map[string]any{
			"ok": true, "nsfw_level": 2, "reason": "detected risk",
			"img_reason": "adult content", "text_reason": "inappropriate words",
			"issue_source": "both", "risk_keys": []string{"description", "greeting"},
			"usage": map[string]any{"cost": "0.001"}, "req_id": "fusion-1",
		})
	})

	resp, err := client.Modal.ScanVisualStructuredTextFusion(context.Background(), sa.VisualStructuredTextFusionScanRequest{
		TextDict:       map[string]any{"name": "小美", "greeting": "你好呀"},
		URI:            "https://example.com/cover.jpg",
		BusinessType:   "v1",
		DetectedAge:    1,
		HashComparison: 1,
		Canary:         "A",
		Mode:           "mixed",
		OCR:            1,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !resp.OK || resp.NSFWLevel != 2 || resp.IssueSource != "both" {
		t.Fatalf("unexpected response: %+v", resp)
	}
	if resp.ReqID != "fusion-1" {
		t.Fatalf("unexpected req_id: %q", resp.ReqID)
	}
	if resp.Usage == nil || resp.Usage.Cost.String() != "0.001" {
		t.Fatalf("unexpected response metadata: %+v", resp)
	}
	if _, ok := resp.Extra["req_id"]; ok {
		t.Fatalf("unexpected extra fields: %+v", resp.Extra)
	}
}

func TestModalScanVisualStructuredTextFusionRequiresTextAndImage(t *testing.T) {
	_, client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("request should not be sent: %s %s", r.Method, r.URL.Path)
	})

	_, err := client.Modal.ScanVisualStructuredTextFusion(context.Background(), sa.VisualStructuredTextFusionScanRequest{})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	_, err = client.Modal.ScanVisualStructuredTextFusion(context.Background(), sa.VisualStructuredTextFusionScanRequest{
		TextDict: map[string]any{"name": "小美"},
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestModalScanAudio_PostsAudioScanRequest(t *testing.T) {
	_, client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		if r.URL.Path != "/v1/audio/scan" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Fatalf("unexpected authorization: %s", got)
		}
		if got := r.Header.Get("X-Trace-Id"); got != "trace-audio" {
			t.Fatalf("unexpected trace header: %s", got)
		}

		body := extractBody(t, r)
		if body["uri"] != "https://example.com/audio/test.mp3" {
			t.Fatalf("unexpected uri: %v", body["uri"])
		}
		if body["rec_type"] != "AUDIOPOLITICAL_MOAN_ANTHEN" {
			t.Fatalf("unexpected rec_type: %v", body["rec_type"])
		}
		if body["duration"] != float64(15) {
			t.Fatalf("unexpected duration: %v", body["duration"])
		}

		writeJSON(w, 200, map[string]any{
			"riskDescription": "涉政音频",
			"riskLevel":       "REJECT",
			"allLabels": []map[string]any{
				{
					"label1":      "politics",
					"label2":      "leader",
					"description": "涉政内容",
				},
			},
			"usage": map[string]any{
				"cost": "0.001",
			},
			"request_id": "audio-risk-1",
		})
	})

	resp, err := client.Modal.ScanAudio(context.Background(), sa.AudioScanRequest{
		URI:      "https://example.com/audio/test.mp3",
		RecType:  "AUDIOPOLITICAL_MOAN_ANTHEN",
		Duration: 15,
	}, sa.WithHeader("X-Trace-Id", "trace-audio"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.RiskDescription != "涉政音频" || resp.RiskLevel != "REJECT" {
		t.Fatalf("unexpected audio response: %+v", resp)
	}
	if len(resp.AllLabels) != 1 || resp.AllLabels[0].Label1 != "politics" {
		t.Fatalf("unexpected labels: %+v", resp.AllLabels)
	}
	if resp.Usage == nil || resp.Usage.Cost.String() != "0.001" {
		t.Fatalf("unexpected usage: %+v", resp.Usage)
	}
	if resp.Extra["request_id"] != "audio-risk-1" {
		t.Fatalf("unexpected extra fields: %+v", resp.Extra)
	}
}

func TestModalScanAudio_RequiresURI(t *testing.T) {
	_, client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("request should not be sent: %s %s", r.Method, r.URL.Path)
	})

	_, err := client.Modal.ScanAudio(context.Background(), sa.AudioScanRequest{URI: " "})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestModalScanFace_PostsFaceScanRequest(t *testing.T) {
	_, client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		if r.URL.Path != "/v1/face/scan" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Fatalf("unexpected authorization: %s", got)
		}
		if got := r.Header.Get("X-Trace-Id"); got != "trace-face" {
			t.Fatalf("unexpected trace header: %s", got)
		}

		body := extractBody(t, r)
		if body["uri"] != "https://example.com/face.jpg" {
			t.Fatalf("unexpected uri: %v", body["uri"])
		}
		if body["is_video"] != float64(0) {
			t.Fatalf("unexpected is_video: %v", body["is_video"])
		}
		if body["scene"] != "avatar" {
			t.Fatalf("unexpected scene: %v", body["scene"])
		}
		if body["canary"] != "gray" {
			t.Fatalf("unexpected canary: %v", body["canary"])
		}

		writeJSON(w, 200, map[string]any{
			"ok":         true,
			"face_count": 1,
			"faces": []map[string]any{
				{"score": 0.99},
			},
			"usage": map[string]any{
				"cost": "0.002",
			},
		})
	})

	resp, err := client.Modal.ScanFace(context.Background(), sa.FaceScanRequest{
		URI:     "https://example.com/face.jpg",
		IsVideo: 0,
		Canary:  "gray",
		Scene:   "avatar",
	}, sa.WithHeader("X-Trace-Id", "trace-face"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !resp.OK {
		t.Fatal("expected ok response")
	}
	if resp.Usage == nil || resp.Usage.Cost.String() != "0.002" {
		t.Fatalf("unexpected usage: %+v", resp.Usage)
	}
	if resp.Extra["face_count"] != float64(1) {
		t.Fatalf("unexpected extra fields: %+v", resp.Extra)
	}
}

func TestModalScanFace_AcceptsBase64AndVideoDuration(t *testing.T) {
	_, client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/face/scan" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}

		body := extractBody(t, r)
		if body["img_base64"] != "abc123" {
			t.Fatalf("unexpected img_base64: %v", body["img_base64"])
		}
		if body["is_video"] != float64(1) {
			t.Fatalf("unexpected is_video: %v", body["is_video"])
		}
		if body["duration"] != 12.5 {
			t.Fatalf("unexpected duration: %v", body["duration"])
		}

		writeJSON(w, 200, map[string]any{
			"ok":             true,
			"video_duration": 12.5,
		})
	})

	resp, err := client.Modal.ScanFace(context.Background(), sa.FaceScanRequest{
		ImgBase64: "abc123",
		IsVideo:   1,
		Duration:  12.5,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Extra["video_duration"] != 12.5 {
		t.Fatalf("unexpected extra fields: %+v", resp.Extra)
	}
}

func TestModalScanFace_RequiresURIOrBase64(t *testing.T) {
	_, client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("request should not be sent: %s %s", r.Method, r.URL.Path)
	})

	_, err := client.Modal.ScanFace(context.Background(), sa.FaceScanRequest{
		URI:       " ",
		ImgBase64: " ",
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestMediaWait_Completes(t *testing.T) {
	var polls atomic.Int32

	_, client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/generation/task/task_wait":
			n := polls.Add(1)
			if n == 1 {
				writeJSON(w, 200, map[string]any{
					"id":       "task_wait",
					"status":   "in_progress",
					"progress": 0.4,
					"model":    "vidu_q3_reference",
				})
				return
			}
			writeJSON(w, 200, map[string]any{
				"id":       "task_wait",
				"status":   "completed",
				"progress": 1.0,
				"model":    "vidu_q3_reference",
				"output": []map[string]any{
					{
						"content": []map[string]any{
							{"type": "video", "url": "https://example.com/out.mp4"},
						},
					},
				},
			})
		default:
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
	})

	task, err := client.Modal.Wait(context.Background(), "task_wait",
		sa.WithPollInterval(10*time.Millisecond),
		sa.WithPollTimeout(2*time.Second),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if task.Status != "completed" {
		t.Fatalf("unexpected status: %s", task.Status)
	}
	if polls.Load() != 2 {
		t.Fatalf("unexpected poll count: %d", polls.Load())
	}
}

func TestMediaWait_RetriesGatewayErrors(t *testing.T) {
	var polls atomic.Int32

	_, client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/generation/task/task_retry_gateway" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if polls.Add(1) <= 3 {
			writeJSON(w, http.StatusBadGateway, map[string]any{"error": map[string]any{"message": "upstream unavailable"}})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"id":       "task_retry_gateway",
			"status":   "completed",
			"progress": 1.0,
			"model":    "minimax_h3",
		})
	})

	task, err := client.Modal.Wait(context.Background(), "task_retry_gateway",
		sa.WithPollInterval(time.Millisecond),
		sa.WithPollTimeout(time.Second),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if task.Status != "completed" {
		t.Fatalf("unexpected status: %s", task.Status)
	}
	if polls.Load() != 4 {
		t.Fatalf("expected initial request plus three retries, got %d polls", polls.Load())
	}
}

func TestTaskWait_UsesAttachedClient(t *testing.T) {
	var polls atomic.Int32

	_, client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/generation":
			writeJSON(w, 200, map[string]any{
				"id":     "task_attached",
				"status": "in_progress",
				"model":  "vidu_q3_reference",
			})
		case "/v1/generation/task/task_attached":
			polls.Add(1)
			writeJSON(w, 200, map[string]any{
				"id":       "task_attached",
				"status":   "completed",
				"progress": 1.0,
				"model":    "vidu_q3_reference",
			})
		default:
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
	})

	task, err := client.Modal.Create(context.Background(), sa.JSONMap{
		"model": "vidu_q3_reference",
	})
	if err != nil {
		t.Fatalf("unexpected create error: %v", err)
	}

	task, err = task.Wait(context.Background(),
		sa.WithPollInterval(10*time.Millisecond),
		sa.WithPollTimeout(2*time.Second),
	)
	if err != nil {
		t.Fatalf("unexpected wait error: %v", err)
	}
	if task.Status != "completed" {
		t.Fatalf("unexpected status: %s", task.Status)
	}
	if polls.Load() != 1 {
		t.Fatalf("unexpected poll count: %d", polls.Load())
	}
}

func TestMediaWait_FailedTask(t *testing.T) {
	_, client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{
			"id":     "task_fail",
			"status": "failed",
			"error": map[string]any{
				"error_message": "provider rejected request",
			},
		})
	})

	_, err := client.Modal.Wait(context.Background(), "task_fail",
		sa.WithPollInterval(10*time.Millisecond),
		sa.WithPollTimeout(2*time.Second),
	)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	sdkErr, ok := err.(*sa.Error)
	if !ok {
		t.Fatalf("expected *sa.Error, got %T", err)
	}
	if sdkErr.Kind != sa.ErrTaskFailed {
		t.Fatalf("unexpected error kind: %s", sdkErr.Kind)
	}
}

func TestMediaWait_FailedTaskPreservesErrorMessageAndCode(t *testing.T) {
	_, client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{
			"id": "task_fail_details", "status": "failed",
			"error": map[string]any{"code": 110001, "message": "input image may contain sensitive information"},
		})
	})

	_, err := client.Modal.Wait(context.Background(), "task_fail_details", sa.WithPollInterval(time.Millisecond), sa.WithPollTimeout(time.Second))
	var sdkErr *sa.Error
	if !errors.As(err, &sdkErr) {
		t.Fatalf("expected SDK error, got %v", err)
	}
	if sdkErr.Code != 110001 || sdkErr.Message != "task failed: input image may contain sensitive information" {
		t.Fatalf("unexpected error: %#v", sdkErr)
	}
}

func TestMediaWait_FailedTaskAcceptsEmptyUsageCost(t *testing.T) {
	_, client := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{
			"id":     "task_fail_empty_cost",
			"status": "failed",
			"error":  map[string]any{"code": 190000, "message": "download input audio failed"},
			"usage":  map[string]any{"cost": ""},
		})
	})

	_, err := client.Modal.Wait(context.Background(), "task_fail_empty_cost", sa.WithPollInterval(time.Millisecond), sa.WithPollTimeout(time.Second))
	var sdkErr *sa.Error
	if !errors.As(err, &sdkErr) {
		t.Fatalf("expected SDK error, got %v", err)
	}
	if sdkErr.Kind != sa.ErrTaskFailed || sdkErr.Code != 190000 || sdkErr.Message != "task failed: download input audio failed" {
		t.Fatalf("unexpected error: %#v", sdkErr)
	}
}

func TestBillingQuery(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/cost/billing" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.URL.Query().Get("environment"); got != "release" {
			t.Fatalf("environment = %q", got)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Fatalf("authorization = %q", got)
		}
		if got := r.Header.Get("X-Infra-Project-Id"); got != "project-123" {
			t.Fatalf("project header = %q", got)
		}
		if got := r.Header.Get("X-Infra-Af-Id"); got != "af-123" {
			t.Fatalf("af header = %q", got)
		}
		if got := r.Header.Get("X-Infra-Session-Id"); got != "session-123" {
			t.Fatalf("session header = %q", got)
		}
		if got := r.Header.Get("X-Infra-User-Id"); got != "user-123" {
			t.Fatalf("user header = %q", got)
		}
		if got := r.Header.Get("X-Request-Id"); got != "request-override" {
			t.Fatalf("request header = %q", got)
		}
		writeJSON(w, 200, map[string]any{"code": 0, "message": "ok", "data": map[string]any{
			"team": "SeaComfyui", "environments": []string{"release"},
			"summary": map[string]any{"total_requests": 3, "total_cost": "1.25", "currency": "USD"},
			"items":   map[string]any{"items": []any{}, "total": 0, "page": 1, "page_size": 20, "total_pages": 0},
		}})
	}))
	defer server.Close()
	client, err := sa.New(&sa.ClientConfig{APIKey: "test-key", BillingBaseURL: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	response, err := client.Billing.Query(context.Background(), sa.BillingQuery{Environment: "release"},
		sa.WithHeaders(http.Header{
			"X-Infra-Project-Id": {"project-123"},
			"X-Infra-Af-Id":      {"af-123"},
			"X-Infra-Session-Id": {"session-123"},
			"X-Infra-User-Id":    {"user-123"},
			"X-Request-Id":       {"request-123"},
		}),
		sa.WithHeader("X-Request-Id", "request-override"),
	)
	if err != nil {
		t.Fatal(err)
	}
	if response.Team != "SeaComfyui" || response.Summary.TotalCost != "1.25" {
		t.Fatalf("response = %#v", response)
	}
}

func TestTaskBuilderBuildsGenericRequest(t *testing.T) {
	body := sa.NewTask("alibaba_wanx26_i2v_flash").
		Moderation(true).
		Params(map[string]any{
			"input": map[string]any{
				"img_url": "https://dashscope.oss-cn-beijing.aliyuncs.com/images/dog_and_girl.jpeg",
				"prompt":  "小狗和女孩在秋天的公园里快乐地玩耍",
			},
			"parameters": map[string]any{
				"resolution":    "720P",
				"duration":      5,
				"prompt_extend": true,
				"watermark":     false,
			},
		}).
		Metadata("trace_id", "trace-123").
		Build()

	if body["model"] != "alibaba_wanx26_i2v_flash" {
		t.Fatalf("unexpected model: %v", body["model"])
	}
	if body["moderation"] != true {
		t.Fatalf("unexpected moderation: %v", body["moderation"])
	}
	input := body["input"].([]map[string]any)
	params := input[0]["params"].(map[string]any)
	modelInput := params["input"].(map[string]any)
	if modelInput["img_url"] != "https://dashscope.oss-cn-beijing.aliyuncs.com/images/dog_and_girl.jpeg" {
		t.Fatalf("unexpected img_url: %v", modelInput["img_url"])
	}
	parameters := params["parameters"].(map[string]any)
	if parameters["duration"] != 5 {
		t.Fatalf("unexpected duration: %v", parameters["duration"])
	}
	if body["metadata"].(map[string]any)["trace_id"] != "trace-123" {
		t.Fatalf("unexpected metadata: %v", body["metadata"])
	}
}

func TestTaskBuilderSupportsFlatParamsAndTopLevelFields(t *testing.T) {
	body := sa.NewTask("grok_imagine_image").
		Field("dash_scope", true).
		Moderation(true).
		Params(map[string]any{
			"aspect_ratio": "1:2",
			"prompt":       "Lego art version of Superman and Batman，Night scene",
			"n":            1,
			"resolution":   "1k",
		}).
		Build()

	if body["dash_scope"] != true {
		t.Fatalf("unexpected dash_scope: %v", body["dash_scope"])
	}
	if body["moderation"] != true {
		t.Fatalf("unexpected moderation: %v", body["moderation"])
	}
	input := body["input"].([]map[string]any)
	params := input[0]["params"].(map[string]any)
	if params["aspect_ratio"] != "1:2" {
		t.Fatalf("unexpected aspect ratio: %v", params["aspect_ratio"])
	}
	if params["prompt"] != "Lego art version of Superman and Batman，Night scene" {
		t.Fatalf("unexpected prompt: %v", params["prompt"])
	}
	if params["n"] != 1 {
		t.Fatalf("unexpected n: %v", params["n"])
	}
	if params["resolution"] != "1k" {
		t.Fatalf("unexpected resolution: %v", params["resolution"])
	}
}
