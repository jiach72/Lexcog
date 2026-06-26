package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewChunkExtractTaskReturnsErrorWhenTaskEnqueuerIsNil(t *testing.T) {
	t.Setenv("NEO4J_ENABLE", "true")

	enqueued, err := NewChunkExtractTask(context.Background(), nil, 1, "chunk-1", "model-1", "kid-1", 1, 0)

	require.Error(t, err)
	require.False(t, enqueued)
}

func TestNewDataTableSummaryTaskReturnsErrorWhenTaskEnqueuerIsNil(t *testing.T) {
	err := NewDataTableSummaryTask(context.Background(), nil, 1, "kid-1", "summary-model", "embedding-model")

	require.Error(t, err)
}
