package hiero

// SPDX-License-Identifier: Apache-2.0

import (
	"github.com/hiero-ledger/hiero-sdk-go/v2/proto/services"
)

// ClprDeleteConnectorTransaction removes a CLPR Connector and returns its locked stake to the
// named recipient (HIP-1535). The Connector admin key and the stake recipient must both sign. The
// Connector ID cannot be reused on the Channel, so creating another Connector needs a new salt.
type ClprDeleteConnectorTransaction struct {
	*Transaction[*ClprDeleteConnectorTransaction]
	fieldErrors    _ClprFieldErrors
	channelID      []byte
	connectorID    []byte
	stakeRecipient *AccountID
}

// NewClprDeleteConnectorTransaction creates a ClprDeleteConnectorTransaction.
func NewClprDeleteConnectorTransaction() *ClprDeleteConnectorTransaction {
	tx := &ClprDeleteConnectorTransaction{}
	tx.Transaction = _NewTransaction(tx)

	return tx
}

func _ClprDeleteConnectorTransactionFromProtobuf(tx Transaction[*ClprDeleteConnectorTransaction], pb *services.TransactionBody) ClprDeleteConnectorTransaction {
	body := pb.GetClprDeleteConnector()

	clprDeleteConnectorTransaction := ClprDeleteConnectorTransaction{
		channelID:   _ClprBytesFromProtobuf(body.GetChannelId()),
		connectorID: _ClprBytesFromProtobuf(body.GetConnectorId()),
	}
	if body.GetStakeRecipient() != nil {
		clprDeleteConnectorTransaction.stakeRecipient = _AccountIDFromProtobuf(body.GetStakeRecipient())
	}

	tx.childTransaction = &clprDeleteConnectorTransaction
	clprDeleteConnectorTransaction.Transaction = &tx
	return clprDeleteConnectorTransaction
}

// SetChannelID sets the 32-byte Channel ID.
// A value of another length is not stored; the previous value is kept and freezing fails.
func (tx *ClprDeleteConnectorTransaction) SetChannelID(channelID []byte) *ClprDeleteConnectorTransaction {
	if tx._RequireNotFrozen(); tx.IsFrozen() || !tx.fieldErrors._Record("channelID", _ClprCheckLength("channelID", channelID)) {
		return tx
	}
	tx.channelID = _ClprCopyBytes(channelID)
	return tx
}

// GetChannelID returns a copy of the Channel ID, or nil if it is not set.
func (tx *ClprDeleteConnectorTransaction) GetChannelID() []byte {
	return _ClprCopyBytes(tx.channelID)
}

// SetConnectorID sets the 32-byte Connector ID.
// A value of another length is not stored; the previous value is kept and freezing fails.
func (tx *ClprDeleteConnectorTransaction) SetConnectorID(connectorID []byte) *ClprDeleteConnectorTransaction {
	if tx._RequireNotFrozen(); tx.IsFrozen() || !tx.fieldErrors._Record("connectorID", _ClprCheckLength("connectorID", connectorID)) {
		return tx
	}
	tx.connectorID = _ClprCopyBytes(connectorID)
	return tx
}

// GetConnectorID returns a copy of the Connector ID, or nil if it is not set.
func (tx *ClprDeleteConnectorTransaction) GetConnectorID() []byte {
	return _ClprCopyBytes(tx.connectorID)
}

// SetStakeRecipient sets the account that receives the locked stake. It must sign the transaction.
func (tx *ClprDeleteConnectorTransaction) SetStakeRecipient(accountID AccountID) *ClprDeleteConnectorTransaction {
	if tx._RequireNotFrozen(); tx.IsFrozen() {
		return tx
	}
	tx.stakeRecipient = _ClprCopyAccountID(&accountID)
	return tx
}

// GetStakeRecipient returns the stake recipient, or an empty AccountID if it is not set.
func (tx *ClprDeleteConnectorTransaction) GetStakeRecipient() AccountID {
	if tx.stakeRecipient == nil {
		return AccountID{}
	}

	return *_ClprCopyAccountID(tx.stakeRecipient)
}

// ----------- Overridden functions ----------------

func (tx ClprDeleteConnectorTransaction) getName() string {
	return "ClprDeleteConnectorTransaction"
}

func (tx ClprDeleteConnectorTransaction) validateNetworkOnIDs(client *Client) error {
	if client == nil || !client.autoValidateChecksums {
		return nil
	}

	if tx.stakeRecipient != nil {
		if err := tx.stakeRecipient.ValidateChecksum(client); err != nil {
			return err
		}
	}

	return nil
}

func (tx ClprDeleteConnectorTransaction) validateTransactionFields() error {
	if err := _ClprRequireID(tx.getName(), "channelID", tx.channelID, tx.fieldErrors); err != nil {
		return err
	}
	if err := _ClprRequireID(tx.getName(), "connectorID", tx.connectorID, tx.fieldErrors); err != nil {
		return err
	}

	return _ClprRequireSet(tx.getName(), "stakeRecipient", tx.stakeRecipient != nil, tx.fieldErrors)
}

func (tx ClprDeleteConnectorTransaction) validateFrozenExecute() error {
	return tx.validateTransactionFields()
}

func (tx ClprDeleteConnectorTransaction) build() *services.TransactionBody {
	body := tx.buildTransactionBody()
	body.Data = &services.TransactionBody_ClprDeleteConnector{
		ClprDeleteConnector: tx.buildProtoBody(),
	}

	return body
}

func (tx ClprDeleteConnectorTransaction) buildScheduled() (*services.SchedulableTransactionBody, error) {
	return nil, _ClprCannotSchedule(tx.getName())
}

func (tx ClprDeleteConnectorTransaction) buildProtoBody() *services.ClprDeleteConnectorTransactionBody {
	body := &services.ClprDeleteConnectorTransactionBody{
		ChannelId:   _ClprCopyBytes(tx.channelID),
		ConnectorId: _ClprCopyBytes(tx.connectorID),
	}
	if tx.stakeRecipient != nil {
		body.StakeRecipient = tx.stakeRecipient._ToProtobuf()
	}

	return body
}

func (tx ClprDeleteConnectorTransaction) getMethod(channel *_Channel) _Method {
	return _Method{
		transaction: channel._GetClpr().DeleteConnector,
	}
}

func (tx ClprDeleteConnectorTransaction) getBaseTransaction() *Transaction[TransactionInterface] {
	return castFromConcreteToBaseTransaction(tx.Transaction, &tx)
}
