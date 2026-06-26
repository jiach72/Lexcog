package types

// ContextKey defines a type for context keys to avoid string collision
type ContextKey string

const (
	// TenantIDContextKey is the context key for tenant ID
	TenantIDContextKey ContextKey = "TenantID"
	// TenantInfoContextKey is the context key for tenant information
	TenantInfoContextKey ContextKey = "TenantInfo"
	// RequestIDContextKey is the context key for request ID
	RequestIDContextKey ContextKey = "RequestID"
	// LoggerContextKey is the context key for logger
	LoggerContextKey ContextKey = "Logger"
	// UserContextKey is the context key for user information
	UserContextKey ContextKey = "User"
	// UserIDContextKey is the context key for user ID
	UserIDContextKey ContextKey = "UserID"
	// AuthMethodContextKey records how the request was authenticated.
	// High-risk human actions such as paid order submission can reject
	// non-interactive API key requests while keeping normal tenant APIs working.
	AuthMethodContextKey ContextKey = "AuthMethod"
	// TenantRoleContextKey is the context key for the caller's TenantRole
	// in the currently active tenant (loaded by the auth middleware from
	// the tenant_members table). See TenantRoleFromContext.
	TenantRoleContextKey ContextKey = "TenantRole"
	// DepartmentIDsContextKey carries the caller's enterprise department IDs
	// in the currently active tenant for enterprise permission policies.
	DepartmentIDsContextKey ContextKey = "DepartmentIDs"
	// ProjectIDsContextKey carries the caller's enterprise project IDs in
	// the currently active tenant for enterprise permission policies.
	ProjectIDsContextKey ContextKey = "ProjectIDs"
	// SessionTenantIDContextKey is the context key for session owner's tenant ID.
	// When set (e.g. in pipeline with shared agent), session/message lookups use this instead of TenantIDContextKey.
	SessionTenantIDContextKey ContextKey = "SessionTenantID"
	// QAQuotaCheckedContextKey marks request paths where a SaaS QA quota
	// check already ran before chat messages were created.
	QAQuotaCheckedContextKey ContextKey = "QAQuotaChecked"
	// ModelRuntimeEntitlementsContextKey carries paid plan runtime limits
	// for model gateway scheduling in request-scoped model calls.
	ModelRuntimeEntitlementsContextKey ContextKey = "ModelRuntimeEntitlements"
	// TaskMetadataContextKey carries task runner metadata for sync/Lite task
	// execution. Redis/asynq workers expose the same values through asynq's
	// private context metadata; helper functions in context_helpers.go merge
	// both sources.
	TaskMetadataContextKey ContextKey = "TaskMetadata"
	// EmbedQueryContextKey is the context key for embedding query text
	EmbedQueryContextKey ContextKey = "EmbedQuery"
	// LanguageContextKey is the context key for user language preference (e.g. "zh-CN", "en-US")
	LanguageContextKey ContextKey = "Language"
	// LangfuseTraceContextKey carries the active Langfuse *Trace across the
	// request lifecycle. Defined here (not inside the langfuse package) so
	// that logger.CloneContext can preserve it without importing langfuse.
	LangfuseTraceContextKey ContextKey = "LangfuseTrace"
	// SystemAdminContextKey is the context key indicating whether the user is a system administrator
	SystemAdminContextKey ContextKey = "SystemAdmin"
)

// String returns the string representation of the context key
func (c ContextKey) String() string {
	return string(c)
}
