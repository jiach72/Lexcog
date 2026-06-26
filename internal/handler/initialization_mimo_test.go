package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/utils"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMimoNonChatChecksDoNotUseChatEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)
	utils.ResetSSRFWhitelistForTest()
	utils.SetSSRFWhitelistFromRaw("127.0.0.1")
	t.Cleanup(utils.ResetSSRFWhitelistForTest)

	var requestedPaths []string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestedPaths = append(requestedPaths, r.URL.Path)
		if r.URL.Path != "/chat/completions" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id":"chatcmpl-test",
			"object":"chat.completion",
			"choices":[{"index":0,"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}]
		}`))
	}))
	t.Cleanup(upstream.Close)

	handler := &InitializationHandler{}
	payload := ModelTestRequest{
		Source:    string(types.ModelSourceRemote),
		ModelName: "mimo-v2.5",
		BaseURL:   upstream.URL,
		APIKey:    "test-key",
		Provider:  "mimo",
		Dimension: 1536,
	}

	embeddingResp := postModelTestRequest(t, handler.TestEmbeddingModel, "/embedding/test", payload)
	assert.Equal(t, http.StatusOK, embeddingResp.Code)
	assert.False(t, boolAt(t, embeddingResp.Body.Bytes(), "data.available"))
	assert.Equal(t, float64(0), numberAt(t, embeddingResp.Body.Bytes(), "data.dimension"))
	assert.Contains(t, stringAt(t, embeddingResp.Body.Bytes(), "data.message"), "未接入可用于生产处理的Embedding接口")

	rerankResp := postModelTestRequest(t, handler.CheckRerankModel, "/rerank/check", payload)
	assert.Equal(t, http.StatusOK, rerankResp.Code)
	assert.False(t, boolAt(t, rerankResp.Body.Bytes(), "data.available"))
	assert.Contains(t, stringAt(t, rerankResp.Body.Bytes(), "data.message"), "未接入可用于生产处理的Rerank接口")

	asrResp := postModelTestRequest(t, handler.CheckASRModel, "/asr/check", payload)
	assert.Equal(t, http.StatusOK, asrResp.Code)
	assert.False(t, boolAt(t, asrResp.Body.Bytes(), "data.available"))
	assert.Contains(t, stringAt(t, asrResp.Body.Bytes(), "data.message"), "未接入可用于生产处理的ASR接口")

	assert.Empty(t, requestedPaths)
}

func postModelTestRequest(
	t *testing.T,
	fn func(*gin.Context),
	path string,
	payload ModelTestRequest,
) *httptest.ResponseRecorder {
	t.Helper()

	body, err := json.Marshal(payload)
	require.NoError(t, err)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(context.WithValue(req.Context(), types.TenantInfoContextKey, &types.Tenant{ID: 1}))
	c.Request = req

	fn(c)
	return w
}

func responseAt(t *testing.T, body []byte, path ...string) any {
	t.Helper()

	var data map[string]any
	require.NoError(t, json.Unmarshal(body, &data))

	var cur any = data
	for _, segment := range path {
		obj, ok := cur.(map[string]any)
		require.Truef(t, ok, "response segment %q is not an object in %s", segment, string(body))
		cur, ok = obj[segment]
		require.Truef(t, ok, "missing response segment %q in %s", segment, string(body))
	}
	return cur
}

func boolAt(t *testing.T, body []byte, dotted string) bool {
	t.Helper()

	v, ok := responseAt(t, body, splitDotted(dotted)...).(bool)
	require.Truef(t, ok, "value at %s is not bool in %s", dotted, string(body))
	return v
}

func numberAt(t *testing.T, body []byte, dotted string) float64 {
	t.Helper()

	v, ok := responseAt(t, body, splitDotted(dotted)...).(float64)
	require.Truef(t, ok, "value at %s is not number in %s", dotted, string(body))
	return v
}

func stringAt(t *testing.T, body []byte, dotted string) string {
	t.Helper()

	v, ok := responseAt(t, body, splitDotted(dotted)...).(string)
	require.Truef(t, ok, "value at %s is not string in %s", dotted, string(body))
	return v
}

func splitDotted(path string) []string {
	var parts []string
	start := 0
	for i := range path {
		if path[i] == '.' {
			parts = append(parts, path[start:i])
			start = i + 1
		}
	}
	return append(parts, path[start:])
}
