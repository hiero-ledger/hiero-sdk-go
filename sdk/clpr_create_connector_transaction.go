package hiero

// SPDX-License-Identifier: Apache-2.0

import (
	"fmt"
	"math"
	"reflect"

	"github.com/hiero-ledger/hiero-sdk-go/v2/proto/services"
)

// ClprCreateConnectorTransaction creates a CLPR Connector on an existing Channel in one transaction
// (HIP-1535). The Connector ID is ComputeClprConnectorID(identityKey, salt), and the identity key
// must sign the transaction along with the payer.
type ClprCreateConnectorTransaction struct {
	*Transaction[*ClprCreateConnectorTransaction]
	fieldErrors       _ClprFieldErrors
	channelID         []byte
	connectorID       []byte
	salt              []byte
	connectorContract *ContractID
	adminKey          Key
	lockedStake       uint64
	identityKey       *PublicKey
}

// NewClprCreateConnectorTransaction creates a ClprCreateConnectorTransaction.
func NewClprCreateConnectorTransaction() *ClprCreateConnectorTransaction {
	tx := &ClprCreateConnectorTransaction{}
	tx.Transaction = _NewTransaction(tx)

	return tx
}

func _ClprCreateConnectorTransactionFromProtobuf(tx Transaction[*ClprCreateConnectorTransaction], pb *services.TransactionBody) ClprCreateConnectorTransaction {
	body := pb.GetClprCreateConnector()

	clprCreateConnectorTransaction := ClprCreateConnectorTransaction{
		channelID:   _ClprBytesFromProtobuf(body.GetChannelId()),
		connectorID: _ClprBytesFromProtobuf(body.GetConnectorId()),
		salt:        _ClprBytesFromProtobuf(body.GetSalt()),
		lockedStake: body.GetLockedStake(),
	}
	if body.GetIdentityKey() != nil {
		identityKey, err := _ClprIdentityKeyFromProtobuf(body.GetIdentityKey())
		if err != nil {
			clprCreateConnectorTransaction.fieldErrors._Record("identityKey", err)
		} else {
			clprCreateConnectorTransaction.identityKey = &identityKey
		}
	}
	if body.GetConnectorContract() != nil {
		clprCreateConnectorTransaction.connectorContract = _ContractIDFromProtobuf(body.GetConnectorContract())
	}
	if body.GetAdminKey() != nil {
		adminKey, err := _KeyFromProtobuf(body.GetAdminKey())
		switch {
		case err != nil:
			clprCreateConnectorTransaction.fieldErrors._Record("adminKey", fmt.Errorf("%w: %w", errClprAdminKeyInvalid, err))
		case !validClprAdminKey(adminKey, make(map[*Key]bool)):
			clprCreateConnectorTransaction.fieldErrors._Record("adminKey", errClprAdminKeyInvalid)
		default:
			clprCreateConnectorTransaction.adminKey = adminKey
		}
	}

	tx.childTransaction = &clprCreateConnectorTransaction
	clprCreateConnectorTransaction.Transaction = &tx
	return clprCreateConnectorTransaction
}

// SetChannelID sets the 32-byte ID of the Channel the Connector joins.
// A value of another length is not stored; the previous value is kept and freezing fails.
func (tx *ClprCreateConnectorTransaction) SetChannelID(channelID []byte) *ClprCreateConnectorTransaction {
	if tx._RequireNotFrozen(); tx.IsFrozen() || !tx.fieldErrors._Record("channelID", _ClprCheckLength("channelID", channelID)) {
		return tx
	}
	tx.channelID = _ClprCopyBytes(channelID)
	return tx
}

// GetChannelID returns a copy of the Channel ID, or nil if it is not set.
func (tx *ClprCreateConnectorTransaction) GetChannelID() []byte {
	return _ClprCopyBytes(tx.channelID)
}

// SetConnectorID sets the 32-byte Connector ID from ComputeClprConnectorID.
// A value of another length is not stored; the previous value is kept and freezing fails.
func (tx *ClprCreateConnectorTransaction) SetConnectorID(connectorID []byte) *ClprCreateConnectorTransaction {
	if tx._RequireNotFrozen(); tx.IsFrozen() || !tx.fieldErrors._Record("connectorID", _ClprCheckLength("connectorID", connectorID)) {
		return tx
	}
	tx.connectorID = _ClprCopyBytes(connectorID)
	return tx
}

// GetConnectorID returns a copy of the Connector ID, or nil if it is not set.
func (tx *ClprCreateConnectorTransaction) GetConnectorID() []byte {
	return _ClprCopyBytes(tx.connectorID)
}

// SetSalt sets the 32-byte salt used to derive the Connector ID.
// A value of another length is not stored; the previous value is kept and freezing fails.
func (tx *ClprCreateConnectorTransaction) SetSalt(salt []byte) *ClprCreateConnectorTransaction {
	if tx._RequireNotFrozen(); tx.IsFrozen() || !tx.fieldErrors._Record("salt", _ClprCheckLength("salt", salt)) {
		return tx
	}
	tx.salt = _ClprCopyBytes(salt)
	return tx
}

// GetSalt returns a copy of the salt, or nil if it is not set.
func (tx *ClprCreateConnectorTransaction) GetSalt() []byte {
	return _ClprCopyBytes(tx.salt)
}

// SetConnectorContract sets the contract that acts as the Connector.
func (tx *ClprCreateConnectorTransaction) SetConnectorContract(contractID ContractID) *ClprCreateConnectorTransaction {
	if tx._RequireNotFrozen(); tx.IsFrozen() {
		return tx
	}
	tx.connectorContract = _ClprCopyContractID(&contractID)
	return tx
}

// GetConnectorContract returns the Connector contract, or an empty ContractID if it is not set.
func (tx *ClprCreateConnectorTransaction) GetConnectorContract() ContractID {
	if tx.connectorContract == nil {
		return ContractID{}
	}

	return *_ClprCopyContractID(tx.connectorContract)
}

// Check lists before protobuf conversion, which assumes every child is a usable key.
// Track only the active path so sibling entries can share a sublist.
func validClprAdminKey(key Key, path map[*Key]bool) bool {
	if key == nil {
		return false
	}
	if v := reflect.ValueOf(key); v.Kind() == reflect.Pointer && v.IsNil() {
		return false
	}
	var list *KeyList
	switch k := key.(type) {
	case KeyList:
		list = &k
	case *KeyList:
		list = k
	default:
		// Validate the identifier that will actually be encoded. An EVM
		// address, when supplied, takes precedence over the contract number.
		wire := key._ToProtoKey()
		id := wire.GetContractID()
		if id == nil {
			id = wire.GetDelegatableContractId()
		}
		if id != nil {
			return id.GetContractNum() > 0 || len(id.GetEvmAddress()) == 20
		}
		return wire.GetKey() != nil
	}

	keys := list.keys
	if list.threshold != -1 && (list.threshold < 1 || list.threshold > len(keys)) {
		return false
	}
	// A KeyList passed by value still shares its backing slice.
	if len(keys) == 0 || path[&keys[0]] {
		return false
	}
	path[&keys[0]] = true
	defer delete(path, &keys[0])
	for _, child := range keys {
		if !validClprAdminKey(child, path) {
			return false
		}
	}
	return true
}

// SetAdminKey sets the key that administers the Connector.
// An invalid key is not stored; the previous value is kept and freezing fails.
func (tx *ClprCreateConnectorTransaction) SetAdminKey(adminKey Key) *ClprCreateConnectorTransaction {
	if tx._RequireNotFrozen(); tx.IsFrozen() {
		return tx
	}
	// TransactionFromBytes returns a value. Freeze must see changes to this
	// instance, including an error or a replacement for a decoded key.
	tx.childTransaction = tx
	var err error
	if !validClprAdminKey(adminKey, make(map[*Key]bool)) {
		err = errClprAdminKeyInvalid
	}
	if !tx.fieldErrors._Record("adminKey", err) {
		return tx
	}
	tx.adminKey = _ClprCopyKey(adminKey)
	return tx
}

// GetAdminKey returns a copy of the admin key, or nil if it is not set.
func (tx *ClprCreateConnectorTransaction) GetAdminKey() Key {
	return _ClprCopyKey(tx.adminKey)
}

// SetLockedStake sets the stake locked by the Connector.
// A negative value is not stored; the previous value is kept and freezing fails.
func (tx *ClprCreateConnectorTransaction) SetLockedStake(lockedStake Hbar) *ClprCreateConnectorTransaction {
	tinybars := lockedStake.AsTinybar()
	var err error
	if tinybars < 0 {
		err = errClprLockedStakeNegative
	}
	if tx._RequireNotFrozen(); tx.IsFrozen() || !tx.fieldErrors._Record("lockedStake", err) {
		return tx
	}
	tx.lockedStake = uint64(tinybars)
	return tx
}

// GetLockedStake returns the locked stake. A stake above 2^63-1 tinybars decoded from bytes saturates at
// that value; use GetLockedStakeTinybars for the exact wire value.
func (tx *ClprCreateConnectorTransaction) GetLockedStake() Hbar {
	if tx.lockedStake > math.MaxInt64 {
		return HbarFromTinybar(math.MaxInt64)
	}

	return HbarFromTinybar(int64(tx.lockedStake))
}

// GetLockedStakeTinybars returns the exact locked stake in tinybars.
func (tx *ClprCreateConnectorTransaction) GetLockedStakeTinybars() uint64 {
	return tx.lockedStake
}

// SetIdentityKey sets the single Ed25519 or ECDSA secp256k1 key the Connector ID derives from. Its
// private key must sign the transaction. Any other key is not stored; the previous value is kept and
// freezing fails.
func (tx *ClprCreateConnectorTransaction) SetIdentityKey(identityKey PublicKey) *ClprCreateConnectorTransaction {
	_, err := _ClprEncodePublicKey(identityKey)
	if tx._RequireNotFrozen(); tx.IsFrozen() || !tx.fieldErrors._Record("identityKey", err) {
		return tx
	}
	identityKey = _ClprCopyPublicKey(identityKey)
	tx.identityKey = &identityKey
	return tx
}

// GetIdentityKey returns the identity key and whether it is set.
func (tx *ClprCreateConnectorTransaction) GetIdentityKey() (PublicKey, bool) {
	if tx.identityKey == nil {
		return PublicKey{}, false
	}

	return _ClprCopyPublicKey(*tx.identityKey), true
}

func _ClprIdentityKeyFromProtobuf(pb *services.Key) (PublicKey, error) {
	key, err := _KeyFromProtobuf(pb)
	if err != nil {
		return PublicKey{}, fmt.Errorf("%w: %w", errClprIdentityKeyUnsupported, err)
	}
	publicKey, ok := key.(PublicKey)
	if !ok {
		return PublicKey{}, errClprIdentityKeyUnsupported
	}

	return publicKey, nil
}

// ----------- Overridden functions ----------------

func (tx ClprCreateConnectorTransaction) getName() string {
	return "ClprCreateConnectorTransaction"
}

func (tx ClprCreateConnectorTransaction) validateNetworkOnIDs(client *Client) error {
	if client == nil || !client.autoValidateChecksums {
		return nil
	}

	if tx.connectorContract != nil {
		if err := tx.connectorContract.ValidateChecksum(client); err != nil {
			return err
		}
	}

	return nil
}

func (tx ClprCreateConnectorTransaction) validateTransactionFields() error {
	if err := _ClprRequireID(tx.getName(), "channelID", tx.channelID, tx.fieldErrors); err != nil {
		return err
	}
	if err := _ClprRequireID(tx.getName(), "connectorID", tx.connectorID, tx.fieldErrors); err != nil {
		return err
	}
	if err := _ClprRequireID(tx.getName(), "salt", tx.salt, tx.fieldErrors); err != nil {
		return err
	}
	if err := _ClprRequireSet(tx.getName(), "connectorContract", tx.connectorContract != nil, nil); err != nil {
		return err
	}
	if err := _ClprRequireSet(tx.getName(), "adminKey", tx.adminKey != nil, tx.fieldErrors); err != nil {
		return err
	}
	if err := tx.fieldErrors["lockedStake"]; err != nil {
		return fmt.Errorf("%s: %w", tx.getName(), err)
	}
	if tx.lockedStake > math.MaxInt64 {
		return fmt.Errorf("%s: %w", tx.getName(), errClprLockedStakeTooLarge)
	}
	if err := _ClprRequireSet(tx.getName(), "identityKey", tx.identityKey != nil, tx.fieldErrors); err != nil {
		return err
	}

	expectedID, err := ComputeClprConnectorID(*tx.identityKey, tx.salt)
	if err != nil {
		return fmt.Errorf("%s: %w", tx.getName(), err)
	}
	if string(expectedID) != string(tx.connectorID) {
		return fmt.Errorf("%s: %w", tx.getName(), errClprConnectorIDMismatch)
	}

	return nil
}

func (tx ClprCreateConnectorTransaction) validateFrozenExecute() error {
	return tx.validateTransactionFields()
}

func (tx ClprCreateConnectorTransaction) build() *services.TransactionBody {
	body := tx.buildTransactionBody()
	body.Data = &services.TransactionBody_ClprCreateConnector{
		ClprCreateConnector: tx.buildProtoBody(),
	}

	return body
}

func (tx ClprCreateConnectorTransaction) buildScheduled() (*services.SchedulableTransactionBody, error) {
	return nil, _ClprCannotSchedule(tx.getName())
}

func (tx ClprCreateConnectorTransaction) buildProtoBody() *services.ClprCreateConnectorTransactionBody {
	body := &services.ClprCreateConnectorTransactionBody{
		ChannelId:   _ClprCopyBytes(tx.channelID),
		ConnectorId: _ClprCopyBytes(tx.connectorID),
		Salt:        _ClprCopyBytes(tx.salt),
		LockedStake: tx.lockedStake,
	}
	if tx.connectorContract != nil {
		body.ConnectorContract = tx.connectorContract._ToProtobuf()
	}
	if tx.adminKey != nil {
		body.AdminKey = tx.adminKey._ToProtoKey()
	}
	if tx.identityKey != nil {
		body.IdentityKey = tx.identityKey._ToProtoKey()
	}

	return body
}

func (tx ClprCreateConnectorTransaction) getMethod(channel *_Channel) _Method {
	return _Method{
		transaction: channel._GetClpr().CreateConnector,
	}
}

func (tx ClprCreateConnectorTransaction) getBaseTransaction() *Transaction[TransactionInterface] {
	return castFromConcreteToBaseTransaction(tx.Transaction, &tx)
}
