package hiero

// SPDX-License-Identifier: Apache-2.0

import (
	"bytes"
	"errors"
	"fmt"
)

const _ClprIDLength = 32

var errClprIdentityKeyUnsupported = errors.New("CLPR identity key must be an ECDSA secp256k1 or Ed25519 PublicKey")
var errClprChainIDEmpty = errors.New("CLPR chain IDs must not be empty")

// ClprChannelIDParams are the inputs of ComputeClprChannelID. Either ledger may be passed as local.
type ClprChannelIDParams struct {
	LocalChainID  string
	LocalService  []byte
	LocalVerifier []byte
	PeerChainID   string
	PeerService   []byte
	PeerVerifier  []byte
	Salt          []byte
}

// ComputeClprChannelID returns the Channel ID the consensus node checks on ClprCreateChannelTransaction:
// keccak256 of both ledgers' keccak256(chainID) || keccak256(service) || keccak256(verifier), in
// unsigned byte order, followed by the 32-byte salt. Both ledgers derive the same ID.
func ComputeClprChannelID(params ClprChannelIDParams) ([]byte, error) {
	if err := _ClprCheckLength("salt", params.Salt); err != nil {
		return nil, err
	}
	if params.LocalChainID == "" || params.PeerChainID == "" {
		return nil, errClprChainIDEmpty
	}

	local := _ClprEndpointHash(params.LocalChainID, params.LocalService, params.LocalVerifier)
	peer := _ClprEndpointHash(params.PeerChainID, params.PeerService, params.PeerVerifier)
	if bytes.Compare(local, peer) > 0 {
		local, peer = peer, local
	}

	return _ClprKeccak(local, peer, params.Salt), nil
}

// ComputeClprConnectorID returns keccak256(identityKey || salt), the ID of a Connector. An ECDSA key
// contributes its 64-byte uncompressed x || y, an Ed25519 key its 32 raw bytes.
func ComputeClprConnectorID(identityKey PublicKey, salt []byte) ([]byte, error) {
	if err := _ClprCheckLength("salt", salt); err != nil {
		return nil, err
	}

	key, err := _ClprEncodePublicKey(identityKey)
	if err != nil {
		return nil, err
	}

	return _ClprKeccak(key, salt), nil
}

func _ClprEndpointHash(chainID string, service []byte, verifier []byte) []byte {
	return append(append(_ClprKeccak([]byte(chainID)), _ClprKeccak(service)...), _ClprKeccak(verifier)...)
}

func _ClprCheckLength(field string, value []byte) error {
	if len(value) != _ClprIDLength {
		return fmt.Errorf("%s must be exactly %d bytes, got %d", field, _ClprIDLength, len(value))
	}

	return nil
}

func _ClprEncodePublicKey(publicKey PublicKey) ([]byte, error) {
	switch {
	case publicKey.ecdsaPublicKey != nil:
		return publicKey.ecdsaPublicKey._ToFullKey()[1:], nil
	case publicKey.ed25519PublicKey != nil:
		return publicKey.ed25519PublicKey._Bytes(), nil
	}

	return nil, errClprIdentityKeyUnsupported
}

func _ClprKeccak(parts ...[]byte) []byte {
	var data []byte
	for _, part := range parts {
		data = append(data, part...)
	}

	hash := Keccak256Hash(data)
	return hash.Bytes()
}
