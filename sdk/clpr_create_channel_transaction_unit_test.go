//go:build all || unit

package hiero

// SPDX-License-Identifier: Apache-2.0

import (
	"testing"

	"github.com/hiero-ledger/hiero-sdk-go/v2/proto/sdk"
	"github.com/hiero-ledger/hiero-sdk-go/v2/proto/services"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
)

func clprReadyCreateChannel(t *testing.T) *ClprCreateChannelTransaction {
	t.Helper()
	tx := NewClprCreateChannelTransaction().
		SetChannelID(clprHex(t, clprVectorChannelID)).
		SetSalt(clprHex(t, clprVectorSalt)).
		SetVerifierContract(ContractID{Shard: 1, Realm: 2, Contract: 345}).
		SetPeerVerifier([]byte{0xff}).
		SetConfigProofBytes([]byte{255, 0, 7}).
		SetEndpointManifestProofBytes([]byte{128, 0, 9, 255})
	clprOffline(t, tx.Transaction)
	return tx
}

// clprWireBody fills the transaction header of a hand-built CLPR body.
func clprWireBody(body *services.TransactionBody) *services.TransactionBody {
	body.TransactionID = TransactionIDGenerate(AccountID{Account: 5006})._ToProtobuf()
	body.NodeAccountID = AccountID{Account: 3}._ToProtobuf()
	body.TransactionFee = uint64(NewHbar(1).AsTinybar())
	body.TransactionValidDuration = &services.Duration{Seconds: 120}
	return body
}

// clprUnsignedBytes serializes a body in the legacy body-bytes form, which decodes unfrozen.
func clprUnsignedBytes(t *testing.T, body *services.TransactionBody) []byte {
	t.Helper()
	bodyBytes, err := proto.Marshal(clprWireBody(body))
	require.NoError(t, err)
	list, err := proto.Marshal(&sdk.TransactionList{TransactionList: []*services.Transaction{{BodyBytes: bodyBytes}}}) // nolint
	require.NoError(t, err)
	return list
}

func clprSignedTransactionBytes(t *testing.T, body *services.TransactionBody) []byte {
	t.Helper()
	bodyBytes, err := proto.Marshal(clprWireBody(body))
	require.NoError(t, err)
	signed, err := proto.Marshal(&services.SignedTransaction{BodyBytes: bodyBytes, SigMap: &services.SignatureMap{}})
	require.NoError(t, err)
	return signed
}

// clprFrozenBytes serializes a body as signed-transaction bytes, which decode frozen.
func clprFrozenBytes(t *testing.T, body *services.TransactionBody) []byte {
	t.Helper()
	signed := clprSignedTransactionBytes(t, body)
	list, err := proto.Marshal(&sdk.TransactionList{TransactionList: []*services.Transaction{{SignedTransactionBytes: signed}}})
	require.NoError(t, err)
	return list
}

// clprAssertSignedRoundTrip freezes tx, signs it with both vector keys through the generic helpers and
// checks that the decoded bytes keep every node signature unchanged.
func clprAssertSignedRoundTrip(t *testing.T, tx TransactionInterface) TransactionInterface {
	t.Helper()
	_, err := TransactionFreezeWith(tx, nil)
	require.NoError(t, err)
	for _, vector := range clprIdentityVectors {
		_, err = TransactionSign(tx, vector.key(t))
		require.NoError(t, err)
	}
	txBytes, err := TransactionToBytes(tx)
	require.NoError(t, err)

	decoded, err := TransactionFromBytes(txBytes)
	require.NoError(t, err)

	// Count sig pairs on the wire rather than through GetSignatures.
	signedTransactions := decoded.getBaseTransaction().signedTransactions
	require.Equal(t, 2, signedTransactions._Length())
	for i := 0; i < signedTransactions._Length(); i++ {
		assert.Len(t, signedTransactions._Get(i).(*services.SignedTransaction).GetSigMap().GetSigPair(), 2)
	}
	for _, vector := range clprIdentityVectors {
		assert.True(t, vector.key(t).PublicKey().VerifyTransaction(decoded))
	}

	roundTrip, err := TransactionToBytes(decoded)
	require.NoError(t, err)
	assert.Equal(t, txBytes, roundTrip)
	return decoded
}

// clprAssertFrozenRejected decodes body as frozen bytes and checks execution fails locally on field.
func clprAssertFrozenRejected(t *testing.T, body *services.TransactionBody, field string) {
	t.Helper()
	frozen, err := TransactionFromBytes(clprFrozenBytes(t, body))
	require.NoError(t, err)

	client, err := _NewMockClient()
	require.NoError(t, err)
	client.SetLedgerID(*NewLedgerIDTestnet())

	_, err = TransactionExecute(frozen, client)
	assert.ErrorIs(t, err, errClprFieldNotSet)
	assert.ErrorContains(t, err, "'"+field+"'")
}

func TestUnitClprCreateChannelTransactionSignedRoundTrip(t *testing.T) {
	t.Parallel()

	payer := clprIdentityVectors[1].key(t)
	tx := clprReadyCreateChannel(t)
	_, err := tx.Freeze()
	require.NoError(t, err)
	tx.Sign(payer)

	txBytes, err := tx.ToBytes()
	require.NoError(t, err)

	decoded, err := TransactionFromBytes(txBytes)
	require.NoError(t, err)
	result := decoded.(ClprCreateChannelTransaction)

	assert.True(t, result.IsFrozen())
	assert.Equal(t, clprHex(t, clprVectorChannelID), result.GetChannelID())
	assert.Equal(t, clprHex(t, clprVectorSalt), result.GetSalt())
	assert.Equal(t, "1.2.345", result.GetVerifierContract().String())
	assert.Equal(t, []byte{0xff}, result.GetPeerVerifier())
	assert.Equal(t, []byte{255, 0, 7}, result.GetConfigProofBytes())
	assert.Equal(t, []byte{128, 0, 9, 255}, result.GetEndpointManifestProofBytes())

	roundTrip, err := result.ToBytes()
	require.NoError(t, err)
	assert.Equal(t, txBytes, roundTrip)

	signatures, err := result.GetSignatures()
	require.NoError(t, err)
	assert.Len(t, signatures, 2)
}

func TestUnitClprCreateChannelTransactionWireBody(t *testing.T) {
	t.Parallel()

	body := clprReadyCreateChannel(t).build().GetClprCreateChannel()

	assert.Equal(t, clprHex(t, clprVectorChannelID), body.GetChannelId())
	assert.Equal(t, clprHex(t, clprVectorSalt), body.GetSalt())
	assert.Equal(t, int64(345), body.GetVerifierContract().GetContractNum())
	assert.Equal(t, []byte{0xff}, body.GetPeerVerifier())
	assert.Equal(t, []byte{255, 0, 7}, body.GetConfigProofBytes())
	assert.Equal(t, []byte{128, 0, 9, 255}, body.GetEndpointManifestProofBytes())
}

func TestUnitClprCreateChannelTransactionRequiredFields(t *testing.T) {
	t.Parallel()

	tx := NewClprCreateChannelTransaction()
	clprOffline(t, tx.Transaction)
	_, err := tx.Freeze()
	assert.ErrorIs(t, err, errClprFieldNotSet)
	assert.ErrorContains(t, err, "ClprCreateChannelTransaction: 'channelID'")

	tx.SetChannelID(clprBytes(32, 1))
	_, err = tx.Freeze()
	assert.ErrorIs(t, err, errClprFieldNotSet)
	assert.ErrorContains(t, err, "ClprCreateChannelTransaction: 'salt'")

	tx.SetSalt(clprBytes(32, 2))
	_, err = tx.Freeze()
	assert.ErrorIs(t, err, errClprFieldNotSet)
	assert.ErrorContains(t, err, "ClprCreateChannelTransaction: 'verifierContract'")

	tx.SetVerifierContract(ContractID{Contract: 345})
	_, err = tx.Freeze()
	assert.ErrorIs(t, err, errClprConfigProofEmpty)

	tx.SetConfigProofBytes([]byte{})
	_, err = tx.Freeze()
	assert.ErrorIs(t, err, errClprConfigProofEmpty)

	tx.SetConfigProofBytes([]byte{1})
	_, err = tx.Freeze()
	require.NoError(t, err)
	assert.Empty(t, tx.GetPeerVerifier())
	assert.Empty(t, tx.GetEndpointManifestProofBytes())
}

func TestUnitClprCreateChannelTransactionRejectsBadLengths(t *testing.T) {
	t.Parallel()

	for _, length := range []int{0, 31, 33} {
		tx := clprReadyCreateChannel(t).SetChannelID(clprBytes(length, 1))
		assert.Equal(t, clprHex(t, clprVectorChannelID), tx.GetChannelID())
		_, err := tx.Freeze()
		assert.ErrorContains(t, err, "channelID must be exactly 32 bytes")
		assert.False(t, tx.IsFrozen())

		tx = clprReadyCreateChannel(t).SetSalt(clprBytes(length, 1))
		assert.Equal(t, clprHex(t, clprVectorSalt), tx.GetSalt())
		_, err = tx.Freeze()
		assert.ErrorContains(t, err, "salt must be exactly 32 bytes")
	}

	tx := clprReadyCreateChannel(t).SetSalt(clprBytes(31, 1)).SetSalt(clprBytes(32, 1))
	_, err := tx.Freeze()
	assert.NoError(t, err)
}

func TestUnitClprCreateChannelTransactionCopiesBytes(t *testing.T) {
	t.Parallel()

	channelID := clprBytes(32, 1)
	salt := clprBytes(32, 2)
	peerVerifier := []byte{6, 7}
	configProof := []byte{1, 2}
	manifestProof := []byte{3, 4}
	verifier := ContractID{EvmAddress: clprBytes(20, 5)}
	tx := NewClprCreateChannelTransaction().
		SetChannelID(channelID).
		SetSalt(salt).
		SetPeerVerifier(peerVerifier).
		SetConfigProofBytes(configProof).
		SetEndpointManifestProofBytes(manifestProof).
		SetVerifierContract(verifier)

	for _, bytes := range [][]byte{channelID, salt, peerVerifier, configProof, manifestProof, verifier.EvmAddress,
		tx.GetChannelID(), tx.GetSalt(), tx.GetPeerVerifier(), tx.GetConfigProofBytes(),
		tx.GetEndpointManifestProofBytes(), tx.GetVerifierContract().EvmAddress} {
		for i := range bytes {
			bytes[i] = 0
		}
	}

	assert.Equal(t, clprBytes(32, 1), tx.GetChannelID())
	assert.Equal(t, clprBytes(32, 2), tx.GetSalt())
	assert.Equal(t, []byte{6, 7}, tx.GetPeerVerifier())
	assert.Equal(t, []byte{1, 2}, tx.GetConfigProofBytes())
	assert.Equal(t, []byte{3, 4}, tx.GetEndpointManifestProofBytes())
	assert.Equal(t, clprBytes(20, 5), tx.GetVerifierContract().EvmAddress)
}

func TestUnitClprCreateChannelTransactionFrozenSettersKeepState(t *testing.T) {
	t.Parallel()

	key := clprIdentityVectors[1].key(t)
	tx := clprReadyCreateChannel(t)
	_, err := tx.Freeze()
	require.NoError(t, err)
	tx.Sign(key)
	before, err := tx.ToBytes()
	require.NoError(t, err)

	tx.SetChannelID(clprBytes(32, 8)).
		SetSalt(clprBytes(32, 8)).
		SetVerifierContract(ContractID{Contract: 1}).
		SetPeerVerifier([]byte{9}).
		SetConfigProofBytes([]byte{9}).
		SetEndpointManifestProofBytes([]byte{9})

	assert.Equal(t, clprHex(t, clprVectorChannelID), tx.GetChannelID())
	assert.Equal(t, clprHex(t, clprVectorSalt), tx.GetSalt())
	assert.Equal(t, "1.2.345", tx.GetVerifierContract().String())
	assert.Equal(t, []byte{0xff}, tx.GetPeerVerifier())
	assert.Equal(t, []byte{255, 0, 7}, tx.GetConfigProofBytes())
	after, err := tx.ToBytes()
	require.NoError(t, err)
	assert.Equal(t, before, after)
}

func TestUnitClprCreateChannelTransactionFrozenBytesRejectedBeforeExecute(t *testing.T) {
	t.Parallel()

	clprAssertFrozenRejected(t, &services.TransactionBody{
		Data: &services.TransactionBody_ClprCreateChannel{
			ClprCreateChannel: &services.ClprCreateChannelTransactionBody{
				ChannelId:        clprBytes(32, 1),
				VerifierContract: ContractID{Contract: 345}._ToProtobuf(),
				ConfigProofBytes: []byte{1},
			},
		},
	}, "salt")
}

func TestUnitClprCreateChannelTransactionCannotSchedule(t *testing.T) {
	t.Parallel()

	_, err := clprReadyCreateChannel(t).Schedule()
	assert.EqualError(t, err, "cannot schedule `ClprCreateChannelTransaction`")
}
