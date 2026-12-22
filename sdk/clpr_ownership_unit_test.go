//go:build all || unit

package hiero

// SPDX-License-Identifier: Apache-2.0

import (
	"encoding/hex"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// HIP-1535 identity vectors: the keys from sdk-collaboration-hub proposals/hips/hip-1535.md, as used by
// the JS SDK. Public test keys only. connectorID is keccak256(publicKey || clprVectorSalt).
type clprIdentityVector struct {
	name        string
	ed25519     bool
	privateKey  string
	publicKey   string
	connectorID string
}

const (
	clprTestnetChainID  = "hedera:testnet"
	clprVectorChannelID = "000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f"
	clprVectorSalt      = "202122232425262728292a2b2c2d2e2f303132333435363738393a3b3c3d3e3f"
)

var clprIdentityVectors = []clprIdentityVector{
	{
		name:        mirrorKeySecp256k1,
		privateKey:  "0000000000000000000000000000000000000000000000000000000000000001",
		publicKey:   "79be667ef9dcbbac55a06295ce870b07029bfcdb2dce28d959f2815b16f81798483ada7726a3c4655da4fbfc0e1108a8fd17b448a68554199c47d08ffb10d4b8",
		connectorID: "5f2e725fe2c9b000c5428107086b3218c6e7fbc3b91c02bfa6fdc69de4de704d",
	},
	{
		name:        mirrorKeyEd25519,
		ed25519:     true,
		privateKey:  "9d61b19deffd5a60ba844af492ec2cc44449c5697b326919703bac031cae7f60",
		publicKey:   "d75a980182b10ab7d54bfed3c964073a0ee172f3daa62325af021a68f707511a",
		connectorID: "59b89ed91156beb02a231d98f73bcfef772b982a636a7e18473f35b2c5bc8288",
	},
}

func clprHex(t *testing.T, value string) []byte {
	t.Helper()
	decoded, err := hex.DecodeString(value)
	require.NoError(t, err)
	return decoded
}

func (vector clprIdentityVector) key(t *testing.T) PrivateKey {
	t.Helper()
	if vector.ed25519 {
		key, err := PrivateKeyFromStringEd25519(vector.privateKey)
		require.NoError(t, err)
		return key
	}
	key, err := PrivateKeyFromStringECDSA(vector.privateKey)
	require.NoError(t, err)
	return key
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

func TestUnitClprConnectorIDVectors(t *testing.T) {
	t.Parallel()

	salt := clprHex(t, clprVectorSalt)

	for _, vector := range clprIdentityVectors {
		t.Run(vector.name, func(t *testing.T) {
			publicKey := vector.key(t).PublicKey()

			encoded, err := _ClprEncodePublicKey(publicKey)
			require.NoError(t, err)
			assert.Equal(t, vector.publicKey, hex.EncodeToString(encoded))

			connectorID, err := ComputeClprConnectorID(publicKey, salt)
			require.NoError(t, err)
			assert.Equal(t, vector.connectorID, hex.EncodeToString(connectorID))
			assert.Equal(t, clprHex(t, clprVectorSalt), salt)
		})
	}
}

// Vectors from ClprCreateChannelHandlerTest at hiero-consensus-node bbd86c90, also used by the JS SDK.
func TestUnitClprChannelIDVectors(t *testing.T) {
	t.Parallel()

	type ledger struct {
		chainID           string
		service, verifier []byte
	}
	hiero := ledger{clprTestnetChainID, clprHex(t, "000000000000000000000000000000000000016e"), clprHex(t, "0000000000000000000000000000000000001389")}
	evm := ledger{"eip155:1", []byte{1, 2, 3}, clprHex(t, "00112233445566778899aabbccddeeff00112233")}
	other := ledger{hiero.chainID, hiero.service, []byte{0xff}}

	derive := func(local, peer ledger) string {
		id, err := ComputeClprChannelID(ClprChannelIDParams{
			LocalChainID:  local.chainID,
			LocalService:  local.service,
			LocalVerifier: local.verifier,
			PeerChainID:   peer.chainID,
			PeerService:   peer.service,
			PeerVerifier:  peer.verifier,
			Salt:          make([]byte, 32),
		})
		require.NoError(t, err)
		return hex.EncodeToString(id)
	}

	assert.Equal(t, "bb082a20892923291a09d2402beeedc74d1077bf44ba67d4b33cede9495688a2", derive(hiero, evm))
	assert.Equal(t, "bb082a20892923291a09d2402beeedc74d1077bf44ba67d4b33cede9495688a2", derive(evm, hiero))
	assert.Equal(t, "63c19f9211fb8e9c2d094a1bde7992e39fa80892666b644451fab75be8077710", derive(hiero, other))
	assert.Equal(t, "63c19f9211fb8e9c2d094a1bde7992e39fa80892666b644451fab75be8077710", derive(other, hiero))
}

func TestUnitClprChannelIDRejectsBadInput(t *testing.T) {
	t.Parallel()

	params := ClprChannelIDParams{LocalChainID: clprTestnetChainID, PeerChainID: "eip155:1", Salt: clprBytes(32, 1)}

	for _, length := range []int{0, 31, 33} {
		bad := params
		bad.Salt = clprBytes(length, 1)
		_, err := ComputeClprChannelID(bad)
		assert.ErrorContains(t, err, "salt")
	}

	bad := params
	bad.LocalChainID = ""
	_, err := ComputeClprChannelID(bad)
	assert.ErrorIs(t, err, errClprChainIDEmpty)

	bad = params
	bad.PeerChainID = ""
	_, err = ComputeClprChannelID(bad)
	assert.ErrorIs(t, err, errClprChainIDEmpty)
}

func TestUnitClprConnectorIDRejectsBadInput(t *testing.T) {
	t.Parallel()

	publicKey := clprIdentityVectors[1].key(t).PublicKey()

	for _, length := range []int{0, 31, 33} {
		_, err := ComputeClprConnectorID(publicKey, clprBytes(length, 1))
		assert.ErrorContains(t, err, "salt")
	}

	_, err := ComputeClprConnectorID(PublicKey{}, clprBytes(32, 1))
	assert.ErrorIs(t, err, errClprIdentityKeyUnsupported)
}
