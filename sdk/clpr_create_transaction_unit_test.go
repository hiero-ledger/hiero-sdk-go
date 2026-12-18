//go:build all || unit

package hiero

// SPDX-License-Identifier: Apache-2.0

import (
	"math"
	"testing"

	"github.com/hiero-ledger/hiero-sdk-go/v2/proto/services"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnitClprCreateChannelSignedRoundTrip(t *testing.T) {
	t.Parallel()
	// This pinned Consensus Node vector is also exercised by JS #4785.
	local := ClprChannelEndpoint{ChainID: "hedera:testnet", Service: _ClprServiceAddress[:],
		Verifier: clprHex(t, "0000000000000000000000000000000000001389")}
	peer := ClprChannelEndpoint{ChainID: "eip155:1", Service: []byte{1, 2, 3},
		Verifier: clprHex(t, "00112233445566778899aabbccddeeff00112233")}
	salt := make([]byte, 32)
	channel, err := ComputeClprChannelID(local, peer, salt)
	require.NoError(t, err)
	reverse, err := ComputeClprChannelID(peer, local, salt)
	require.NoError(t, err)
	assert.Equal(t, clprHex(t, "bb082a20892923291a09d2402beeedc74d1077bf44ba67d4b33cede9495688a2"), channel)
	assert.Equal(t, channel, reverse)

	contract := ContractID{Contract: 345}
	config, manifest := []byte{1, 0, 255}, []byte{2, 0, 255}
	tx := NewClprCreateChannelTransaction().SetChannelID(channel).SetSalt(salt).
		SetVerifierContract(contract).SetPeerVerifier(peer.Verifier).
		SetConfigProofBytes(config).SetEndpointManifestProofBytes(manifest)
	clprOffline(t, tx.Transaction)
	decoded := clprAssertSignedRoundTrip(t, tx).(ClprCreateChannelTransaction)
	assert.Equal(t, channel, decoded.GetChannelID())
	assert.Equal(t, salt, decoded.GetSalt())
	assert.Equal(t, contract, decoded.GetVerifierContract())
	assert.Equal(t, peer.Verifier, decoded.GetPeerVerifier())
	assert.Equal(t, config, decoded.GetConfigProofBytes())
	assert.Equal(t, manifest, decoded.GetEndpointManifestProofBytes())
	decoded.SetSalt(clprBytes(32, 99))
	assert.Equal(t, salt, decoded.GetSalt())
}

func TestUnitClprCreateConnectorSignedRoundTrip(t *testing.T) {
	t.Parallel()
	for _, vector := range clprOwnershipVectors {
		t.Run(vector.name, func(t *testing.T) {
			channel := clprHex(t, clprVectorChannelID)
			salt := clprHex(t, clprVectorSalt)
			key := vector.key(t).PublicKey()
			connector, err := ComputeClprConnectorID(key, salt)
			require.NoError(t, err)

			tx := NewClprCreateConnectorTransaction().SetChannelID(channel).SetConnectorID(connector).
				SetSalt(salt).SetIdentityKey(key).SetConnectorContract(ContractID{Contract: 9}).
				SetAdminKey(key).SetLockedStake(HbarFromTinybar(math.MaxInt64))
			clprOffline(t, tx.Transaction)
			tx.SetConnectorID(clprBytes(32, 1))
			_, err = tx.Freeze()
			require.ErrorIs(t, err, errClprConnectorIDMismatch)
			tx.SetConnectorID(connector)
			tx.SetLockedStake(HbarFromTinybar(-1))
			_, err = tx.Freeze()
			require.ErrorIs(t, err, errClprLockedStakeNegative)
			tx.SetLockedStake(HbarFromTinybar(math.MaxInt64))
			decoded := clprAssertSignedRoundTrip(t, tx).(ClprCreateConnectorTransaction)
			assert.Equal(t, channel, decoded.GetChannelID())
			assert.Equal(t, connector, decoded.GetConnectorID())
			assert.Equal(t, salt, decoded.GetSalt())
			assert.Equal(t, key.String(), decoded.GetIdentityKey().String())
			assert.Equal(t, uint64(math.MaxInt64), decoded.GetLockedStakeTinybars())
			decoded.lockedStake = math.MaxUint64
			require.ErrorContains(t, decoded.validateFrozenExecute(), "lockedStake")
		})
	}
}

func TestUnitClprCreateConnectorKeepsDecodedStake(t *testing.T) {
	t.Parallel()
	tx, err := TransactionFromBytes(clprFrozenBytes(t, &services.TransactionBody{Data: &services.TransactionBody_ClprCreateConnector{
		ClprCreateConnector: &services.ClprCreateConnectorTransactionBody{LockedStake: math.MaxUint64},
	}}))
	require.NoError(t, err)
	decoded := tx.(ClprCreateConnectorTransaction)
	assert.Equal(t, uint64(math.MaxUint64), decoded.GetLockedStakeTinybars())
}

func TestUnitClprCreateFrozenValidation(t *testing.T) {
	t.Parallel()
	clprAssertFrozenRejected(t, &services.TransactionBody{Data: &services.TransactionBody_ClprCreateChannel{
		ClprCreateChannel: &services.ClprCreateChannelTransactionBody{ChannelId: clprBytes(32, 1)},
	}}, "salt")
	clprAssertFrozenRejected(t, &services.TransactionBody{Data: &services.TransactionBody_ClprCreateConnector{
		ClprCreateConnector: &services.ClprCreateConnectorTransactionBody{},
	}}, "channelID")
}

func TestUnitClprSubmitBundleManifestRecoveryRoundTrip(t *testing.T) {
	t.Parallel()
	for _, version := range []uint64{0, math.MaxUint64} {
		tx := NewClprSubmitBundleTransaction().SetChannelID(clprHex(t, clprVectorChannelID))
		_, present := tx.GetExpectedCachedManifestVersion()
		require.False(t, present)
		tx.SetExpectedCachedManifestVersion(version)
		clprOffline(t, tx.Transaction)
		decoded := clprAssertSignedRoundTrip(t, tx).(ClprSubmitBundleTransaction)
		decodedVersion, present := decoded.GetExpectedCachedManifestVersion()
		assert.True(t, present)
		assert.Equal(t, version, decodedVersion)
	}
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

func TestUnitClprConnectorRetainsOnlyPublicKeys(t *testing.T) {
	t.Parallel()
	for _, vector := range clprOwnershipVectors {
		private := vector.key(t)
		public := private.PublicKey()
		tx := NewClprCreateConnectorTransaction().SetAdminKey(private)
		require.IsType(t, PublicKey{}, tx.GetAdminKey())
		admin := KeyListWithThreshold(1).Add(NewKeyList().Add(&private).Add(&public))
		tx.SetAdminKey(admin)
		public = PublicKey{}
		keys := tx.GetAdminKey().(*KeyList).GetKeys()[0].(*KeyList).GetKeys()
		for _, key := range keys {
			require.IsType(t, PublicKey{}, key)
			assert.Equal(t, private.PublicKey().String(), key.String())
		}
	}
}

func TestUnitClprConnectorRejectsNilAdminKeys(t *testing.T) {
	t.Parallel()
	for _, key := range []Key{(*PrivateKey)(nil), (*PublicKey)(nil), (*KeyList)(nil), (*ContractID)(nil), (*DelegatableContractID)(nil), NewKeyList().Add(nil)} {
		tx := NewClprCreateConnectorTransaction().SetAdminKey(key)
		assert.Nil(t, tx.GetAdminKey())
		assert.ErrorIs(t, tx.fieldErrors["adminKey"], errClprAdminKeyInvalid)
	}
}

func TestUnitClprConnectorCopiesEd25519Bytes(t *testing.T) {
	t.Parallel()
	key := clprOwnershipVectors[1].key(t).PublicKey()
	expected := key.String()
	tx := NewClprCreateConnectorTransaction().SetAdminKey(key).SetIdentityKey(key)
	key.BytesRaw()[0] ^= 1
	tx.GetIdentityKey().BytesRaw()[1] ^= 1
	tx.GetAdminKey().(PublicKey).BytesRaw()[2] ^= 1
	assert.Equal(t, expected, tx.GetIdentityKey().String())
	assert.Equal(t, expected, tx.GetAdminKey().String())
}
