package hiero

// SPDX-License-Identifier: Apache-2.0

import (
	"bytes"
	"fmt"
)

const _ClprIDLength = 32

// ClprChannelEndpoint identifies one side of a CLPR v0.2 Channel.
type ClprChannelEndpoint struct {
	ChainID  string
	Service  []byte
	Verifier []byte
}

// ComputeClprChannelID derives the v0.2 Channel ID from two endpoints and their shared salt.
// Both ledgers derive the same ID regardless of endpoint order.
func ComputeClprChannelID(local, peer ClprChannelEndpoint, salt []byte) ([]byte, error) {
	if err := _ClprCheckLength("salt", salt); err != nil {
		return nil, err
	}
	if local.ChainID == "" || peer.ChainID == "" {
		return nil, fmt.Errorf("CLPR chain IDs must be non-empty")
	}
	first, second := local.hashFields(), peer.hashFields()
	if bytes.Compare(first, second) > 0 {
		first, second = second, first
	}
	return _ClprKeccak(first, second, salt), nil
}

func (endpoint ClprChannelEndpoint) hashFields() []byte {
	chain := _ClprKeccak([]byte(endpoint.ChainID))
	service := _ClprKeccak(endpoint.Service)
	verifier := _ClprKeccak(endpoint.Verifier)
	return append(append(chain, service...), verifier...)
}

// ComputeClprConnectorID returns keccak256(identityKey || salt), reusable across Channels.
// The canonical identity key is raw Ed25519 or uncompressed secp256k1 X || Y.
func ComputeClprConnectorID(identityKey PublicKey, salt []byte) ([]byte, error) {
	if err := _ClprCheckLength("salt", salt); err != nil {
		return nil, err
	}
	switch {
	case identityKey.ecdsaPublicKey != nil:
		return _ClprKeccak(identityKey.ecdsaPublicKey._ToFullKey()[1:], salt), nil
	case identityKey.ed25519PublicKey != nil:
		return _ClprKeccak(identityKey.ed25519PublicKey._Bytes(), salt), nil
	default:
		return nil, errClprIdentityKeyInvalid
	}
}

func _ClprCheckLength(field string, value []byte) error {
	if len(value) != _ClprIDLength {
		return fmt.Errorf("%s must be exactly %d bytes, got %d", field, _ClprIDLength, len(value))
	}
	return nil
}

func _ClprKeccak(parts ...[]byte) []byte {
	var data []byte
	for _, part := range parts {
		data = append(data, part...)
	}
	hash := Keccak256Hash(data)
	return hash.Bytes()
}
