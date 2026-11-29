package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidateChannelOperationsMutation(t *testing.T) {
	revision := int64(4)
	tests := []struct {
		name     string
		mutation ChannelOperationsMutation
		valid    bool
	}{
		{"create upstream", ChannelOperationsMutation{Action: "create_upstream", Revision: &revision, Name: "  Provider A  "}, true},
		{"control characters rejected", ChannelOperationsMutation{Action: "create_upstream", Revision: &revision, Name: "bad\nname"}, false},
		{"replacement requires confirmation", ChannelOperationsMutation{Action: "assign", Revision: &revision, AccountID: 7, UpstreamID: 3, ExpectedUpstreamID: 2}, false},
		{"replacement confirmed", ChannelOperationsMutation{Action: "assign", Revision: &revision, AccountID: 7, UpstreamID: 3, ExpectedUpstreamID: 2, Confirm: true}, true},
		{"detach requires confirmation", ChannelOperationsMutation{Action: "detach", Revision: &revision, AccountID: 7, ExpectedUpstreamID: 2, Confirm: true}, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := ValidateChannelOperationsMutation(&test.mutation)
			if test.valid {
				require.NoError(t, err)
			} else {
				require.ErrorIs(t, err, ErrChannelOperationsValidation)
			}
		})
	}
}
