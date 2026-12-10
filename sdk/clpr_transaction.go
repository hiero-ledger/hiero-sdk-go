package hiero

// SPDX-License-Identifier: Apache-2.0

import (
	"errors"
	"fmt"
)

// HIP-1535: shared helpers for the CLPR transactions.

var errClprFieldNotSet = errors.New("must be explicitly set")
var errClprConfigProofEmpty = errors.New("configProofBytes must not be empty")
var errClprBodyUnsupported = errors.New("the SDK does not build this CLPR transaction")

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

func _ClprCopyContractID(id *ContractID) *ContractID {
	if id == nil {
		return nil
	}

	contractID := *id
	contractID.EvmAddress = _ClprCopyBytes(id.EvmAddress)
	return &contractID
}
