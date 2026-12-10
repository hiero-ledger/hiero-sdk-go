package hiero

// SPDX-License-Identifier: Apache-2.0

import (
	"fmt"

	"github.com/hiero-ledger/hiero-sdk-go/v2/proto/services"
)

// ClprDeleteChannelTransaction closes a CLPR Channel (HIP-1535). It requires
// CLPR admin authorization (Treasury, System Admin, or the configured CLPR admin).
// An existing Channel drains and closes. When no Channel exists, the optional ownership commitment
// names an abandoned pending registration to sweep; it is ignored when the Channel exists.
type ClprDeleteChannelTransaction struct {
	*Transaction[*ClprDeleteChannelTransaction]
	fieldErrors         _ClprFieldErrors
	channelID           []byte
	ownershipCommitment []byte
}

// NewClprDeleteChannelTransaction creates a ClprDeleteChannelTransaction.
func NewClprDeleteChannelTransaction() *ClprDeleteChannelTransaction {
	tx := &ClprDeleteChannelTransaction{}
	tx.Transaction = _NewTransaction(tx)

	return tx
}

func _ClprDeleteChannelTransactionFromProtobuf(tx Transaction[*ClprDeleteChannelTransaction], pb *services.TransactionBody) ClprDeleteChannelTransaction {
	body := pb.GetClprDeleteChannel()

	clprDeleteChannelTransaction := ClprDeleteChannelTransaction{
		channelID:           _ClprBytesFromProtobuf(body.GetChannelId()),
		ownershipCommitment: _ClprBytesFromProtobuf(body.GetOwnershipCommitment()),
	}

	tx.childTransaction = &clprDeleteChannelTransaction
	clprDeleteChannelTransaction.Transaction = &tx
	return clprDeleteChannelTransaction
}

// SetChannelID sets the 32-byte ID of the Channel to close.
// A value of another length is not stored; the previous value is kept and freezing fails.
func (tx *ClprDeleteChannelTransaction) SetChannelID(channelID []byte) *ClprDeleteChannelTransaction {
	if tx._RequireNotFrozen(); tx.IsFrozen() || !tx.fieldErrors._Record("channelID", _ClprCheckLength("channelID", channelID)) {
		return tx
	}
	tx.channelID = _ClprCopyBytes(channelID)
	return tx
}

// GetChannelID returns a copy of the Channel ID, or nil if it is not set.
func (tx *ClprDeleteChannelTransaction) GetChannelID() []byte {
	return _ClprCopyBytes(tx.channelID)
}

// SetOwnershipCommitment sets the optional 32-byte commitment of a pending registration to sweep.
// A value of another length is not stored; the previous value is kept and freezing fails.
func (tx *ClprDeleteChannelTransaction) SetOwnershipCommitment(commitment []byte) *ClprDeleteChannelTransaction {
	if tx._RequireNotFrozen(); tx.IsFrozen() || !tx.fieldErrors._Record("ownershipCommitment", _ClprCheckLength("ownershipCommitment", commitment)) {
		return tx
	}
	tx.ownershipCommitment = _ClprCopyBytes(commitment)
	return tx
}

// GetOwnershipCommitment returns a copy of the ownership commitment, or nil if it is not set.
func (tx *ClprDeleteChannelTransaction) GetOwnershipCommitment() []byte {
	return _ClprCopyBytes(tx.ownershipCommitment)
}

// ----------- Overridden functions ----------------

func (tx ClprDeleteChannelTransaction) getName() string {
	return "ClprDeleteChannelTransaction"
}

func (tx ClprDeleteChannelTransaction) validateNetworkOnIDs(*Client) error {
	return nil
}

func (tx ClprDeleteChannelTransaction) validateTransactionFields() error {
	if err := _ClprRequireID(tx.getName(), "channelID", tx.channelID, tx.fieldErrors); err != nil {
		return err
	}
	if err := tx.fieldErrors["ownershipCommitment"]; err != nil {
		return fmt.Errorf("%s: %w", tx.getName(), err)
	}
	if tx.ownershipCommitment != nil {
		if err := _ClprCheckLength("ownershipCommitment", tx.ownershipCommitment); err != nil {
			return fmt.Errorf("%s: %w", tx.getName(), err)
		}
	}

	return nil
}

func (tx ClprDeleteChannelTransaction) validateFrozenExecute() error {
	return tx.validateTransactionFields()
}

func (tx ClprDeleteChannelTransaction) build() *services.TransactionBody {
	body := tx.buildTransactionBody()
	body.Data = &services.TransactionBody_ClprDeleteChannel{
		ClprDeleteChannel: tx.buildProtoBody(),
	}

	return body
}

func (tx ClprDeleteChannelTransaction) buildScheduled() (*services.SchedulableTransactionBody, error) {
	return nil, _ClprCannotSchedule(tx.getName())
}

func (tx ClprDeleteChannelTransaction) buildProtoBody() *services.ClprDeleteChannelTransactionBody {
	return &services.ClprDeleteChannelTransactionBody{
		ChannelId:           _ClprCopyBytes(tx.channelID),
		OwnershipCommitment: _ClprCopyBytes(tx.ownershipCommitment),
	}
}

func (tx ClprDeleteChannelTransaction) getMethod(channel *_Channel) _Method {
	return _Method{
		transaction: channel._GetClpr().DeleteChannel,
	}
}

func (tx ClprDeleteChannelTransaction) getBaseTransaction() *Transaction[TransactionInterface] {
	return castFromConcreteToBaseTransaction(tx.Transaction, &tx)
}
