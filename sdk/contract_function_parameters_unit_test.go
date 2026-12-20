//go:build all || unit

package hiero

// SPDX-License-Identifier: Apache-2.0

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAddBytes32ArrayRightPadsElements(t *testing.T) {
	t.Parallel()

	full := make([]byte, 32)
	for i := range full {
		full[i] = byte(i + 1)
	}

	params := NewContractFunctionParameters().AddBytes32Array([][]byte{
		[]byte("Hello"),
		full,
		{},
	})

	// A single dynamic argument: a 32 byte offset, then the array length, then one word per element.
	expected := make([]byte, 32*5)
	expected[31] = 0x20 // offset of the array
	expected[63] = 0x03 // array length
	copy(expected[64:], []byte("Hello"))
	copy(expected[96:], full)
	// The last element is empty, so its word stays all zeros.

	require.Equal(t, expected, params._Build(nil))
}
