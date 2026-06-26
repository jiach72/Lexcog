package chat

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	modelgateway "github.com/Tencent/WeKnora/internal/models/gateway"
	"github.com/sashabaranov/go-openai"
)

const (
	remoteAPIGatewayDefaultConcurrency         int64 = 4
	remoteAPIProviderGatewayDefaultConcurrency int64 = 16
)

var (
	remoteAPIGatewayLimiter         = modelgateway.NewLimiter(remoteAPIGatewayDefaultConcurrency)
	remoteAPIProviderGatewayLimiter = modelgateway.NewLimiter(remoteAPIProviderGatewayDefaultConcurrency)
)

func (c *RemoteAPIChat) withProviderGate(ctx context.Context, fn func() error) error {
	tenantKey := c.gatewayKey(ctx)
	providerKey := c.providerGatewayKey()
	gatewayCtx := modelgateway.WithEventKey(ctx, tenantKey)
	return remoteAPIProviderGatewayLimiter.DoWithOptions(
		modelgateway.WithEventKey(ctx, providerKey),
		providerKey,
		c.providerGatewayLimitOptions(),
		func() error {
			return remoteAPIGatewayLimiter.DoWithOptions(gatewayCtx, tenantKey, c.gatewayLimitOptions(ctx), func() error {
				return modelgateway.DoWithBreaker(gatewayCtx, tenantKey, modelgateway.DefaultBreakerOptions(), func(breakerCtx context.Context) error {
					return modelgateway.DoErrorWithRetry(breakerCtx, modelgateway.Policy{}, func(context.Context) error {
						return fn()
					}, isRetryableLLMError)
				})
			})
		},
	)
}

func (c *RemoteAPIChat) acquireProviderStreamGate(ctx context.Context) (func(), error) {
	providerRelease, err := remoteAPIProviderGatewayLimiter.AcquireWithOptions(
		modelgateway.WithEventKey(ctx, c.providerGatewayKey()),
		c.providerGatewayKey(),
		c.providerGatewayLimitOptions(),
	)
	if err != nil {
		return nil, err
	}
	tenantKey := c.gatewayKey(ctx)
	gatewayCtx := modelgateway.WithEventKey(ctx, tenantKey)
	tenantRelease, err := remoteAPIGatewayLimiter.AcquireWithOptions(gatewayCtx, tenantKey, c.gatewayLimitOptions(ctx))
	if err != nil {
		providerRelease()
		return nil, err
	}
	return func() {
		tenantRelease()
		providerRelease()
	}, nil
}

func (c *RemoteAPIChat) providerGatewayKey() string {
	return modelgateway.ProviderModelKey(c.providerModelKey())
}

func (c *RemoteAPIChat) providerGatewayLimitOptions() modelgateway.LimitOptions {
	return modelgateway.ProviderLimitOptionsFromEnvForKey(c.providerModelKey(), remoteAPIProviderGatewayDefaultConcurrency)
}
func (c *RemoteAPIChat) gatewayKey(ctx context.Context) string {
	return modelgateway.TenantModelKeyFromContext(ctx, c.providerModelKey())
}

func (c *RemoteAPIChat) providerModelKey() string {
	return fmt.Sprintf("%s:%s", c.provider, c.modelName)
}

func (c *RemoteAPIChat) gatewayLimitOptions(ctx context.Context) modelgateway.LimitOptions {
	return modelgateway.ModelLimitOptionsFromContext(ctx, remoteAPIGatewayDefaultConcurrency)
}

func isRetryableLLMError(err error) bool {
	if err == nil {
		return false
	}
	var reqErr *openai.RequestError
	if errors.As(err, &reqErr) {
		return modelgateway.IsRetryableStatusCode(reqErr.HTTPStatusCode)
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "status code: 429") ||
		strings.Contains(msg, "status 429") ||
		strings.Contains(msg, "too many requests") ||
		strings.Contains(msg, "rate limit") ||
		strings.Contains(msg, http.StatusText(http.StatusBadGateway)) ||
		strings.Contains(msg, http.StatusText(http.StatusServiceUnavailable)) ||
		strings.Contains(msg, http.StatusText(http.StatusGatewayTimeout))
}
