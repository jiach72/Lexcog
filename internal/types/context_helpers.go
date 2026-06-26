package types

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/hibiken/asynq"
)

// EnvLanguage returns the WEKNORA_LANGUAGE environment variable value, or empty string if unset.
func EnvLanguage() string {
	return strings.TrimSpace(os.Getenv("WEKNORA_LANGUAGE"))
}

// DefaultLanguage returns the configured default language locale.
// It reads the WEKNORA_LANGUAGE environment variable; if unset, falls back to "zh-CN".
func DefaultLanguage() string {
	if lang := EnvLanguage(); lang != "" {
		return lang
	}
	return "zh-CN"
}

// TenantIDFromContext extracts the tenant ID from ctx.
// Returns (0, false) when the key is absent or the value is not uint64.
func TenantIDFromContext(ctx context.Context) (uint64, bool) {
	v, ok := ctx.Value(TenantIDContextKey).(uint64)
	return v, ok
}

// MustTenantIDFromContext extracts the tenant ID from ctx, panicking if missing.
func MustTenantIDFromContext(ctx context.Context) uint64 {
	v, ok := TenantIDFromContext(ctx)
	if !ok {
		panic("types.TenantIDContextKey not set in context")
	}
	return v
}

// TenantInfoFromContext extracts the *Tenant from ctx.
func TenantInfoFromContext(ctx context.Context) (*Tenant, bool) {
	v, ok := ctx.Value(TenantInfoContextKey).(*Tenant)
	return v, ok && v != nil
}

// RequestIDFromContext extracts the request ID string from ctx.
func RequestIDFromContext(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(RequestIDContextKey).(string)
	return v, ok && v != ""
}

// UserIDFromContext extracts the user ID string from ctx.
func UserIDFromContext(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(UserIDContextKey).(string)
	return v, ok && v != ""
}

// AuthMethodFromContext extracts the authentication method recorded by
// middleware. Empty means legacy/unknown and should be treated conservatively
// by high-risk flows.
func AuthMethodFromContext(ctx context.Context) string {
	v, ok := ctx.Value(AuthMethodContextKey).(string)
	if !ok {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(v))
}

// IsAPIKeyAuthFromContext reports whether the request came from tenant API key
// authentication rather than an interactive user session.
func IsAPIKeyAuthFromContext(ctx context.Context) bool {
	return AuthMethodFromContext(ctx) == "api_key"
}

// IsSyntheticUserID reports whether id refers to the synthetic system
// user that the X-API-Key auth path attaches to each tenant
// (User.ID = "system-<tenantID>"). These users have no real human
// behind them and no tenant_members row, so RBAC ownership matching
// against them is never meaningful — service-layer code that records
// "the creator" should skip storing this ID and treat the resource as
// tenant-owned instead.
//
// Kept minimal on purpose: the prefix and "all digits afterwards"
// invariant comes from middleware/auth.go's User construction for the
// API-key branch. If that prefix changes, update both sides.
func IsSyntheticUserID(id string) bool {
	const prefix = "system-"
	if len(id) <= len(prefix) {
		return false
	}
	if id[:len(prefix)] != prefix {
		return false
	}
	for _, r := range id[len(prefix):] {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// TenantRoleFromContext extracts the caller's TenantRole in the currently
// active tenant. Returns TenantRoleViewer when the key is absent so that
// callers fail closed (least privilege) if the auth middleware did not
// populate the role for some reason.
func TenantRoleFromContext(ctx context.Context) TenantRole {
	v, ok := ctx.Value(TenantRoleContextKey).(TenantRole)
	if !ok || !v.IsValid() {
		return TenantRoleViewer
	}
	return v
}

// DepartmentIDsFromContext extracts enterprise department IDs for the
// currently active tenant. Missing or malformed values produce an empty slice.
func DepartmentIDsFromContext(ctx context.Context) []string {
	return stringIDsFromContextValue(ctx.Value(DepartmentIDsContextKey))
}

// ProjectIDsFromContext extracts enterprise project IDs for the currently
// active tenant. Missing or malformed values produce an empty slice.
func ProjectIDsFromContext(ctx context.Context) []string {
	return stringIDsFromContextValue(ctx.Value(ProjectIDsContextKey))
}

// IsSystemAdminFromContext extracts the system admin flag from ctx.
// Returns false (fail-closed) when the key is absent.
func IsSystemAdminFromContext(ctx context.Context) bool {
	v, ok := ctx.Value(SystemAdminContextKey).(bool)
	if !ok {
		return false
	}
	return v
}

// ModelRuntimeEntitlements captures the paid-plan execution controls that the
// model gateway can enforce without importing commercial application services.
type ModelRuntimeEntitlements struct {
	TenantID                      uint64
	PlanCode                      string
	ModelConcurrentRequests       int64
	ModelQueueDepth               int64
	ModelQueuePriority            string
	BatchEmbeddingWorkers         int64
	BatchEmbeddingChunksPerMinute int64
}

// RuntimeEntitlementsFromCapabilities derives gateway-facing entitlements from
// the commercial capability payload already used by Billing and Ops views.
func RuntimeEntitlementsFromCapabilities(
	tenantID uint64,
	caps *LexTenantCapabilities,
) *ModelRuntimeEntitlements {
	if caps == nil {
		return nil
	}
	return &ModelRuntimeEntitlements{
		TenantID:                      tenantID,
		PlanCode:                      caps.PlanCode,
		ModelConcurrentRequests:       caps.ModelConcurrentRequests,
		ModelQueueDepth:               caps.ModelQueueDepth,
		ModelQueuePriority:            caps.ModelQueuePriority,
		BatchEmbeddingWorkers:         caps.BatchEmbeddingWorkers,
		BatchEmbeddingChunksPerMinute: caps.BatchEmbeddingChunksPerMinute,
	}
}

// WithModelRuntimeEntitlements returns a child context carrying paid-plan model
// execution controls. Nil entitlements leave ctx unchanged.
func WithModelRuntimeEntitlements(
	ctx context.Context,
	entitlements *ModelRuntimeEntitlements,
) context.Context {
	if entitlements == nil {
		return ctx
	}
	return context.WithValue(ctx, ModelRuntimeEntitlementsContextKey, entitlements)
}

// ModelRuntimeEntitlementsFromContext extracts request-scoped model execution
// controls. Missing values mean callers should use conservative defaults.
func ModelRuntimeEntitlementsFromContext(ctx context.Context) (*ModelRuntimeEntitlements, bool) {
	v, ok := ctx.Value(ModelRuntimeEntitlementsContextKey).(*ModelRuntimeEntitlements)
	return v, ok && v != nil
}

// TaskMetadata is the subset of asynq worker metadata that service handlers
// need for retry-aware state transitions. Sync/Lite task execution stores this
// in context directly because asynq's own metadata key is intentionally private.
type TaskMetadata struct {
	ID         string
	Queue      string
	RetryCount int
	MaxRetry   int
}

// WithTaskMetadata returns a child context carrying task runner metadata.
func WithTaskMetadata(ctx context.Context, metadata TaskMetadata) context.Context {
	return context.WithValue(ctx, TaskMetadataContextKey, metadata)
}

func taskMetadataFromContext(ctx context.Context) (TaskMetadata, bool) {
	metadata, ok := ctx.Value(TaskMetadataContextKey).(TaskMetadata)
	return metadata, ok
}

// TaskIDFromContext extracts the task id from either native asynq worker
// metadata or the sync/Lite task metadata shim.
func TaskIDFromContext(ctx context.Context) (string, bool) {
	if id, ok := asynq.GetTaskID(ctx); ok {
		return id, true
	}
	if metadata, ok := taskMetadataFromContext(ctx); ok && metadata.ID != "" {
		return metadata.ID, true
	}
	return "", false
}

// TaskRetryCountFromContext extracts the current retry count from either
// native asynq worker metadata or the sync/Lite task metadata shim.
func TaskRetryCountFromContext(ctx context.Context) (int, bool) {
	if n, ok := asynq.GetRetryCount(ctx); ok {
		return n, true
	}
	if metadata, ok := taskMetadataFromContext(ctx); ok {
		return metadata.RetryCount, true
	}
	return 0, false
}

// TaskMaxRetryFromContext extracts the maximum retry budget from either native
// asynq worker metadata or the sync/Lite task metadata shim.
func TaskMaxRetryFromContext(ctx context.Context) (int, bool) {
	if n, ok := asynq.GetMaxRetry(ctx); ok {
		return n, true
	}
	if metadata, ok := taskMetadataFromContext(ctx); ok {
		return metadata.MaxRetry, true
	}
	return 0, false
}

// TaskQueueNameFromContext extracts the task queue from either native asynq
// worker metadata or the sync/Lite task metadata shim.
func TaskQueueNameFromContext(ctx context.Context) (string, bool) {
	if queue, ok := asynq.GetQueueName(ctx); ok {
		return queue, true
	}
	if metadata, ok := taskMetadataFromContext(ctx); ok && metadata.Queue != "" {
		return metadata.Queue, true
	}
	return "", false
}

// IsFinalTaskAttempt reports whether the current task attempt has exhausted
// its retry budget. Missing metadata is treated as non-final so direct unit
// tests and non-task callers do not accidentally take terminal failure paths.
func IsFinalTaskAttempt(ctx context.Context) bool {
	retryCount, ok := TaskRetryCountFromContext(ctx)
	if !ok {
		return false
	}
	maxRetry, ok := TaskMaxRetryFromContext(ctx)
	if !ok {
		return false
	}
	return retryCount >= maxRetry
}

// SessionTenantIDFromContext extracts the session-owner tenant ID from ctx.
// Falls back to TenantIDFromContext when the session key is absent.
func SessionTenantIDFromContext(ctx context.Context) (uint64, bool) {
	v, ok := ctx.Value(SessionTenantIDContextKey).(uint64)
	if ok && v != 0 {
		return v, true
	}
	return TenantIDFromContext(ctx)
}

// LanguageFromContext extracts the language locale string from ctx (e.g. "zh-CN", "en-US").
// Returns ("", false) when the key is absent, empty, or not a string.
func LanguageFromContext(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(LanguageContextKey).(string)
	return v, ok && v != ""
}

// LanguageNameFromContext returns the human-readable language name for use in prompts.
// e.g. "zh-CN" -> "Chinese (Simplified)", "en-US" -> "English", "ko-KR" -> "Korean"
// Falls back to DefaultLanguage() (WEKNORA_LANGUAGE env, then "zh-CN").
func LanguageNameFromContext(ctx context.Context) string {
	lang, ok := LanguageFromContext(ctx)
	if !ok {
		lang = DefaultLanguage()
	}
	return LanguageLocaleName(lang)
}

// LanguageLocaleName maps a locale code to a human-readable language name for LLM prompts.
func LanguageLocaleName(locale string) string {
	switch locale {
	case "zh-CN", "zh", "zh-Hans":
		return "Chinese (Simplified)"
	case "zh-TW", "zh-HK", "zh-Hant":
		return "Chinese (Traditional)"
	case "en-US", "en", "en-GB":
		return "English"
	case "ko-KR", "ko":
		return "Korean"
	case "ja-JP", "ja":
		return "Japanese"
	case "ru-RU", "ru":
		return "Russian"
	case "fr-FR", "fr":
		return "French"
	case "de-DE", "de":
		return "German"
	case "es-ES", "es":
		return "Spanish"
	case "pt-BR", "pt":
		return "Portuguese"
	default:
		// For unknown locales, return the locale itself
		return locale
	}
}

func stringIDsFromContextValue(value any) []string {
	switch v := value.(type) {
	case []string:
		return compactStringIDs(v)
	case []uint64:
		ids := make([]string, 0, len(v))
		for _, id := range v {
			if id != 0 {
				ids = append(ids, strings.TrimSpace(fmt.Sprint(id)))
			}
		}
		return ids
	case string:
		return compactStringIDs([]string{v})
	case uint64:
		if v == 0 {
			return nil
		}
		return []string{fmt.Sprint(v)}
	default:
		return nil
	}
}

func compactStringIDs(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	ids := make([]string, 0, len(values))
	for _, value := range values {
		id := strings.TrimSpace(value)
		if id != "" {
			ids = append(ids, id)
		}
	}
	return ids
}
