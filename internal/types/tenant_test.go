package types

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRetrieverEngineMappingIncludesTencentVectorDBHybridCapabilities(t *testing.T) {
	mapping := GetRetrieverEngineMapping()

	assert.Contains(t, mapping["tencent_vectordb"], RetrieverEngineParams{
		RetrieverType:       KeywordsRetrieverType,
		RetrieverEngineType: TencentVectorDBRetrieverEngineType,
	})
	assert.Contains(t, mapping["tencent_vectordb"], RetrieverEngineParams{
		RetrieverType:       VectorRetrieverType,
		RetrieverEngineType: TencentVectorDBRetrieverEngineType,
	})
}

func TestNormalizeRetrieveDriversAcceptsPyMilvusAlias(t *testing.T) {
	assert.Equal(t, []string{"milvus"}, NormalizeRetrieveDrivers("pymilvus"))
	assert.Equal(t, []string{"milvus"}, NormalizeRetrieveDrivers(" pymilvus, milvus "))
}

func TestNormalizeRetrieveDriversUsesPlatformDefault(t *testing.T) {
	assert.Equal(t, []string{"milvus"}, NormalizeRetrieveDrivers(""))
	assert.Equal(t, []string{"milvus"}, NormalizeRetrieveDrivers("   "))
}

func TestDefaultRetrieverEnginesAcceptsPyMilvusAlias(t *testing.T) {
	t.Setenv("RETRIEVE_DRIVER", "pymilvus")

	engines := GetDefaultRetrieverEngines()

	assert.Contains(t, engines, RetrieverEngineParams{
		RetrieverType:       VectorRetrieverType,
		RetrieverEngineType: MilvusRetrieverEngineType,
	})
	assert.Contains(t, engines, RetrieverEngineParams{
		RetrieverType:       KeywordsRetrieverType,
		RetrieverEngineType: MilvusRetrieverEngineType,
	})
}
