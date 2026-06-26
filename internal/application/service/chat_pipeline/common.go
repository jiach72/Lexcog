package chatpipeline

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/Tencent/WeKnora/internal/common"
	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/models/chat"
	"github.com/Tencent/WeKnora/internal/models/gateway"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
)

var regThinkTags = regexp.MustCompile(`(?s)<think>.*?</think>`)

// pipelineInfo logs pipeline info level entries.
func pipelineInfo(ctx context.Context, stage, action string, fields map[string]interface{}) {
	common.PipelineInfo(ctx, stage, action, fields)
}

// pipelineWarn logs pipeline warning level entries.
func pipelineWarn(ctx context.Context, stage, action string, fields map[string]interface{}) {
	common.PipelineWarn(ctx, stage, action, fields)
}

// pipelineError logs pipeline error level entries.
func pipelineError(ctx context.Context, stage, action string, fields map[string]interface{}) {
	common.PipelineError(ctx, stage, action, fields)
}

// prepareChatModel shared logic to prepare chat model and options
// it gets the chat model and sets up the chat options based on the chat manage.
func prepareChatModel(ctx context.Context, modelService interfaces.ModelService,
	chatManage *types.ChatManage,
) (chat.Chat, *chat.ChatOptions, error) {
	return prepareChatModelByID(ctx, modelService, chatManage, chatManage.ChatModelID)
}

func prepareChatModelByID(ctx context.Context, modelService interfaces.ModelService,
	chatManage *types.ChatManage, modelID string,
) (chat.Chat, *chat.ChatOptions, error) {
	chatModel, err := modelService.GetChatModel(ctx, modelID)
	if err != nil {
		logger.Errorf(ctx, "Failed to get chat model: %v", err)
		return nil, nil, err
	}

	return chatModel, prepareChatOptions(chatManage), nil
}

func prepareChatOptions(chatManage *types.ChatManage) *chat.ChatOptions {
	if chatManage == nil {
		return &chat.ChatOptions{}
	}
	return &chat.ChatOptions{
		Temperature:         chatManage.SummaryConfig.Temperature,
		TopP:                chatManage.SummaryConfig.TopP,
		Seed:                chatManage.SummaryConfig.Seed,
		MaxTokens:           chatManage.SummaryConfig.MaxTokens,
		MaxCompletionTokens: chatManage.SummaryConfig.MaxCompletionTokens,
		FrequencyPenalty:    chatManage.SummaryConfig.FrequencyPenalty,
		PresencePenalty:     chatManage.SummaryConfig.PresencePenalty,
		Thinking:            chatManage.SummaryConfig.Thinking,
	}
}

func ChatModelFailoverIDs(chatManage *types.ChatManage) []string {
	if chatManage == nil {
		return nil
	}
	return ChatModelFailoverIDsWithPrimary(chatManage, chatManage.ChatModelID)
}

func ChatModelFailoverIDsWithPrimary(chatManage *types.ChatManage, primaryModelID string) []string {
	ids := make([]string, 0, 1+len(chatManage.ChatModelFallbackIDs))
	ids = append(ids, primaryModelID)
	if chatManage != nil {
		ids = append(ids, chatManage.ChatModelFallbackIDs...)
	}
	return dedupeChatModelIDs(ids)
}

func dedupeChatModelIDs(ids []string) []string {
	out := make([]string, 0, len(ids))
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

type chatFailoverResult struct {
	ModelID string
	Model   chat.Chat
}

func CallChatWithFailover(
	ctx context.Context,
	stage string,
	modelService interfaces.ModelService,
	chatManage *types.ChatManage,
	modelIDs []string,
	messages []chat.Message,
	opt *chat.ChatOptions,
) (*types.ChatResponse, chatFailoverResult, error) {
	return withChatModelFailover(ctx, stage, modelService, chatManage, modelIDs, func(modelID string, model chat.Chat) (*types.ChatResponse, error) {
		return model.Chat(ctx, messages, opt)
	})
}

func StartChatStreamWithFailover(
	ctx context.Context,
	stage string,
	modelService interfaces.ModelService,
	chatManage *types.ChatManage,
	modelIDs []string,
	messages []chat.Message,
	opt *chat.ChatOptions,
) (<-chan types.StreamResponse, chatFailoverResult, error) {
	return withChatModelFailover(ctx, stage, modelService, chatManage, modelIDs, func(modelID string, model chat.Chat) (<-chan types.StreamResponse, error) {
		return model.ChatStream(ctx, messages, opt)
	})
}

func withChatModelFailover[T any](
	ctx context.Context,
	stage string,
	modelService interfaces.ModelService,
	chatManage *types.ChatManage,
	modelIDs []string,
	call func(modelID string, model chat.Chat) (T, error),
) (T, chatFailoverResult, error) {
	var zero T
	candidates := dedupeChatModelIDs(modelIDs)
	if len(candidates) == 0 {
		return zero, chatFailoverResult{}, errors.New("no chat model candidates")
	}
	var lastErr error
	for index, modelID := range candidates {
		chatModel, err := modelService.GetChatModel(ctx, modelID)
		if err != nil {
			lastErr = err
			pipelineWarn(ctx, stage, "fallback_model_load_failed", map[string]interface{}{
				"chat_model":     modelID,
				"fallback_index": index,
				"error":          err.Error(),
			})
			continue
		}
		pipelineInfo(ctx, stage, "model_call", map[string]interface{}{
			"chat_model":     modelID,
			"fallback_index": index,
		})
		result, err := call(modelID, chatModel)
		if err == nil {
			if index > 0 {
				primary := candidates[0]
				if chatManage != nil && chatManage.ChatModelID != "" {
					primary = chatManage.ChatModelID
				}
				pipelineWarn(ctx, stage, "fallback_model_selected", map[string]interface{}{
					"primary_model":  primary,
					"selected_model": modelID,
				})
			}
			if chatManage != nil {
				chatManage.ChatModelID = modelID
			}
			return result, chatFailoverResult{ModelID: modelID, Model: chatModel}, nil
		}
		lastErr = err
		pipelineError(ctx, stage, "model_call", map[string]interface{}{
			"chat_model":     modelID,
			"fallback_index": index,
			"error":          err.Error(),
		})
		if !gateway.IsRetryableGatewayError(err) {
			pipelineWarn(ctx, stage, "fallback_model_skipped_non_retryable", map[string]interface{}{
				"chat_model":     modelID,
				"fallback_index": index,
				"error":          err.Error(),
			})
			return zero, chatFailoverResult{}, err
		}
	}
	return zero, chatFailoverResult{}, lastErr
}

// prepareMessagesWithHistory prepare complete messages including history.
// When SystemPromptOverride is set (e.g. by intent-specific prompt logic),
// it takes precedence over the default SummaryConfig.Prompt.
func prepareMessagesWithHistory(chatManage *types.ChatManage) []chat.Message {
	base := chatManage.SummaryConfig.Prompt
	if chatManage.SystemPromptOverride != "" {
		base = chatManage.SystemPromptOverride
	}
	systemPrompt := types.RenderPromptPlaceholders(base, types.PlaceholderValues{
		"query":    chatManage.Query,
		"language": chatManage.Language,
		"contexts": chatManage.RenderedContexts,
	})

	chatMessages := []chat.Message{
		{Role: "system", Content: systemPrompt},
	}

	chatMessages = AppendHistoryMessages(chatMessages, chatManage.History)

	// Add current user message. Only include images when the chat model supports
	// vision; non-vision models rely on the text description in UserContent.
	userMsg := chat.Message{Role: "user", Content: chatManage.UserContent}
	if chatManage.ChatModelSupportsVision && len(chatManage.Images) > 0 {
		userMsg.Images = chatManage.Images
	}
	chatMessages = append(chatMessages, userMsg)

	return chatMessages
}

// AppendHistoryMessages appends prior Q&A rounds in chronological order.
// History is already filtered and truncated upstream by the load_history plugin.
func AppendHistoryMessages(messages []chat.Message, history []*types.History) []chat.Message {
	for _, history := range history {
		messages = append(messages, chat.Message{Role: "user", Content: history.Query})
		messages = append(messages, chat.Message{Role: "assistant", Content: history.Answer})
	}
	return messages
}

// loadAndProcessHistory fetches recent messages, groups them into Q&A pairs,
// strips <think> tags from assistant answers, sorts by recency, and limits to maxRounds.
// fetchCount controls how many raw messages to fetch (typically maxRounds*2+10).
func loadAndProcessHistory(
	ctx context.Context,
	messageService interfaces.MessageService,
	sessionID string,
	maxRounds int,
	fetchCount int,
) ([]*types.History, error) {
	history, err := messageService.GetRecentMessagesBySession(ctx, sessionID, fetchCount)
	if err != nil {
		return nil, err
	}

	historyMap := make(map[string]*types.History)
	for _, message := range history {
		h, ok := historyMap[message.RequestID]
		if !ok {
			h = &types.History{}
		}
		if message.Role == "user" {
			if message.RenderedContent != "" {
				h.Query = message.RenderedContent
			} else {
				h.Query = message.Content
			}
			h.CreateAt = message.CreatedAt
			if desc := extractImageCaptions(message.Images); desc != "" && message.RenderedContent == "" {
				h.Query += "\n\n[用户上传图片内容]\n" + desc
			}
		} else {
			h.Answer = regThinkTags.ReplaceAllString(message.Content, "")
			h.KnowledgeReferences = message.KnowledgeReferences
		}
		historyMap[message.RequestID] = h
	}

	historyList := make([]*types.History, 0, len(historyMap))
	for _, h := range historyMap {
		if h.Answer != "" && h.Query != "" {
			historyList = append(historyList, h)
		}
	}

	sort.Slice(historyList, func(i, j int) bool {
		return historyList[i].CreateAt.After(historyList[j].CreateAt)
	})

	if len(historyList) > maxRounds {
		historyList = historyList[:maxRounds]
	}

	slices.Reverse(historyList)
	return historyList, nil
}

// extractImageCaptions concatenates non-empty Caption fields from stored
// message images. Used when loading history so that previous turns' image
// descriptions are visible to the model.
func extractImageCaptions(images types.MessageImages) string {
	var parts []string
	for _, img := range images {
		if img.Caption != "" {
			parts = append(parts, img.Caption)
		}
	}
	return strings.Join(parts, "\n")
}

// ---------------------------------------------------------------------------
// Concurrency utilities
// ---------------------------------------------------------------------------

// ParallelTask represents a named unit of concurrent work.
type ParallelTask struct {
	Name string
	Run  func() *PluginError
}

// RunParallel executes tasks concurrently.
// Returns a map of task name → error for tasks that returned non-nil errors.
func RunParallel(tasks ...ParallelTask) map[string]*PluginError {
	errs := make(map[string]*PluginError)
	var mu sync.Mutex
	var wg sync.WaitGroup

	wg.Add(len(tasks))
	for _, task := range tasks {
		go func(t ParallelTask) {
			defer wg.Done()
			if err := t.Run(); err != nil {
				mu.Lock()
				errs[t.Name] = err
				mu.Unlock()
			}
		}(task)
	}
	wg.Wait()
	return errs
}

// ParallelMap applies fn to each element of items concurrently (up to
// maxWorkers goroutines) and returns results in the same order as items.
// If maxWorkers <= 0, concurrency is unbounded (one goroutine per item).
func ParallelMap[T, R any](items []T, maxWorkers int, fn func(int, T) R) []R {
	n := len(items)
	if n == 0 {
		return nil
	}
	results := make([]R, n)

	if maxWorkers <= 0 || maxWorkers > n {
		maxWorkers = n
	}

	var wg sync.WaitGroup
	sem := make(chan struct{}, maxWorkers)

	for i, item := range items {
		wg.Add(1)
		sem <- struct{}{}
		go func(idx int, it T) {
			defer func() { <-sem; wg.Done() }()
			results[idx] = fn(idx, it)
		}(i, item)
	}
	wg.Wait()
	return results
}
