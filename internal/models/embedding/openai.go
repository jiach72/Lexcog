package embedding

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/models/gateway"
	secutils "github.com/Tencent/WeKnora/internal/utils"
)

const (
	openAIEmbeddingGatewayDefaultConcurrency         int64 = 4
	openAIEmbeddingProviderGatewayDefaultConcurrency int64 = 16
)

var (
	openAIEmbeddingGatewayLimiter         = gateway.NewLimiter(openAIEmbeddingGatewayDefaultConcurrency)
	openAIEmbeddingProviderGatewayLimiter = gateway.NewLimiter(openAIEmbeddingProviderGatewayDefaultConcurrency)
)

// OpenAIEmbedder implements text vectorization functionality using OpenAI API
type OpenAIEmbedder struct {
	apiKey               string
	baseURL              string
	modelName            string
	truncatePromptTokens int
	dimensions           int
	modelID              string
	httpClient           *http.Client
	timeout              time.Duration
	maxRetries           int
	customHeaders        map[string]string
	EmbedderPooler
}

// OpenAIEmbedRequest represents an OpenAI embedding request
type OpenAIEmbedRequest struct {
	Model                string   `json:"model"`
	Input                []string `json:"input"`
	EncodingFormat       string   `json:"encoding_format,omitempty"`
	TruncatePromptTokens int      `json:"truncate_prompt_tokens,omitempty"`
}

// OpenAIEmbedResponse represents an OpenAI embedding response
type OpenAIEmbedResponse struct {
	Data []struct {
		Embedding []float32 `json:"embedding"`
		Index     int       `json:"index"`
	} `json:"data"`
}

// NewOpenAIEmbedder creates a new OpenAI embedder
func NewOpenAIEmbedder(apiKey, baseURL, modelName string,
	truncatePromptTokens int, dimensions int, modelID string, pooler EmbedderPooler,
) (*OpenAIEmbedder, error) {
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}

	if modelName == "" {
		return nil, fmt.Errorf("model name is required")
	}

	if truncatePromptTokens == 0 {
		truncatePromptTokens = 511
	}

	timeout := 60 * time.Second

	// Create HTTP client
	client := &http.Client{
		Timeout: timeout,
	}

	return &OpenAIEmbedder{
		apiKey:               apiKey,
		baseURL:              baseURL,
		modelName:            modelName,
		httpClient:           client,
		truncatePromptTokens: truncatePromptTokens,
		EmbedderPooler:       pooler,
		dimensions:           dimensions,
		modelID:              modelID,
		timeout:              timeout,
		maxRetries:           3, // Maximum retry count
	}, nil
}

// SetCustomHeaders 设置用户自定义 HTTP 请求头（类似 OpenAI Python SDK 的 extra_headers）。
// 保留头（Authorization、Content-Type 等）会在发送时被自动跳过。
func (e *OpenAIEmbedder) SetCustomHeaders(headers map[string]string) {
	e.customHeaders = headers
}

// Embed converts text to vector
func (e *OpenAIEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
	for range 3 {
		embeddings, err := e.BatchEmbed(ctx, []string{text})
		if err != nil {
			return nil, err
		}
		if len(embeddings) > 0 {
			return embeddings[0], nil
		}
	}
	return nil, fmt.Errorf("no embedding returned")
}

func (e *OpenAIEmbedder) doRequestWithRetry(ctx context.Context, jsonData []byte) (*http.Response, error) {
	url := e.baseURL + "/embeddings"
	var resp *http.Response
	tenantKey := e.gatewayKey(ctx)
	providerKey := e.providerGatewayKey()
	gatewayCtx := gateway.WithEventKey(ctx, tenantKey)
	err := openAIEmbeddingProviderGatewayLimiter.DoWithOptions(
		gateway.WithEventKey(ctx, providerKey),
		providerKey,
		e.providerGatewayLimitOptions(),
		func() error {
			return openAIEmbeddingGatewayLimiter.DoWithOptions(gatewayCtx, tenantKey, e.gatewayLimitOptions(ctx), func() error {
				got, callErr := gateway.DoWithRetry(gatewayCtx, gateway.Policy{MaxRetries: e.maxRetries}, func(callCtx context.Context) (*http.Response, error) {
					req, reqErr := http.NewRequestWithContext(callCtx, "POST", url, bytes.NewReader(jsonData))
					if reqErr != nil {
						logger.GetLogger(ctx).Errorf("OpenAIEmbedder failed to create request: %v", reqErr)
						return nil, reqErr
					}
					req.Header.Set("Content-Type", "application/json")
					req.Header.Set("Authorization", "Bearer "+e.apiKey)
					secutils.ApplyCustomHeaders(req, e.customHeaders)
					return e.httpClient.Do(req)
				})
				resp = got
				return callErr
			})
		},
	)
	return resp, err
}

func (e *OpenAIEmbedder) BatchEmbed(ctx context.Context, texts []string) ([][]float32, error) {
	// Create request body
	reqBody := OpenAIEmbedRequest{
		Model:                e.modelName,
		Input:                texts,
		EncodingFormat:       "float",
		TruncatePromptTokens: e.truncatePromptTokens,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		logger.GetLogger(ctx).Errorf("OpenAIEmbedder EmbedBatch marshal request error: %v", err)
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	// Log request details for debugging
	logger.GetLogger(ctx).Debugf("OpenAIEmbedder BatchEmbed: model=%s, input_count=%d, truncate_tokens=%d",
		e.modelName, len(texts), e.truncatePromptTokens)

	// Check for invalid input lengths and log details
	hasInvalidLength := false
	for i, text := range texts {
		textLen := len(text)
		textPreview := text
		if len(textPreview) > 200 {
			textPreview = textPreview[:200] + "..."
		}

		// Log warning if length is outside valid range [1, 8192]
		if textLen == 0 || textLen > 8192 {
			hasInvalidLength = true
			logger.GetLogger(ctx).Errorf("OpenAIEmbedder BatchEmbed input[%d]: INVALID length=%d (must be [1, 8192]), preview=%s",
				i, textLen, textPreview)
		} else {
			logger.GetLogger(ctx).Debugf("OpenAIEmbedder BatchEmbed input[%d]: length=%d, preview=%s",
				i, textLen, textPreview)
		}
	}

	if hasInvalidLength {
		logger.GetLogger(ctx).Errorf("OpenAIEmbedder BatchEmbed: Found invalid input lengths, this will likely cause API error")
	}

	// Send request (passing jsonData instead of constructing http.Request)
	resp, err := e.doRequestWithRetry(ctx, jsonData)
	if err != nil {
		logger.GetLogger(ctx).Errorf("OpenAIEmbedder EmbedBatch send request error: %v", err)
		return nil, fmt.Errorf("send request: %w", err)
	}
	if resp.Body != nil {
		defer resp.Body.Close()
	}

	// Read response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		logger.GetLogger(ctx).Errorf("OpenAIEmbedder EmbedBatch read response error: %v", err)
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		// Log detailed error response from OpenAI API
		bodyStr := string(body)
		if len(bodyStr) > 1000 {
			bodyStr = bodyStr[:1000] + "... (truncated)"
		}
		logger.GetLogger(ctx).Errorf("OpenAIEmbedder EmbedBatch API error: Http Status %s, Response Body: %s", resp.Status, bodyStr)
		return nil, fmt.Errorf("EmbedBatch API error: Http Status %s, Response: %s", resp.Status, bodyStr)
	}

	// Parse response
	var response OpenAIEmbedResponse
	if err := json.Unmarshal(body, &response); err != nil {
		logger.GetLogger(ctx).Errorf("OpenAIEmbedder EmbedBatch unmarshal response error: %v", err)
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}

	// Extract embedding vectors
	embeddings := make([][]float32, 0, len(response.Data))
	for _, data := range response.Data {
		embeddings = append(embeddings, data.Embedding)
	}

	return embeddings, nil
}

// GetModelName returns the model name
func (e *OpenAIEmbedder) GetModelName() string {
	return e.modelName
}

// GetDimensions returns the vector dimensions
func (e *OpenAIEmbedder) GetDimensions() int {
	return e.dimensions
}

// GetModelID returns the model ID
func (e *OpenAIEmbedder) GetModelID() string {
	return e.modelID
}
func (e *OpenAIEmbedder) gatewayKey(ctx context.Context) string {
	return gateway.TenantModelKeyFromContext(ctx, e.providerModelKey())
}

func (e *OpenAIEmbedder) providerGatewayKey() string {
	return gateway.ProviderModelKey(e.providerModelKey())
}

func (e *OpenAIEmbedder) providerModelKey() string {
	model := strings.TrimSpace(e.modelName)
	if model == "" {
		model = "embedding"
	}
	return "openai:" + model
}

func (e *OpenAIEmbedder) gatewayLimitOptions(ctx context.Context) gateway.LimitOptions {
	return gateway.ModelLimitOptionsFromContext(ctx, openAIEmbeddingGatewayDefaultConcurrency)
}

func (e *OpenAIEmbedder) providerGatewayLimitOptions() gateway.LimitOptions {
	return gateway.ProviderLimitOptionsFromEnvForKey(e.providerModelKey(), openAIEmbeddingProviderGatewayDefaultConcurrency)
}
