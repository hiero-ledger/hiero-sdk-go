package hiero

// SPDX-License-Identifier: Apache-2.0

import (
	"fmt"

	"github.com/hiero-ledger/hiero-sdk-go/v2/proto/services"
)

// ClprCreateChannelTransaction creates a CLPR Channel to a peer ledger in one transaction (HIP-1535).
// The consensus node re-derives the Channel ID from both ledgers and the salt; see ComputeClprChannelID.
// Any payer may submit it.
type ClprCreateChannelTransaction struct {
	*Transaction[*ClprCreateChannelTransaction]
	fieldErrors                _ClprFieldErrors
	channelID                  []byte
	salt                       []byte
	verifierContract           *ContractID
	peerVerifier               []byte
	configProofBytes           []byte
	endpointManifestProofBytes []byte
}

// NewClprCreateChannelTransaction creates a ClprCreateChannelTransaction.
func NewClprCreateChannelTransaction() *ClprCreateChannelTransaction {
	tx := &ClprCreateChannelTransaction{}
	tx.Transaction = _NewTransaction(tx)

	return tx
}

func _ClprCreateChannelTransactionFromProtobuf(tx Transaction[*ClprCreateChannelTransaction], pb *services.TransactionBody) ClprCreateChannelTransaction {
	body := pb.GetClprCreateChannel()

	clprCreateChannelTransaction := ClprCreateChannelTransaction{
		channelID:                  _ClprBytesFromProtobuf(body.GetChannelId()),
		salt:                       _ClprBytesFromProtobuf(body.GetSalt()),
		peerVerifier:               _ClprCopyBytes(body.GetPeerVerifier()),
		configProofBytes:           _ClprBytesFromProtobuf(body.GetConfigProofBytes()),
		endpointManifestProofBytes: _ClprCopyBytes(body.GetEndpointManifestProofBytes()),
	}
	if body.GetVerifierContract() != nil {
		clprCreateChannelTransaction.verifierContract = _ContractIDFromProtobuf(body.GetVerifierContract())
	}

	tx.childTransaction = &clprCreateChannelTransaction
	clprCreateChannelTransaction.Transaction = &tx
	return clprCreateChannelTransaction
}

// SetChannelID sets the 32-byte Channel ID from ComputeClprChannelID.
// A value of another length is not stored; the previous value is kept and freezing fails.
func (tx *ClprCreateChannelTransaction) SetChannelID(channelID []byte) *ClprCreateChannelTransaction {
	if tx._RequireNotFrozen(); tx.IsFrozen() || !tx.fieldErrors._Record("channelID", _ClprCheckLength("channelID", channelID)) {
		return tx
	}
	tx.channelID = _ClprCopyBytes(channelID)
	return tx
}

// GetChannelID returns a copy of the Channel ID, or nil if it is not set.
func (tx *ClprCreateChannelTransaction) GetChannelID() []byte {
	return _ClprCopyBytes(tx.channelID)
}

// SetSalt sets the 32-byte salt used to derive the Channel ID.
// A value of another length is not stored; the previous value is kept and freezing fails.
func (tx *ClprCreateChannelTransaction) SetSalt(salt []byte) *ClprCreateChannelTransaction {
	if tx._RequireNotFrozen(); tx.IsFrozen() || !tx.fieldErrors._Record("salt", _ClprCheckLength("salt", salt)) {
		return tx
	}
	tx.salt = _ClprCopyBytes(salt)
	return tx
}

// GetSalt returns a copy of the salt, or nil if it is not set.
func (tx *ClprCreateChannelTransaction) GetSalt() []byte {
	return _ClprCopyBytes(tx.salt)
}

// SetVerifierContract sets the local contract that verifies the peer ledger's proofs.
func (tx *ClprCreateChannelTransaction) SetVerifierContract(contractID ContractID) *ClprCreateChannelTransaction {
	if tx._RequireNotFrozen(); tx.IsFrozen() {
		return tx
	}
	tx.verifierContract = _ClprCopyContractID(&contractID)
	return tx
}

// GetVerifierContract returns the verifier contract, or an empty ContractID if it is not set.
func (tx *ClprCreateChannelTransaction) GetVerifierContract() ContractID {
	if tx.verifierContract == nil {
		return ContractID{}
	}

	return *_ClprCopyContractID(tx.verifierContract)
}

// SetPeerVerifier sets the peer ledger's verifier address, in the peer ledger's own encoding.
func (tx *ClprCreateChannelTransaction) SetPeerVerifier(peerVerifier []byte) *ClprCreateChannelTransaction {
	if tx._RequireNotFrozen(); tx.IsFrozen() {
		return tx
	}
	tx.peerVerifier = _ClprCopyBytes(peerVerifier)
	return tx
}

// GetPeerVerifier returns a copy of the peer verifier.
func (tx *ClprCreateChannelTransaction) GetPeerVerifier() []byte {
	return _ClprCopyBytes(tx.peerVerifier)
}

// SetConfigProofBytes sets the opaque proof of the peer ledger configuration.
// An empty value is not stored; the previous value is kept and freezing fails.
func (tx *ClprCreateChannelTransaction) SetConfigProofBytes(configProofBytes []byte) *ClprCreateChannelTransaction {
	var err error
	if len(configProofBytes) == 0 {
		err = errClprConfigProofEmpty
	}
	if tx._RequireNotFrozen(); tx.IsFrozen() || !tx.fieldErrors._Record("configProofBytes", err) {
		return tx
	}
	tx.configProofBytes = _ClprCopyBytes(configProofBytes)
	return tx
}

// GetConfigProofBytes returns a copy of the configuration proof, or nil if it is not set.
func (tx *ClprCreateChannelTransaction) GetConfigProofBytes() []byte {
	return _ClprCopyBytes(tx.configProofBytes)
}

// SetEndpointManifestProofBytes sets the opaque proof of the peer endpoint manifest. It may be empty.
func (tx *ClprCreateChannelTransaction) SetEndpointManifestProofBytes(endpointManifestProofBytes []byte) *ClprCreateChannelTransaction {
	if tx._RequireNotFrozen(); tx.IsFrozen() {
		return tx
	}
	tx.endpointManifestProofBytes = _ClprCopyBytes(endpointManifestProofBytes)
	return tx
}

// GetEndpointManifestProofBytes returns a copy of the endpoint manifest proof.
func (tx *ClprCreateChannelTransaction) GetEndpointManifestProofBytes() []byte {
	return _ClprCopyBytes(tx.endpointManifestProofBytes)
}

// ----------- Overridden functions ----------------

func (tx ClprCreateChannelTransaction) getName() string {
	return "ClprCreateChannelTransaction"
}

func (tx ClprCreateChannelTransaction) validateNetworkOnIDs(client *Client) error {
	if client == nil || !client.autoValidateChecksums || tx.verifierContract == nil {
		return nil
	}

	return tx.verifierContract.ValidateChecksum(client)
}

func (tx ClprCreateChannelTransaction) validateTransactionFields() error {
	if err := _ClprRequireID(tx.getName(), "channelID", tx.channelID, tx.fieldErrors); err != nil {
		return err
	}
	if err := _ClprRequireID(tx.getName(), "salt", tx.salt, tx.fieldErrors); err != nil {
		return err
	}
	if err := _ClprRequireSet(tx.getName(), "verifierContract", tx.verifierContract != nil, nil); err != nil {
		return err
	}
	if err := tx.fieldErrors["configProofBytes"]; err != nil {
		return fmt.Errorf("%s: %w", tx.getName(), err)
	}
	if len(tx.configProofBytes) == 0 {
		return fmt.Errorf("%s: %w", tx.getName(), errClprConfigProofEmpty)
	}

	return nil
}

func (tx ClprCreateChannelTransaction) validateFrozenExecute() error {
	return tx.validateTransactionFields()
}

func (tx ClprCreateChannelTransaction) build() *services.TransactionBody {
	body := tx.buildTransactionBody()
	body.Data = &services.TransactionBody_ClprCreateChannel{
		ClprCreateChannel: tx.buildProtoBody(),
	}

	return body
}

func (tx ClprCreateChannelTransaction) buildScheduled() (*services.SchedulableTransactionBody, error) {
	return nil, _ClprCannotSchedule(tx.getName())
}

func (tx ClprCreateChannelTransaction) buildProtoBody() *services.ClprCreateChannelTransactionBody {
	body := &services.ClprCreateChannelTransactionBody{
		ChannelId:                  _ClprCopyBytes(tx.channelID),
		Salt:                       _ClprCopyBytes(tx.salt),
		PeerVerifier:               _ClprCopyBytes(tx.peerVerifier),
		ConfigProofBytes:           _ClprCopyBytes(tx.configProofBytes),
		EndpointManifestProofBytes: _ClprCopyBytes(tx.endpointManifestProofBytes),
	}
	if tx.verifierContract != nil {
		body.VerifierContract = tx.verifierContract._ToProtobuf()
	}

	return body
}

func (tx ClprCreateChannelTransaction) getMethod(channel *_Channel) _Method {
	return _Method{
		transaction: channel._GetClpr().CreateChannel,
	}
}

func (tx ClprCreateChannelTransaction) getBaseTransaction() *Transaction[TransactionInterface] {
	return castFromConcreteToBaseTransaction(tx.Transaction, &tx)
}
