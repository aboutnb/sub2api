package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidateQQCommunityTransferAmount(t *testing.T) {
	for _, value := range []string{"0", "-1", "1e3", "1.000000001", "1000000", "1000001", "01", "NaN"} {
		require.False(t, validateQQCommunityTransferAmount(value), value)
	}
	for _, value := range []string{"0.00000001", "1", "999999.99999999"} {
		require.True(t, validateQQCommunityTransferAmount(value), value)
	}
}
