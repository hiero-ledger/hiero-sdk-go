//go:build all || unit

package hiero

// SPDX-License-Identifier: Apache-2.0

import (
	"encoding/hex"
	"testing"
	"time"

	"github.com/hiero-ledger/hiero-sdk-go/v2/proto/sdk"
	"github.com/hiero-ledger/hiero-sdk-go/v2/proto/services"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
)

var _ClprServiceAddress = [20]byte{18: 0x01, 19: 0x6e}

const clprVectorChannelID = "000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f"
const clprVectorSalt = "202122232425262728292a2b2c2d2e2f303132333435363738393a3b3c3d3e3f"

// The existing CLPR tests use these public test keys for transaction signatures.
type clprTestVector struct {
	name              string
	parseKey          func(string) (PrivateKey, error)
	privateKey        string
	connectorID       string
	channelCommitment string
}

var clprOwnershipVectors = []clprTestVector{
	{
		name: "ECDSA_SECP256K1", parseKey: PrivateKeyFromStringECDSA,
		privateKey:        "0000000000000000000000000000000000000000000000000000000000000001",
		connectorID:       "532a8331032028874f4d7fa1953636f8b076876c493606f93a86d8880058b4a6",
		channelCommitment: "f476ca287a171dd8aa94165fb27fadee1fc61f051840382aed326e1fd41d41b3",
	},
	{
		name: "ED25519", parseKey: PrivateKeyFromStringEd25519,
		privateKey: "9d61b19deffd5a60ba844af492ec2cc44449c5697b326919703bac031cae7f60",
	},
}

func (vector clprTestVector) key(t *testing.T) PrivateKey {
	t.Helper()
	key, err := vector.parseKey(vector.privateKey)
	require.NoError(t, err)
	return key
}

func clprHex(t *testing.T, value string) []byte {
	t.Helper()
	decoded, err := hex.DecodeString(value)
	require.NoError(t, err)
	return decoded
}

func clprBytes(length int, value byte) []byte {
	bytes := make([]byte, length)
	for i := range bytes {
		bytes[i] = value
	}
	return bytes
}

// clprOffline freezes a transaction for two nodes without a client.
func clprOffline[T TransactionInterface](t *testing.T, tx *Transaction[T]) {
	t.Helper()
	tx.SetNodeAccountIDs([]AccountID{{Account: 3}, {Account: 4}})
	tx.SetTransactionID(TransactionIDGenerate(AccountID{Account: 5006}))
	tx.SetMaxTransactionFee(NewHbar(1))
	tx.SetTransactionValidDuration(120 * time.Second)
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

// clprFrozenBytes serializes a body as signed-transaction bytes, which decode frozen.
func clprFrozenBytes(t *testing.T, body *services.TransactionBody) []byte {
	t.Helper()
	bodyBytes, err := proto.Marshal(clprWireBody(body))
	require.NoError(t, err)
	signed, err := proto.Marshal(&services.SignedTransaction{BodyBytes: bodyBytes, SigMap: &services.SignatureMap{}})
	require.NoError(t, err)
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
	for _, vector := range clprOwnershipVectors {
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
	for _, vector := range clprOwnershipVectors {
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
