//go:build all || unit

package hiero

// SPDX-License-Identifier: Apache-2.0

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnitLedgerIDFromStringEmpty(t *testing.T) {
	t.Parallel()

	id, err := LedgerIDFromString("")
	assert.Error(t, err)
	assert.Nil(t, id)

	mainnet, err := LedgerIDFromString("mainnet")
	require.NoError(t, err)
	assert.True(t, mainnet.IsMainnet())

	custom, err := LedgerIDFromString("ff")
	require.NoError(t, err)
	assert.Equal(t, []byte{0xff}, custom.ToBytes())
}
