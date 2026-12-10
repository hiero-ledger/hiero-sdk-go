//go:build all || unit

package hiero

// SPDX-License-Identifier: Apache-2.0

import (
	"context"
	"testing"

	"github.com/hiero-ledger/hiero-sdk-go/v2/proto/services"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
)

func clprExecuteCases(t *testing.T) []struct {
	method string
	build  func() TransactionInterface
} {
	key, err := PrivateKeyGenerateEd25519()
	require.NoError(t, err)
	channelID := clprHex(t, clprVectorChannelID)
	salt := clprHex(t, clprVectorSalt)
	connectorID, err := ComputeClprConnectorID(key.PublicKey(), salt)
	require.NoError(t, err)

	return []struct {
		method string
		build  func() TransactionInterface
	}{
		{"createChannel", func() TransactionInterface {
			return NewClprCreateChannelTransaction().SetChannelID(channelID).SetSalt(salt).
				SetVerifierContract(ContractID{Contract: 345}).SetConfigProofBytes([]byte{1}).
				SetEndpointManifestProofBytes([]byte{2}).SetPeerVerifier([]byte{3})
		}},
		{"deleteChannel", func() TransactionInterface {
			return NewClprDeleteChannelTransaction().SetChannelID(channelID)
		}},
		{"createConnector", func() TransactionInterface {
			return NewClprCreateConnectorTransaction().SetChannelID(channelID).SetConnectorID(connectorID).
				SetIdentityKey(key.PublicKey()).SetSalt(salt).SetConnectorContract(ContractID{Contract: 345}).
				SetAdminKey(key.PublicKey())
		}},
		{"deleteConnector", func() TransactionInterface {
			return NewClprDeleteConnectorTransaction().SetChannelID(channelID).SetConnectorID(connectorID).
				SetStakeRecipient(AccountID{Account: 1001})
		}},
		{"submitBundle", func() TransactionInterface {
			return NewClprSubmitBundleTransaction().SetChannelID(channelID).SetBundlePayload([]byte{1})
		}},
		{"updateLedgerConfiguration", func() TransactionInterface {
			return NewClprUpdateLedgerConfigurationTransaction().SetThrottles(clprThrottleLimits())
		}},
	}
}

func clprExecuteOnMock(t *testing.T, tx func(*Client) TransactionInterface) string {
	t.Helper()
	var method string
	handler := func(ctx context.Context, _ *services.Transaction) *services.TransactionResponse {
		method, _ = grpc.Method(ctx)
		return &services.TransactionResponse{NodeTransactionPrecheckCode: services.ResponseCodeEnum_OK}
	}
	client, server := NewMockClientAndServer([][]interface{}{{MockTransactionHandlerFunc(handler)}})
	defer server.Close()

	_, err := TransactionExecute(tx(client), client)
	require.NoError(t, err)
	return method
}

func TestUnitClprTransactionsExecuteThroughClprService(t *testing.T) {
	t.Parallel()

	for _, tt := range clprExecuteCases(t) {
		t.Run(tt.method, func(t *testing.T) {
			method := clprExecuteOnMock(t, func(*Client) TransactionInterface { return tt.build() })
			assert.Equal(t, "/proto.ClprService/"+tt.method, method)

			decodedMethod := clprExecuteOnMock(t, func(client *Client) TransactionInterface {
				tx := tt.build()
				_, err := TransactionFreezeWith(tx, client)
				require.NoError(t, err)
				txBytes, err := TransactionToBytes(tx)
				require.NoError(t, err)
				decoded, err := TransactionFromBytes(txBytes)
				require.NoError(t, err)
				return decoded
			})
			assert.Equal(t, "/proto.ClprService/"+tt.method, decodedMethod)
		})
	}
}
