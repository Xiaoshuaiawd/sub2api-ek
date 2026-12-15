package service

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStandardOpenAIModelsBodyCanonicalizesGPT63Metadata(t *testing.T) {
	body := []byte(`{"object":"list","data":[{"id":"gpt-6.3-astra","object":"model","created":1704067200,"owned_by":"openai","type":"model","display_name":"gpt-6.3-astra"},{"id":"custom-model","object":"model","display_name":"Custom Model","reasoning_efforts":["low"]}]}`)

	got, err := standardOpenAIModelsBody(body, false)
	require.NoError(t, err)

	var envelope struct {
		Data []map[string]any `json:"data"`
	}
	require.NoError(t, json.Unmarshal(got, &envelope))
	require.Len(t, envelope.Data, 2)

	var gpt63, custom map[string]any
	for _, entry := range envelope.Data {
		switch entry["id"] {
		case "gpt-6.3-astra":
			gpt63 = entry
		case "custom-model":
			custom = entry
		}
	}
	require.NotNil(t, gpt63)
	require.Equal(t, "GPT-6.3 Astra", gpt63["display_name"])
	require.Equal(t, []any{"low", "medium", "high", "xhigh", "max"}, gpt63["reasoning_efforts"])
	require.Equal(t, float64(1704067200), gpt63["created"], "standard list should keep upstream non-metadata fields")

	require.NotNil(t, custom)
	require.Equal(t, "Custom Model", custom["display_name"])
	require.Equal(t, []any{"low"}, custom["reasoning_efforts"])
}

func TestStandardOpenAIModelsBodyManifestCanonicalizesGPT63Metadata(t *testing.T) {
	body := []byte(`{"models":[{"slug":"gpt-6.3-astra","display_name":"gpt-6.3-astra","supported_reasoning_levels":[{"effort":"low"}]}]}`)

	got, err := standardOpenAIModelsBody(body, true)
	require.NoError(t, err)

	var envelope struct {
		Data []map[string]any `json:"data"`
	}
	require.NoError(t, json.Unmarshal(got, &envelope))
	require.Len(t, envelope.Data, 1)
	require.Equal(t, "GPT-6.3 Astra", envelope.Data[0]["display_name"])
	require.Equal(t, []any{"low", "medium", "high", "xhigh", "max"}, envelope.Data[0]["reasoning_efforts"])
	require.NotContains(t, envelope.Data[0], "supported_reasoning_levels")
}

func TestNormalizeCodexModelsManifestMetadataFixesGPT63Reasoning(t *testing.T) {
	body := []byte(`{"models":[{"slug":"gpt-6.3-astra","display_name":"gpt-6.3-astra","default_reasoning_level":"none","supported_reasoning_levels":[{"effort":"none","description":"no reasoning"}]},{"slug":"custom-model","display_name":"custom-model","supported_reasoning_levels":[{"effort":"none"}]},{"slug":"gpt-6.2-astra","display_name":"GPT-6.2-Astra","supported_reasoning_levels":[{"effort":"low"},{"effort":"high"}]}]}`)

	got, changed, err := normalizeCodexModelsManifestMetadata(body)
	require.NoError(t, err)
	require.True(t, changed)

	var envelope struct {
		Models []map[string]any `json:"models"`
	}
	require.NoError(t, json.Unmarshal(got, &envelope))
	require.Len(t, envelope.Models, 3)

	bySlug := make(map[string]map[string]any, len(envelope.Models))
	for _, model := range envelope.Models {
		bySlug[model["slug"].(string)] = model
	}

	gpt63 := bySlug["gpt-6.3-astra"]
	require.NotNil(t, gpt63)
	require.Equal(t, "GPT-6.3 Astra", gpt63["display_name"])
	require.NotEqual(t, "none", gpt63["default_reasoning_level"])
	tiers, ok := gpt63["service_tiers"].([]any)
	require.True(t, ok)
	require.NotEmpty(t, tiers)
	require.Equal(t, "priority", tiers[0].(map[string]any)["id"])
	levels, ok := gpt63["supported_reasoning_levels"].([]any)
	require.True(t, ok)
	require.NotEmpty(t, levels)
	efforts := make([]string, 0, len(levels))
	for _, level := range levels {
		fields, ok := level.(map[string]any)
		require.True(t, ok)
		efforts = append(efforts, fields["effort"].(string))
	}
	require.Contains(t, efforts, "medium")
	require.Contains(t, efforts, "high")
	require.Contains(t, efforts, "max")

	custom := bySlug["custom-model"]
	require.NotNil(t, custom)
	require.Equal(t, "custom-model", custom["display_name"])
	require.Equal(t, []any{map[string]any{"effort": "none"}}, custom["supported_reasoning_levels"])

	gpt62 := bySlug["gpt-6.2-astra"]
	require.NotNil(t, gpt62)
	require.Equal(t, "GPT-6.2 Astra", gpt62["display_name"], "slug-like provider display names normalize to the canonical label")
	require.Equal(t, []any{map[string]any{"effort": "low"}, map[string]any{"effort": "high"}}, gpt62["supported_reasoning_levels"], "explicit provider reasoning levels stay intact")
}
