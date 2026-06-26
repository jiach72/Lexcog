package gateway

import "testing"

func TestProviderLimitOptionsFromEnv(t *testing.T) {
	t.Setenv("WEKNORA_MODEL_GATEWAY_PROVIDER_CONCURRENCY", "7")
	t.Setenv("WEKNORA_MODEL_GATEWAY_PROVIDER_QUEUE_DEPTH", "33")
	t.Setenv("WEKNORA_MODEL_GATEWAY_PROVIDER_PRIORITY", "platform-high")

	opts := ProviderLimitOptionsFromEnv(16)
	if opts.Concurrency != 7 {
		t.Fatalf("Concurrency = %d, want 7", opts.Concurrency)
	}
	if opts.QueueDepth != 33 {
		t.Fatalf("QueueDepth = %d, want 33", opts.QueueDepth)
	}
	if opts.Priority != "platform-high" {
		t.Fatalf("Priority = %q, want platform-high", opts.Priority)
	}
}

func TestProviderLimitOptionsFromEnvForKeyUsesProviderOverride(t *testing.T) {
	t.Setenv("WEKNORA_MODEL_GATEWAY_PROVIDER_CONCURRENCY", "7")
	t.Setenv("WEKNORA_MODEL_GATEWAY_PROVIDER_QUEUE_DEPTH", "33")
	t.Setenv("WEKNORA_MODEL_GATEWAY_PROVIDER_PRIORITY", "platform-high")
	t.Setenv("WEKNORA_MODEL_GATEWAY_PROVIDER_ZHIPU_CONCURRENCY", "3")
	t.Setenv("WEKNORA_MODEL_GATEWAY_PROVIDER_ZHIPU_QUEUE_DEPTH", "12")
	t.Setenv("WEKNORA_MODEL_GATEWAY_PROVIDER_ZHIPU_PRIORITY", "provider-normal")

	opts := ProviderLimitOptionsFromEnvForKey("zhipu:embedding-3", 16)
	if opts.Concurrency != 3 {
		t.Fatalf("Concurrency = %d, want 3", opts.Concurrency)
	}
	if opts.QueueDepth != 12 {
		t.Fatalf("QueueDepth = %d, want 12", opts.QueueDepth)
	}
	if opts.Priority != "provider-normal" {
		t.Fatalf("Priority = %q, want provider-normal", opts.Priority)
	}
}

func TestProviderLimitOptionsFromEnvForKeyDerivesQueueFromOverriddenConcurrency(t *testing.T) {
	t.Setenv("WEKNORA_MODEL_GATEWAY_PROVIDER_ZHIPU_CONCURRENCY", "3")

	opts := ProviderLimitOptionsFromEnvForKey("zhipu:embedding-3", 16)
	if opts.Concurrency != 3 {
		t.Fatalf("Concurrency = %d, want 3", opts.Concurrency)
	}
	if opts.QueueDepth != 24 {
		t.Fatalf("QueueDepth = %d, want overridden concurrency * 8", opts.QueueDepth)
	}
}

func TestProviderLimitOptionsFromEnvForKeyUsesModelOverride(t *testing.T) {
	t.Setenv("WEKNORA_MODEL_GATEWAY_PROVIDER_CONCURRENCY", "7")
	t.Setenv("WEKNORA_MODEL_GATEWAY_PROVIDER_QUEUE_DEPTH", "33")
	t.Setenv("WEKNORA_MODEL_GATEWAY_PROVIDER_PRIORITY", "platform-high")
	t.Setenv("WEKNORA_MODEL_GATEWAY_PROVIDER_ZHIPU_CONCURRENCY", "3")
	t.Setenv("WEKNORA_MODEL_GATEWAY_PROVIDER_ZHIPU_QUEUE_DEPTH", "12")
	t.Setenv("WEKNORA_MODEL_GATEWAY_PROVIDER_ZHIPU_PRIORITY", "provider-normal")
	t.Setenv("WEKNORA_MODEL_GATEWAY_PROVIDER_ZHIPU_EMBEDDING_3_CONCURRENCY", "2")
	t.Setenv("WEKNORA_MODEL_GATEWAY_PROVIDER_ZHIPU_EMBEDDING_3_QUEUE_DEPTH", "40")
	t.Setenv("WEKNORA_MODEL_GATEWAY_PROVIDER_ZHIPU_EMBEDDING_3_PRIORITY", "embedding-high")

	opts := ProviderLimitOptionsFromEnvForKey("provider:zhipu:embedding-3", 16)
	if opts.Concurrency != 2 {
		t.Fatalf("Concurrency = %d, want 2", opts.Concurrency)
	}
	if opts.QueueDepth != 40 {
		t.Fatalf("QueueDepth = %d, want 40", opts.QueueDepth)
	}
	if opts.Priority != "embedding-high" {
		t.Fatalf("Priority = %q, want embedding-high", opts.Priority)
	}
}

func TestProviderLimitOptionsFromEnvForKeyFallsBackOnInvalidOverride(t *testing.T) {
	t.Setenv("WEKNORA_MODEL_GATEWAY_PROVIDER_CONCURRENCY", "7")
	t.Setenv("WEKNORA_MODEL_GATEWAY_PROVIDER_QUEUE_DEPTH", "33")
	t.Setenv("WEKNORA_MODEL_GATEWAY_PROVIDER_PRIORITY", "platform-high")
	t.Setenv("WEKNORA_MODEL_GATEWAY_PROVIDER_ZHIPU_CONCURRENCY", "nope")

	opts := ProviderLimitOptionsFromEnvForKey("zhipu:embedding-3", 16)
	if opts.Concurrency != 7 {
		t.Fatalf("Concurrency = %d, want global fallback 7", opts.Concurrency)
	}
	if opts.QueueDepth != 33 {
		t.Fatalf("QueueDepth = %d, want 33", opts.QueueDepth)
	}
	if opts.Priority != "platform-high" {
		t.Fatalf("Priority = %q, want platform-high", opts.Priority)
	}
}

func TestProviderModelKey(t *testing.T) {
	if got := ProviderModelKey(" zhipu:glm "); got != "provider:zhipu:glm" {
		t.Fatalf("ProviderModelKey = %q, want provider:zhipu:glm", got)
	}
	if got := ProviderModelKey(""); got != "provider:default" {
		t.Fatalf("ProviderModelKey empty = %q, want provider:default", got)
	}
}
