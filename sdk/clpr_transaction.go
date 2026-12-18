package hiero

// SPDX-License-Identifier: Apache-2.0

import (
	"errors"
	"fmt"
	"slices"

	"github.com/hiero-ledger/hiero-sdk-go/v2/proto/services"
	"google.golang.org/protobuf/encoding/protowire"
)

// HIP-1535: shared helpers for the CLPR transactions.

var errClprFieldNotSet = errors.New("must be explicitly set")
var errClprConnectorIDMismatch = errors.New("connectorID does not match the identity key and salt")
var errClprIdentityKeyInvalid = errors.New("identityKey must be an Ed25519 or secp256k1 public key")
var errClprLockedStakeNegative = errors.New("lockedStake must not be negative")
var errClprConfigProofEmpty = errors.New("configProofBytes must not be empty")
var errClprBodyUnsupported = errors.New("the SDK does not build this CLPR transaction")
var errClprAdminKeyInvalid = errors.New("adminKey must be a non-empty key")

func _ClprCannotSchedule(name string) error {
	return fmt.Errorf("cannot schedule `%s`", name)
}

// _ClprFieldErrors keeps the error of a rejected setter value until the field is set validly. The
// rejected value is not stored, so the previous value survives.
type _ClprFieldErrors map[string]error

// _Record stores or clears the field's error and reports whether the value may be stored.
func (errs *_ClprFieldErrors) _Record(field string, err error) bool {
	if err == nil {
		delete(*errs, field)
		return true
	}
	if *errs == nil {
		*errs = _ClprFieldErrors{}
	}
	(*errs)[field] = err
	return false
}

// _ClprRequireID checks that a 32-byte field was set validly before freezing or executing.
func _ClprRequireID(name string, field string, value []byte, errs _ClprFieldErrors) error {
	if err := errs[field]; err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}

	if value == nil {
		return fmt.Errorf("%s: '%s' %w before freezing or executing", name, field, errClprFieldNotSet)
	}
	if err := _ClprCheckLength(field, value); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}

	return nil
}

func _ClprRequireSet(name string, field string, isSet bool, errs _ClprFieldErrors) error {
	if err := errs[field]; err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if !isSet {
		return fmt.Errorf("%s: '%s' %w before freezing or executing", name, field, errClprFieldNotSet)
	}

	return nil
}

// _ClprCopyBytes copies caller-owned bytes; nil stays nil so "unset" survives.
func _ClprCopyBytes(value []byte) []byte {
	if value == nil {
		return nil
	}

	return append([]byte{}, value...)
}

// _ClprBytesFromProtobuf maps an empty proto3 bytes field to unset.
func _ClprBytesFromProtobuf(value []byte) []byte {
	if len(value) == 0 {
		return nil
	}

	return _ClprCopyBytes(value)
}

func _ClprCopyAccountID(id *AccountID) *AccountID {
	if id == nil {
		return nil
	}

	accountID := *id
	if id.AliasEvmAddress != nil {
		evmAddress := _ClprCopyBytes(*id.AliasEvmAddress)
		accountID.AliasEvmAddress = &evmAddress
	}
	if id.AliasKey != nil {
		aliasKey := _ClprCopyPublicKey(*id.AliasKey)
		accountID.AliasKey = &aliasKey
	}

	return &accountID
}

func _ClprCopyContractID(id *ContractID) *ContractID {
	if id == nil {
		return nil
	}

	contractID := *id
	contractID.EvmAddress = _ClprCopyBytes(id.EvmAddress)
	return &contractID
}

// Ed25519 public key bytes can alias the caller's private key or be mutated via BytesRaw.
func _ClprCopyPublicKey(key PublicKey) PublicKey {
	if key.ed25519PublicKey != nil {
		key.ed25519PublicKey = &_Ed25519PublicKey{keyData: slices.Clone(key.ed25519PublicKey.keyData)}
	}
	return key
}

// _ClprCopyKey snapshots the signing policy and retains only public key material.
func _ClprCopyKey(key Key) Key {
	switch k := key.(type) {
	case PrivateKey:
		return _ClprCopyPublicKey(k.PublicKey())
	case *PrivateKey:
		if k == nil {
			return nil
		}
		return _ClprCopyPublicKey(k.PublicKey())
	case *PublicKey:
		if k == nil {
			return nil
		}
		return _ClprCopyPublicKey(*k)
	case ContractID:
		return *_ClprCopyContractID(&k)
	case *ContractID:
		if k == nil {
			return nil
		}
		return _ClprCopyContractID(k)
	case DelegatableContractID:
		k.EvmAddress = _ClprCopyBytes(k.EvmAddress)
		return k
	case *DelegatableContractID:
		if k == nil {
			return nil
		}
		copied := *k
		copied.EvmAddress = _ClprCopyBytes(k.EvmAddress)
		return &copied
	case KeyList:
		if copied := _ClprCopyKeyList(&k); copied != nil {
			return *copied
		}
	case *KeyList:
		if copied := _ClprCopyKeyList(k); copied != nil {
			return copied
		}
	case PublicKey:
		return _ClprCopyPublicKey(k)
	}

	return nil
}

func _ClprCopyKeyList(list *KeyList) *KeyList {
	if list == nil {
		return nil
	}

	keys := make([]Key, len(list.keys))
	for i, key := range list.keys {
		keys[i] = _ClprCopyKey(key)
		if _ClprKeyIsEmpty(keys[i]) {
			return nil
		}
	}

	return &KeyList{keys: keys, threshold: list.threshold}
}

// _ClprKeyIsEmpty reports whether a key has nothing to put on the wire, such as PublicKey{}.
func _ClprKeyIsEmpty(key Key) bool {
	return key == nil || key._ToProtoKey().GetKey() == nil
}

// _ClprHasLegacyBody recognizes the removed register/complete wire bodies. CreateConnector
// reuses the register connector tag, but its body has no field 1 (the old commitment).
func _ClprHasLegacyBody(body *services.TransactionBody) bool {
	if clprHasUnknownField(body.ProtoReflect().GetUnknown(), 83, 84, 90) {
		return true
	}
	connector := body.GetClprCreateConnector()
	return connector != nil && clprHasUnknownField(connector.ProtoReflect().GetUnknown(), 1)
}

func clprHasUnknownField(raw []byte, fields ...protowire.Number) bool {
	for len(raw) != 0 {
		number, _, length := protowire.ConsumeField(raw)
		if length < 0 {
			return false
		}
		if slices.Contains(fields, number) {
			return true
		}
		raw = raw[length:]
	}
	return false
}
