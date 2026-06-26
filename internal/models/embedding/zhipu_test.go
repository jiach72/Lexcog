package embedding

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestZhipuEmbedderRetries429(t *testing.T) {
	t.Parallel()

	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":{"message":"rate limited"}}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"embedding":[0.1,0.2],"index":0}],"model":"embedding-3"}`))
	}))
	t.Cleanup(server.Close)

	embedder, err := NewZhipuEmbedder("test-key", server.URL, "embedding-3", 0, 2, "emb", NewBatchEmbedder(nil))
	if err != nil {
		t.Fatalf("NewZhipuEmbedder returned error: %v", err)
	}

	got, err := embedder.BatchEmbed(context.Background(), []string{"hello"})
	if err != nil {
		t.Fatalf("BatchEmbed returned error: %v", err)
	}
	if attempts != 2 {
		t.Fatalf("attempts = %d, want 2", attempts)
	}
	if len(got) != 1 || len(got[0]) != 2 {
		t.Fatalf("embedding result = %#v, want one 2-d vector", got)
	}
}
