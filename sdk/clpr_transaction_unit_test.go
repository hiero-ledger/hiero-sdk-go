//go:build all || unit

package hiero

// SPDX-License-Identifier: Apache-2.0

import (
	"testing"

	"github.com/hiero-ledger/hiero-sdk-go/v2/proto/services"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protowire"
)

func TestUnitClprTransactionFromBytesNamesUnsupportedBodies(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name string
		body *services.TransactionBody
	}{
		{"clpr_endpoint_publication", &services.TransactionBody{Data: &services.TransactionBody_ClprEndpointPublication{ClprEndpointPublication: &services.ClprEndpointPublicationTransactionBody{}}}},
		{"clpr_maintenance", &services.TransactionBody{Data: &services.TransactionBody_ClprMaintenance{ClprMaintenance: &services.ClprMaintenanceTransactionBody{}}}},
		{"clprEvictPeerEndpoint", &services.TransactionBody{Data: &services.TransactionBody_ClprEvictPeerEndpoint{ClprEvictPeerEndpoint: &services.ClprEvictPeerEndpointTransactionBody{}}}},
	} {
		_, err := TransactionFromBytes(clprUnsignedBytes(t, tt.body))
		assert.ErrorIs(t, err, errClprBodyUnsupported)
		assert.ErrorContains(t, err, "does not support "+tt.name)
	}
}

func TestUnitClprTransactionFromBytesRejectsLegacyBodies(t *testing.T) {
	t.Parallel()
	checkLegacy := func(body *services.TransactionBody) {
		t.Helper()
		_, err := TransactionFromBytes(clprFrozenBytes(t, body))
		require.ErrorIs(t, err, errClprBodyUnsupported)
		require.ErrorContains(t, err, "two-step CLPR")
		require.ErrorContains(t, err, "HAPI v0.81")
	}
	for _, tag := range []protowire.Number{83, 84, 90} {
		body := &services.TransactionBody{}
		wire := protowire.AppendBytes(protowire.AppendTag(nil, tag, protowire.BytesType), nil)
		body.ProtoReflect().SetUnknown(wire)
		checkLegacy(body)
	}
	connector := &services.ClprCreateConnectorTransactionBody{ChannelId: clprBytes(32, 1)}
	commitment := protowire.AppendBytes(protowire.AppendTag(nil, 1, protowire.BytesType), clprBytes(32, 2))
	connector.ProtoReflect().SetUnknown(commitment)
	body := &services.TransactionBody{Data: &services.TransactionBody_ClprCreateConnector{ClprCreateConnector: connector}}
	checkLegacy(body)
}

func TestUnitClprTransactionFromBytesRejectsLegacyBodyInAtomicBatch(t *testing.T) {
	t.Parallel()
	valid := clprCreateConnectorWire(t, clprIdentityVectors[0], 7)
	legacy := &services.TransactionBody{}
	legacy.ProtoReflect().SetUnknown(protowire.AppendBytes(protowire.AppendTag(nil, 83, protowire.BytesType), nil))
	batch := &services.TransactionBody{Data: &services.TransactionBody_AtomicBatch{
		AtomicBatch: &services.AtomicBatchTransactionBody{Transactions: [][]byte{
			clprSignedTransactionBytes(t, valid),
			clprSignedTransactionBytes(t, legacy),
		}},
	}}
	tx, err := TransactionFromBytes(clprFrozenBytes(t, batch))
	require.ErrorIs(t, err, errClprBodyUnsupported)
	require.ErrorContains(t, err, "index 1")
	require.Nil(t, tx)
}

func TestUnitClprTransactionFromBytesAcceptsUnrelatedUnknownFields(t *testing.T) {
	t.Parallel()
	body := clprCreateConnectorWire(t, clprIdentityVectors[0], 7)
	future := protowire.AppendVarint(protowire.AppendTag(nil, 1200, protowire.VarintType), 1)
	body.ProtoReflect().SetUnknown(future)
	body.GetClprCreateConnector().ProtoReflect().SetUnknown(future)
	tx, err := TransactionFromBytes(clprFrozenBytes(t, body))
	require.NoError(t, err)
	require.IsType(t, ClprCreateConnectorTransaction{}, tx)
}
