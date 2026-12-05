package service

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLegacyModelBillingConfigPreservesScopedDocuments(t *testing.T) {
	config := ModelBillingConfig{Enabled: true, Rules: []ModelBillingRule{
		{Model: "first", Multiplier: 3, GroupIDs: []int64{7}},
		{Model: "second", Multiplier: 2, GroupIDs: []int64{9}},
	}}
	require.NoError(t, json.Unmarshal([]byte(`{"rules":[{"model":"second","multiplier":4},{"model":"first","multiplier":5}]}`), &config))
	require.Equal(t, []int64{9}, config.Rules[0].GroupIDs)
	require.Equal(t, []int64{7}, config.Rules[1].GroupIDs)
	require.True(t, config.Enabled)
	require.NoError(t, validateModelBillingConfig(config))
	encoded, err := json.Marshal(config)
	require.NoError(t, err)
	var roundtrip ModelBillingConfig
	require.NoError(t, json.Unmarshal(encoded, &roundtrip))
	require.Equal(t, config, roundtrip)

	require.Error(t, json.Unmarshal([]byte(`{"rules":[{"model":"new","multiplier":2}]}`), &config))
	require.NoError(t, json.Unmarshal([]byte(`{"rules":[{"model":"second","multiplier":4,"group_ids":[]}]}`), &config))
	require.Empty(t, config.Rules[0].GroupIDs)
}
