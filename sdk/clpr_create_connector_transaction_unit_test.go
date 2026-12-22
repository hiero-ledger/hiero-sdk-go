//go:build all || unit

package hiero

// SPDX-License-Identifier: Apache-2.0

import (
	"encoding/hex"
	"math"
	"testing"

	"github.com/hiero-ledger/hiero-sdk-go/v2/proto/sdk"
	"github.com/hiero-ledger/hiero-sdk-go/v2/proto/services"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
)

// clprPayerSignedBytes serializes a body signed by the Ed25519 vector key; ToBytes needs a sigMap.
func clprPayerSignedBytes(t *testing.T, body *services.TransactionBody) []byte {
	t.Helper()
	key := clprIdentityVectors[1].key(t)
	bodyBytes, err := proto.Marshal(clprWireBody(body))
	require.NoError(t, err)
	signed, err := proto.Marshal(&services.SignedTransaction{
		BodyBytes: bodyBytes,
		SigMap: &services.SignatureMap{SigPair: []*services.SignaturePair{{
			PubKeyPrefix: key.PublicKey().BytesRaw(),
			Signature:    &services.SignaturePair_Ed25519{Ed25519: key.Sign(bodyBytes)},
		}}},
	})
	require.NoError(t, err)
	list, err := proto.Marshal(&sdk.TransactionList{TransactionList: []*services.Transaction{{SignedTransactionBytes: signed}}})
	require.NoError(t, err)
	return list
}

func clprConnectorAdminKey(t *testing.T) *KeyList {
	t.Helper()
	return KeyListWithThreshold(1).
		Add(clprIdentityVectors[0].key(t).PublicKey()).
		Add(clprIdentityVectors[1].key(t).PublicKey())
}

func clprReadyCreateConnector(t *testing.T, vector clprIdentityVector) *ClprCreateConnectorTransaction {
	t.Helper()
	tx := NewClprCreateConnectorTransaction().
		SetChannelID(clprHex(t, clprVectorChannelID)).
		SetConnectorID(clprHex(t, vector.connectorID)).
		SetIdentityKey(vector.key(t).PublicKey()).
		SetSalt(clprHex(t, clprVectorSalt)).
		SetConnectorContract(ContractID{Shard: 1, Realm: 2, Contract: 345}).
		SetAdminKey(clprConnectorAdminKey(t))
	clprOffline(t, tx.Transaction)
	return tx
}

func clprCreateConnectorWire(t *testing.T, vector clprIdentityVector, lockedStake uint64) *services.TransactionBody {
	t.Helper()
	return &services.TransactionBody{
		Data: &services.TransactionBody_ClprCreateConnector{
			ClprCreateConnector: &services.ClprCreateConnectorTransactionBody{
				ChannelId:         clprHex(t, clprVectorChannelID),
				ConnectorId:       clprHex(t, vector.connectorID),
				IdentityKey:       vector.key(t).PublicKey()._ToProtoKey(),
				Salt:              clprHex(t, clprVectorSalt),
				ConnectorContract: ContractID{Shard: 1, Realm: 2, Contract: 345}._ToProtobuf(),
				AdminKey:          clprConnectorAdminKey(t)._ToProtoKey(),
				LockedStake:       lockedStake,
			},
		},
	}
}

func TestUnitClprCreateConnectorTransactionWireBody(t *testing.T) {
	t.Parallel()

	for _, vector := range clprIdentityVectors {
		t.Run(vector.name, func(t *testing.T) {
			body := clprReadyCreateConnector(t, vector).SetLockedStake(HbarFromTinybar(7)).build().GetClprCreateConnector()

			assert.Equal(t, clprHex(t, clprVectorChannelID), body.GetChannelId())
			assert.Equal(t, clprHex(t, vector.connectorID), body.GetConnectorId())
			assert.Equal(t, clprHex(t, clprVectorSalt), body.GetSalt())
			assert.Equal(t, vector.key(t).PublicKey()._ToProtoKey().String(), body.GetIdentityKey().String())
			assert.Equal(t, int64(345), body.GetConnectorContract().GetContractNum())
			assert.Equal(t, clprConnectorAdminKey(t)._ToProtoKey().String(), body.GetAdminKey().String())
			assert.Equal(t, uint64(7), body.GetLockedStake())
		})
	}
}

func TestUnitClprCreateConnectorTransactionRejectsMismatchedConnectorID(t *testing.T) {
	t.Parallel()

	ecdsa, ed25519 := clprIdentityVectors[0], clprIdentityVectors[1]

	for _, tx := range []*ClprCreateConnectorTransaction{
		clprReadyCreateConnector(t, ed25519).SetSalt(clprBytes(32, 0)),
		clprReadyCreateConnector(t, ed25519).SetIdentityKey(ecdsa.key(t).PublicKey()),
		clprReadyCreateConnector(t, ed25519).SetConnectorID(clprHex(t, ecdsa.connectorID)),
	} {
		_, err := tx.Freeze()
		assert.ErrorIs(t, err, errClprConnectorIDMismatch)
		assert.ErrorContains(t, err, "ClprCreateConnectorTransaction")
		assert.False(t, tx.IsFrozen())
	}
}

func TestUnitClprCreateConnectorTransactionIdentityKey(t *testing.T) {
	t.Parallel()

	vector := clprIdentityVectors[0]
	tx := clprReadyCreateConnector(t, vector)
	identityKey, ok := tx.GetIdentityKey()
	require.True(t, ok)
	assert.Equal(t, vector.key(t).PublicKey().String(), identityKey.String())

	tx.SetIdentityKey(PublicKey{})
	identityKey, ok = tx.GetIdentityKey()
	require.True(t, ok)
	assert.Equal(t, vector.key(t).PublicKey().String(), identityKey.String())
	_, err := tx.Freeze()
	assert.ErrorIs(t, err, errClprIdentityKeyUnsupported)

	tx.SetIdentityKey(vector.key(t).PublicKey())
	_, err = tx.Freeze()
	assert.NoError(t, err)

	_, ok = NewClprCreateConnectorTransaction().GetIdentityKey()
	assert.False(t, ok)
}

func TestUnitClprCreateConnectorTransactionDecodedIdentityKeyMustBeSingleKey(t *testing.T) {
	t.Parallel()

	client, err := _NewMockClient()
	require.NoError(t, err)
	client.SetLedgerID(*NewLedgerIDTestnet())

	for _, identityKey := range []*services.Key{
		clprConnectorAdminKey(t)._ToProtoKey(),
		ContractID{Contract: 5}._ToProtoKey(),
		{Key: &services.Key_Ed25519{Ed25519: []byte{1, 2, 3}}},
	} {
		wire := clprCreateConnectorWire(t, clprIdentityVectors[1], 0)
		wire.GetClprCreateConnector().IdentityKey = identityKey
		frozen, err := TransactionFromBytes(clprFrozenBytes(t, wire))
		require.NoError(t, err)

		_, ok := frozen.(ClprCreateConnectorTransaction).childTransaction.GetIdentityKey()
		assert.False(t, ok)
		_, err = TransactionExecute(frozen, client)
		assert.ErrorIs(t, err, errClprIdentityKeyUnsupported)
	}
}

func TestUnitClprCreateConnectorTransactionSignedRoundTrip(t *testing.T) {
	t.Parallel()

	for _, vector := range clprIdentityVectors {
		t.Run(vector.name, func(t *testing.T) {
			tx := clprReadyCreateConnector(t, vector).
				SetConnectorContract(ContractID{Shard: 1, Realm: 2, Contract: 345}).
				SetLockedStake(HbarFromTinybar(math.MaxInt64))
			_, err := tx.Freeze()
			require.NoError(t, err)
			tx.Sign(clprIdentityVectors[1].key(t))
			if !vector.ed25519 {
				tx.Sign(vector.key(t))
			}

			txBytes, err := tx.ToBytes()
			require.NoError(t, err)
			decoded, err := TransactionFromBytes(txBytes)
			require.NoError(t, err)
			result := decoded.(ClprCreateConnectorTransaction)

			assert.True(t, result.IsFrozen())
			assert.Equal(t, clprHex(t, clprVectorChannelID), result.GetChannelID())
			assert.Equal(t, clprHex(t, vector.connectorID), result.GetConnectorID())
			assert.Equal(t, clprHex(t, clprVectorSalt), result.GetSalt())
			assert.Equal(t, "1.2.345", result.GetConnectorContract().String())
			assert.Equal(t, uint64(math.MaxInt64), result.GetLockedStakeTinybars())
			identityKey, ok := result.childTransaction.GetIdentityKey()
			require.True(t, ok)
			assert.Equal(t, vector.key(t).PublicKey().String(), identityKey.String())

			adminKey, ok := result.GetAdminKey().(*KeyList)
			require.True(t, ok)
			assert.Equal(t, 1, adminKey.threshold)
			assert.Equal(t, clprConnectorAdminKey(t).String(), adminKey.String())

			roundTrip, err := result.ToBytes()
			require.NoError(t, err)
			assert.Equal(t, txBytes, roundTrip)

			signatures, err := result.GetSignatures()
			require.NoError(t, err)
			assert.Len(t, signatures, 2)
			assert.True(t, vector.key(t).PublicKey().VerifyTransaction(result))
		})
	}
}

func TestUnitClprCreateConnectorTransactionDecodedStakeKeepsUint64Range(t *testing.T) {
	t.Parallel()

	for _, stake := range []uint64{1 << 63, math.MaxUint64} {
		txBytes := clprPayerSignedBytes(t, clprCreateConnectorWire(t, clprIdentityVectors[1], stake))
		decoded, err := TransactionFromBytes(txBytes)
		require.NoError(t, err)
		result := decoded.(ClprCreateConnectorTransaction)

		assert.Equal(t, stake, result.GetLockedStakeTinybars())
		assert.Equal(t, HbarFromTinybar(math.MaxInt64), result.GetLockedStake())

		roundTrip, err := result.ToBytes()
		require.NoError(t, err)
		assert.Equal(t, txBytes, roundTrip)
		assert.True(t, clprIdentityVectors[1].key(t).PublicKey().VerifyTransaction(result))
	}
}

func TestUnitClprCreateConnectorTransactionLockedStake(t *testing.T) {
	t.Parallel()

	vector := clprIdentityVectors[1]
	tx := clprReadyCreateConnector(t, vector)
	assert.Equal(t, uint64(0), tx.GetLockedStakeTinybars())
	assert.Equal(t, uint64(0), tx.buildProtoBody().GetLockedStake())

	tx.SetLockedStake(HbarFromTinybar(7)).SetLockedStake(HbarFromTinybar(-1))
	assert.Equal(t, HbarFromTinybar(7), tx.GetLockedStake())
	_, err := tx.Freeze()
	assert.ErrorIs(t, err, errClprLockedStakeNegative)
	assert.ErrorContains(t, err, "ClprCreateConnectorTransaction")

	tx.SetLockedStake(HbarFromTinybar(math.MaxInt64))
	_, err = tx.Freeze()
	require.NoError(t, err)
	assert.Equal(t, uint64(math.MaxInt64), tx.buildProtoBody().GetLockedStake())
}

func TestUnitClprCreateConnectorTransactionAdminKeyKinds(t *testing.T) {
	t.Parallel()

	ecdsaKey := clprIdentityVectors[0].key(t).PublicKey()
	ed25519Key := clprIdentityVectors[1].key(t).PublicKey()
	evmDelegate, err := DelegatableContractIDFromEvmAddress(1, 2, "0011223344556677889900112233445577889900")
	require.NoError(t, err)

	for _, adminKey := range []Key{
		ed25519Key,
		ecdsaKey,
		clprConnectorAdminKey(t),
		NewKeyList().Add(ed25519Key).Add(ecdsaKey),
		ContractID{Shard: 1, Realm: 2, Contract: 345},
		DelegatableContractID{Shard: 1, Realm: 2, Contract: 346},
		evmDelegate,
		KeyListWithThreshold(1).Add(ed25519Key).Add(evmDelegate),
	} {
		tx := NewClprCreateConnectorTransaction().SetAdminKey(adminKey)
		decoded, err := TransactionFromBytes(clprUnsignedBytes(t, &services.TransactionBody{
			Data: &services.TransactionBody_ClprCreateConnector{ClprCreateConnector: tx.buildProtoBody()},
		}))
		require.NoError(t, err)
		result := decoded.(ClprCreateConnectorTransaction)

		assert.Equal(t, adminKey._ToProtoKey().String(), result.GetAdminKey()._ToProtoKey().String())
		assert.Equal(t, adminKey._ToProtoKey().String(), tx.buildProtoBody().GetAdminKey().String())
	}
}

func TestUnitClprCreateConnectorTransactionCopiesInputs(t *testing.T) {
	t.Parallel()

	adminKey := clprConnectorAdminKey(t)
	contract := ContractID{Shard: 1, Realm: 2, EvmAddress: clprHex(t, "0011223344556677889900112233445577889900")}
	tx := clprReadyCreateConnector(t, clprIdentityVectors[1]).
		SetAdminKey(adminKey).
		SetConnectorContract(contract)

	adminKey.Add(clprIdentityVectors[0].key(t).PublicKey())
	returned := tx.GetAdminKey().(*KeyList)
	returned.Add(clprIdentityVectors[0].key(t).PublicKey())
	for _, bytes := range [][]byte{contract.EvmAddress, tx.GetConnectorContract().EvmAddress,
		tx.GetChannelID(), tx.GetConnectorID(), tx.GetSalt()} {
		for i := range bytes {
			bytes[i] = 0
		}
	}

	assert.Equal(t, clprConnectorAdminKey(t).String(), tx.GetAdminKey().String())
	assert.Equal(t, "0011223344556677889900112233445577889900", hex.EncodeToString(tx.GetConnectorContract().EvmAddress))
	assert.Equal(t, "0011223344556677889900112233445577889900", hex.EncodeToString(tx.buildProtoBody().GetConnectorContract().GetEvmAddress()))
	assert.Equal(t, clprHex(t, clprVectorChannelID), tx.GetChannelID())
	assert.Equal(t, clprHex(t, clprIdentityVectors[1].connectorID), tx.GetConnectorID())
	assert.Equal(t, clprHex(t, clprVectorSalt), tx.GetSalt())
}

func TestUnitClprCreateConnectorTransactionRequiredFields(t *testing.T) {
	t.Parallel()

	vector := clprIdentityVectors[1]
	tx := NewClprCreateConnectorTransaction()
	clprOffline(t, tx.Transaction)

	steps := []struct {
		field string
		set   func()
	}{
		{"'channelID'", func() { tx.SetChannelID(clprHex(t, clprVectorChannelID)) }},
		{"'connectorID'", func() { tx.SetConnectorID(clprHex(t, vector.connectorID)) }},
		{"'salt'", func() { tx.SetSalt(clprHex(t, clprVectorSalt)) }},
		{"'connectorContract'", func() { tx.SetConnectorContract(ContractID{Contract: 345}) }},
		{"'adminKey'", func() { tx.SetAdminKey(clprConnectorAdminKey(t)) }},
		{"'identityKey'", func() { tx.SetIdentityKey(vector.key(t).PublicKey()) }},
	}
	for _, step := range steps {
		_, err := tx.Freeze()
		assert.ErrorIs(t, err, errClprFieldNotSet)
		assert.ErrorContains(t, err, "ClprCreateConnectorTransaction: "+step.field)
		step.set()
	}

	_, err := tx.Freeze()
	assert.NoError(t, err)
}

func TestUnitClprCreateConnectorTransactionRejectsBadIDLength(t *testing.T) {
	t.Parallel()

	for _, length := range []int{0, 31, 33} {
		tx := clprReadyCreateConnector(t, clprIdentityVectors[1])
		salt := tx.GetSalt()

		tx.SetSalt(clprBytes(length, 1))
		assert.Equal(t, salt, tx.GetSalt())
		_, err := tx.Freeze()
		assert.ErrorContains(t, err, "salt must be exactly 32 bytes")

		tx.SetSalt(salt)
		_, err = tx.Freeze()
		assert.NoError(t, err)
	}
}

func TestUnitClprCreateConnectorTransactionFrozenSettersKeepState(t *testing.T) {
	t.Parallel()

	vector := clprIdentityVectors[1]
	tx := clprReadyCreateConnector(t, vector).SetLockedStake(HbarFromTinybar(7))
	_, err := tx.Freeze()
	require.NoError(t, err)
	tx.Sign(vector.key(t))
	before, err := tx.ToBytes()
	require.NoError(t, err)

	tx.SetChannelID(clprBytes(32, 8)).
		SetConnectorID(clprBytes(32, 8)).
		SetSalt(clprBytes(32, 8)).
		SetAdminKey(clprIdentityVectors[0].key(t).PublicKey()).
		SetConnectorContract(ContractID{Contract: 1}).
		SetIdentityKey(clprIdentityVectors[0].key(t).PublicKey()).
		SetLockedStake(HbarFromTinybar(-1))

	assert.Equal(t, clprHex(t, clprVectorChannelID), tx.GetChannelID())
	assert.Equal(t, clprHex(t, vector.connectorID), tx.GetConnectorID())
	assert.Equal(t, clprHex(t, clprVectorSalt), tx.GetSalt())
	assert.Equal(t, clprConnectorAdminKey(t).String(), tx.GetAdminKey().String())
	assert.Equal(t, ContractID{Shard: 1, Realm: 2, Contract: 345}, tx.GetConnectorContract())
	assert.Equal(t, HbarFromTinybar(7), tx.GetLockedStake())
	identityKey, _ := tx.GetIdentityKey()
	assert.Equal(t, vector.key(t).PublicKey().String(), identityKey.String())
	after, err := tx.ToBytes()
	require.NoError(t, err)
	assert.Equal(t, before, after)
}

func TestUnitClprCreateConnectorTransactionFrozenBytesRejectedBeforeExecute(t *testing.T) {
	t.Parallel()

	client, err := _NewMockClient()
	require.NoError(t, err)
	client.SetLedgerID(*NewLedgerIDTestnet())

	for _, tt := range []struct {
		clear func(*services.ClprCreateConnectorTransactionBody)
		err   error
	}{
		{func(body *services.ClprCreateConnectorTransactionBody) { body.IdentityKey = nil }, errClprFieldNotSet},
		{func(body *services.ClprCreateConnectorTransactionBody) { body.Salt = clprBytes(32, 0) }, errClprConnectorIDMismatch},
	} {
		wire := clprCreateConnectorWire(t, clprIdentityVectors[1], 0)
		tt.clear(wire.GetClprCreateConnector())
		frozen, err := TransactionFromBytes(clprFrozenBytes(t, wire))
		require.NoError(t, err)
		assert.True(t, frozen.(ClprCreateConnectorTransaction).IsFrozen())

		_, err = TransactionExecute(frozen, client)
		assert.ErrorIs(t, err, tt.err)
	}
}

func TestUnitClprCreateConnectorTransactionCannotSchedule(t *testing.T) {
	t.Parallel()

	tx := clprReadyCreateConnector(t, clprIdentityVectors[1])
	_, err := tx.Schedule()
	assert.EqualError(t, err, "cannot schedule `ClprCreateConnectorTransaction`")
}

func TestUnitClprCreateConnectorTransactionRejectsInvalidAdminKey(t *testing.T) {
	t.Parallel()

	cycle := NewKeyList()
	cycle.Add(cycle)
	valueCycle := NewKeyList().Add(nil)
	valueCycle.GetKeys()[0] = *valueCycle
	public := clprIdentityVectors[1].key(t).PublicKey()
	for _, tc := range []struct {
		name string
		key  Key
	}{
		{"pointer cycle", cycle},
		{"value cycle", *valueCycle},
		{"empty list", NewKeyList()},
		{"nil", nil},
		{"empty public key", PublicKey{}},
		{"empty private key", PrivateKey{}},
		{"nil private key", (*PrivateKey)(nil)},
		{"nil public key", (*PublicKey)(nil)},
		{"nil list", (*KeyList)(nil)},
		{"nil contract", (*ContractID)(nil)},
		{"nil delegate", (*DelegatableContractID)(nil)},
		{"nil child", NewKeyList().Add(nil)},
		{"nested nil child", KeyListWithThreshold(1).Add(NewKeyList().Add((*PublicKey)(nil)))},
		{"empty child", *NewKeyList().Add(PublicKey{})},
		{"zero threshold", KeyListWithThreshold(0).Add(public)},
		{"nested threshold exceeds count", NewKeyList().Add(*KeyListWithThreshold(2).Add(public))},
		{"negative threshold", NewKeyList().SetThreshold(-2).Add(public)},
		{"empty contract", ContractID{}},
		{"empty delegate", &DelegatableContractID{}},
		{"negative wire number", ContractID{Contract: 1 << 63}},
		{"short EVM address overrides number", &ContractID{Contract: 3, EvmAddress: clprBytes(19, 1)}},
		{"long delegate address", NewKeyList().Add(DelegatableContractID{EvmAddress: clprBytes(21, 1)})},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tx := clprReadyCreateConnector(t, clprIdentityVectors[1])
			adminKey := tx.GetAdminKey()
			tx.SetAdminKey(tc.key)
			require.Equal(t, adminKey.String(), tx.GetAdminKey().String())
			_, err := tx.Freeze()
			require.ErrorIs(t, err, errClprAdminKeyInvalid)

			tx.SetAdminKey(adminKey)
			_, err = tx.Freeze()
			require.NoError(t, err)
		})
	}
}

func TestUnitClprCreateConnectorTransactionDecodedInvalidAdminKey(t *testing.T) {
	t.Parallel()

	client, err := _NewMockClient()
	require.NoError(t, err)
	client.SetLedgerID(*NewLedgerIDTestnet())

	public := clprIdentityVectors[1].key(t).PublicKey()
	for _, tc := range []struct {
		name string
		key  *services.Key
	}{
		{"malformed public key", &services.Key{Key: &services.Key_Ed25519{Ed25519: []byte{1, 2, 3}}}},
		{"empty list", NewKeyList()._ToProtoKey()},
		{"empty nested list", KeyListWithThreshold(1).Add(public).Add(NewKeyList())._ToProtoKey()},
		{"invalid threshold", KeyListWithThreshold(2).Add(public)._ToProtoKey()},
		{"zero contract", ContractID{}._ToProtoKey()},
		{"invalid delegate", &services.Key{Key: &services.Key_DelegatableContractId{DelegatableContractId: ContractID{EvmAddress: clprBytes(19, 1)}._ToProtobuf()}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := clprCreateConnectorWire(t, clprIdentityVectors[1], 7)
			body.GetClprCreateConnector().AdminKey = tc.key
			decoded, err := TransactionFromBytes(clprUnsignedBytes(t, body))
			require.NoError(t, err)
			tx := decoded.(ClprCreateConnectorTransaction)
			_, err = tx.Freeze()
			require.ErrorIs(t, err, errClprAdminKeyInvalid)
			_, err = tx.SetAdminKey(public).Freeze()
			require.NoError(t, err)

			frozen, err := TransactionFromBytes(clprFrozenBytes(t, body))
			require.NoError(t, err)
			_, err = TransactionExecute(frozen, client)
			assert.ErrorIs(t, err, errClprAdminKeyInvalid)
		})
	}
}

func TestUnitClprCreateConnectorTransactionAdminKeyKeepsType(t *testing.T) {
	t.Parallel()

	contract := ContractID{Contract: 5, EvmAddress: clprBytes(20, 1)}
	tx := NewClprCreateConnectorTransaction().SetAdminKey(contract)
	contract.EvmAddress[0] = 9

	got, ok := tx.GetAdminKey().(ContractID)
	require.True(t, ok)
	assert.Equal(t, clprBytes(20, 1), got.EvmAddress)
	got.EvmAddress[0] = 9

	again, ok := tx.GetAdminKey().(ContractID)
	require.True(t, ok)
	assert.Equal(t, clprBytes(20, 1), again.EvmAddress)

	_, ok = NewClprCreateConnectorTransaction().SetAdminKey(clprConnectorAdminKey(t)).GetAdminKey().(*KeyList)
	assert.True(t, ok)
}

func TestUnitClprCreateConnectorTransactionDecodedStakeAboveInt64FailsFreeze(t *testing.T) {
	t.Parallel()

	decoded, err := TransactionFromBytes(clprUnsignedBytes(t, clprCreateConnectorWire(t, clprIdentityVectors[1], 1<<63)))
	require.NoError(t, err)
	result := decoded.(ClprCreateConnectorTransaction)

	_, err = result.Freeze()
	assert.ErrorIs(t, err, errClprLockedStakeTooLarge)
	assert.ErrorContains(t, err, "ClprCreateConnectorTransaction")
}

func TestUnitClprCreateConnectorTransactionAdminKeyRetainsNoPrivateKey(t *testing.T) {
	t.Parallel()

	privateKey := clprIdentityVectors[1].key(t)
	publicKey := privateKey.PublicKey()

	for _, adminKey := range []Key{privateKey, &privateKey} {
		got, ok := NewClprCreateConnectorTransaction().SetAdminKey(adminKey).GetAdminKey().(PublicKey)
		require.True(t, ok)
		assert.Equal(t, publicKey.String(), got.String())
	}

	list, ok := NewClprCreateConnectorTransaction().SetAdminKey(NewKeyList().Add(privateKey)).GetAdminKey().(*KeyList)
	require.True(t, ok)
	_, ok = list.keys[0].(PublicKey)
	assert.True(t, ok)
	assert.Equal(t, NewKeyList().Add(publicKey).String(), list.String())
}

func TestUnitClprCreateConnectorTransactionCopiesIdentityKey(t *testing.T) {
	t.Parallel()

	identityKey := clprIdentityVectors[1].key(t).PublicKey()
	want := identityKey.String()
	tx := NewClprCreateConnectorTransaction().SetIdentityKey(identityKey)

	identityKey.ed25519PublicKey.keyData[0] ^= 0xff
	got, ok := tx.GetIdentityKey()
	require.True(t, ok)
	got.ed25519PublicKey.keyData[1] ^= 0xff

	again, _ := tx.GetIdentityKey()
	assert.Equal(t, want, again.String())
}

func TestUnitClprConnectorCopiesNestedAdminKeys(t *testing.T) {
	t.Parallel()
	contract := ContractID{EvmAddress: clprBytes(20, 1)}
	delegate := &DelegatableContractID{EvmAddress: clprBytes(20, 2)}
	nested := NewKeyList().Add(contract).Add(delegate)
	admin := KeyListWithThreshold(1).Add(nested)
	tx := NewClprCreateConnectorTransaction().SetAdminKey(admin)

	// Mutating the supplied keys and the getter result must leave the signing policy intact.
	contract.EvmAddress[0] = 3
	delegate.EvmAddress[0] = 4
	admin.SetThreshold(2)
	copyOfAdmin := tx.GetAdminKey().(*KeyList)
	copyOfAdmin.SetThreshold(3)
	keys := copyOfAdmin.GetKeys()[0].(*KeyList).GetKeys()
	keys[0].(ContractID).EvmAddress[1] = 5
	keys[1].(*DelegatableContractID).EvmAddress[1] = 6
	keys[0] = nil

	stored := tx.GetAdminKey().(*KeyList)
	assert.Equal(t, 1, stored.GetThreshold())
	storedKeys := stored.GetKeys()[0].(*KeyList).GetKeys()
	assert.Equal(t, clprBytes(20, 1), storedKeys[0].(ContractID).EvmAddress)
	assert.Equal(t, clprBytes(20, 2), storedKeys[1].(*DelegatableContractID).EvmAddress)
}

func TestUnitClprConnectorAllowsSharedAdminSublist(t *testing.T) {
	t.Parallel()
	sublist := NewKeyList().Add(clprIdentityVectors[0].key(t).PublicKey())
	admin := KeyListWithThreshold(1).Add(sublist).Add(sublist)
	tx := NewClprCreateConnectorTransaction().SetAdminKey(admin)
	require.NotNil(t, tx.GetAdminKey())
	assert.Equal(t, admin._ToProtoKey().String(), tx.GetAdminKey()._ToProtoKey().String())
}
