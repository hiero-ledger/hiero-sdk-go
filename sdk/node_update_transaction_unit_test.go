//go:build all || unit

package hiero

// SPDX-License-Identifier: Apache-2.0

import (
	"bytes"
	"testing"
	"time"

	"github.com/hiero-ledger/hiero-sdk-go/v2/proto/services"

	"github.com/stretchr/testify/assert"

	"github.com/stretchr/testify/require"
)

func TestUnitNodeUpdateTransactionValidate(t *testing.T) {
	t.Parallel()

	client, err := _NewMockClient()
	client.SetLedgerID(*NewLedgerIDTestnet())
	require.NoError(t, err)
	client.SetAutoValidateChecksums(true)
	accountID, err := AccountIDFromString("0.0.123-esxsf")
	require.NoError(t, err)

	tx := NewNodeUpdateTransaction().
		SetAccountID(accountID)

	err = tx.validateNetworkOnIDs(client)
	require.NoError(t, err)
}

func TestUnitNodeUpdateTransactionValidateWrong(t *testing.T) {
	t.Parallel()

	client, err := _NewMockClient()
	client.SetLedgerID(*NewLedgerIDTestnet())
	require.NoError(t, err)
	client.SetAutoValidateChecksums(true)
	accountID, err := AccountIDFromString("0.0.123-rmkykd")
	require.NoError(t, err)

	tx := NewNodeUpdateTransaction().
		SetAccountID(accountID)

	err = tx.validateNetworkOnIDs(client)
	assert.Error(t, err)
	if err != nil {
		assert.Equal(t, "network mismatch or wrong checksum given, given checksum: rmkykd, correct checksum esxsf, network: testnet", err.Error())
	}
}

func TestUnitNodeUpdateTransactionMock(t *testing.T) {
	t.Parallel()

	responses := [][]interface{}{{
		&services.TransactionResponse{
			NodeTransactionPrecheckCode: services.ResponseCodeEnum_OK,
		},
		&services.Response{
			Response: &services.Response_TransactionGetReceipt{
				TransactionGetReceipt: &services.TransactionGetReceiptResponse{
					Header: &services.ResponseHeader{
						Cost:         0,
						ResponseType: services.ResponseType_COST_ANSWER,
					},
				},
			},
		},
		&services.Response{
			Response: &services.Response_TransactionGetReceipt{
				TransactionGetReceipt: &services.TransactionGetReceiptResponse{
					Header: &services.ResponseHeader{
						Cost:         0,
						ResponseType: services.ResponseType_ANSWER_ONLY,
					},
					Receipt: &services.TransactionReceipt{
						Status: services.ResponseCodeEnum_SUCCESS,
						AccountID: &services.AccountID{Account: &services.AccountID_AccountNum{
							AccountNum: 234,
						}},
						NodeId: 1,
					},
				},
			},
		},
	}}

	client, server := NewMockClientAndServer(responses)
	defer server.Close()

	newKey, err := PrivateKeyGenerateEd25519()
	require.NoError(t, err)

	tran := TransactionIDGenerate(AccountID{Account: 3})

	resp, err := NewNodeUpdateTransaction().
		SetNodeAccountIDs([]AccountID{{Account: 3}}).
		SetAdminKey(newKey).
		SetNodeID(1).
		SetDescription("test").
		SetGossipEndpoints(endpoints(0, 1, 2)).
		SetServiceEndpoints(endpoints(3, 4, 5)).
		SetGossipCaCertificate([]byte{111}).
		SetGrpcCertificateHash(bytes.Repeat([]byte{222}, 48)).
		SetTransactionID(tran).
		Execute(client)
	require.NoError(t, err)

	receipt, err := resp.GetReceipt(client)
	require.NoError(t, err)
	require.Equal(t, uint64(1), receipt.NodeID)
}

func TestUnitNodeUpdateTransactionGet(t *testing.T) {
	t.Parallel()

	nodeAccountID := []AccountID{{Account: 10}, {Account: 11}, {Account: 12}}

	key, err := PrivateKeyGenerateEd25519()

	transactionID := TransactionIDGenerate(AccountID{Account: 324})

	transaction, err := NewNodeUpdateTransaction().
		SetTransactionID(transactionID).
		SetNodeAccountIDs(nodeAccountID).
		SetNodeID(1).
		SetAdminKey(key).
		SetTransactionMemo("").
		SetDescription("test").
		SetGossipEndpoints(endpoints(0, 1, 2)).
		SetServiceEndpoints(endpoints(3, 4, 5)).
		SetGossipCaCertificate([]byte{111}).
		SetGrpcCertificateHash(bytes.Repeat([]byte{222}, 48)).
		SetTransactionValidDuration(60 * time.Second).
		Freeze()
	require.NoError(t, err)

	transaction.GetTransactionID()
	transaction.GetNodeAccountIDs()

	_, err = transaction.GetTransactionHash()
	require.NoError(t, err)

	transaction.GetMaxTransactionFee()
	transaction.GetTransactionMemo()
	transaction.GetRegenerateTransactionID()
	_, err = transaction.GetSignatures()
	require.NoError(t, err)
	transaction.GetRegenerateTransactionID()
	transaction.GetMaxTransactionFee()
	transaction.GetRegenerateTransactionID()
	transaction.GetAccountID()
	transaction.GetDescription()
	transaction.GetGossipEndpoints()
	transaction.GetServiceEndpoints()
	transaction.GetGossipCaCertificate()
	transaction.GetGrpcCertificateHash()
	transaction.GetAdminKey()
	transaction.GetNodeID()
	transaction.GetAssociatedRegisteredNodes()
}

func TestUnitNodeUpdateTransactionSetNothing(t *testing.T) {
	t.Parallel()

	nodeAccountID := []AccountID{{Account: 10}, {Account: 11}, {Account: 12}}
	transactionID := TransactionIDGenerate(AccountID{Account: 324})

	transaction, err := NewNodeUpdateTransaction().
		SetNodeID(0).
		SetTransactionID(transactionID).
		SetNodeAccountIDs(nodeAccountID).
		Freeze()
	require.NoError(t, err)

	transaction.GetTransactionID()
	transaction.GetNodeAccountIDs()

	_, err = transaction.GetTransactionHash()
	require.NoError(t, err)

	transaction.GetMaxTransactionFee()
	transaction.GetTransactionMemo()
	transaction.GetRegenerateTransactionID()
	_, err = transaction.GetSignatures()
	require.NoError(t, err)
	transaction.GetRegenerateTransactionID()
	transaction.GetMaxTransactionFee()
	transaction.GetRegenerateTransactionID()
	transaction.GetRegenerateTransactionID()
	transaction.GetMaxTransactionFee()
	transaction.GetRegenerateTransactionID()
	transaction.GetAccountID()
	transaction.GetDescription()
	transaction.GetGossipEndpoints()
	transaction.GetServiceEndpoints()
	transaction.GetGossipCaCertificate()
	transaction.GetGrpcCertificateHash()
	transaction.GetAdminKey()
	transaction.GetNodeID()
}

func TestUnitNodeUpdateTransactionProtoCheck(t *testing.T) {
	t.Parallel()

	nodeAccountID := []AccountID{{Account: 10}, {Account: 11}, {Account: 12}}
	stackedAccountID := AccountID{Account: 5}

	key, err := PrivateKeyGenerateEd25519()
	require.NoError(t, err)
	gossipEndpoints := endpoints(1, 2, 3)
	serviceEndpoints := endpoints(3, 4, 5)
	transactionID := TransactionIDGenerate(AccountID{Account: 324})

	transaction, err := NewNodeUpdateTransaction().
		SetTransactionID(transactionID).
		SetNodeID(1).
		SetNodeAccountIDs(nodeAccountID).
		SetAccountID(stackedAccountID).
		SetAdminKey(key).
		SetTransactionMemo("").
		SetDescription("test").
		SetGossipEndpoints(gossipEndpoints).
		SetServiceEndpoints(serviceEndpoints).
		SetGossipCaCertificate([]byte{111}).
		SetGrpcCertificateHash(bytes.Repeat([]byte{222}, 48)).
		SetAssociatedRegisteredNodes([]uint64{1, 2}).
		SetTransactionValidDuration(60 * time.Second).
		Freeze()
	require.NoError(t, err)

	transaction.GetTransactionID()
	transaction.GetNodeAccountIDs()

	proto := transaction.build().GetNodeUpdate()
	require.Equal(t, proto.AccountId.String(), stackedAccountID._ToProtobuf().String())
	require.Equal(t, proto.Description.Value, "test")
	require.Equal(t, proto.GossipEndpoint[0], gossipEndpoints[0]._ToProtobuf())
	require.Equal(t, proto.ServiceEndpoint[0], serviceEndpoints[0]._ToProtobuf())
	require.Equal(t, proto.GossipCaCertificate.Value, []byte{111})
	require.Equal(t, proto.GrpcCertificateHash.Value, bytes.Repeat([]byte{222}, 48))
	require.Equal(t, proto.AdminKey, key._ToProtoKey())
	require.Equal(t, proto.NodeId, uint64(1))
	require.NotNil(t, proto.AssociatedRegisteredNodeList)
	require.Equal(t, []uint64{1, 2}, proto.AssociatedRegisteredNodeList.AssociatedRegisteredNode)
}

func TestUnitNodeUpdateTransactionCoverage(t *testing.T) {
	t.Parallel()

	checksum := "dmqui"
	account := AccountID{Account: 3, checksum: &checksum}
	nodeAccountID := []AccountID{{Account: 10}}
	transactionID := TransactionIDGenerate(AccountID{Account: 324})

	key, err := PrivateKeyGenerateEd25519()
	require.NoError(t, err)

	client, err := _NewMockClient()
	client.SetLedgerID(*NewLedgerIDTestnet())
	require.NoError(t, err)
	client.SetAutoValidateChecksums(true)

	trx, err := NewNodeUpdateTransaction().
		SetTransactionID(transactionID).
		SetNodeAccountIDs(nodeAccountID).
		SetAdminKey(key).
		SetNodeID(1).
		SetAccountID(account).
		SetMaxTransactionFee(NewHbar(3)).
		SetMaxRetry(3).
		SetMaxBackoff(time.Second * 30).
		SetMinBackoff(time.Second * 10).
		SetTransactionMemo("no").
		SetTransactionValidDuration(time.Second * 30).
		SetRegenerateTransactionID(false).
		Freeze()
	require.NoError(t, err)

	trx.validateNetworkOnIDs(client)
	_, err = trx.Schedule()
	require.NoError(t, err)
	trx.GetTransactionID()
	trx.GetNodeAccountIDs()
	trx.GetMaxRetry()
	trx.GetMaxTransactionFee()
	trx.GetMaxBackoff()
	trx.GetMinBackoff()
	trx.GetRegenerateTransactionID()
	byt, err := trx.ToBytes()
	require.NoError(t, err)
	txFromBytes, err := TransactionFromBytes(byt)
	require.NoError(t, err)
	sig, err := key.SignTransaction(trx)
	require.NoError(t, err)

	_, err = trx.GetTransactionHash()
	require.NoError(t, err)
	trx.GetMaxTransactionFee()
	trx.GetTransactionMemo()
	trx.GetRegenerateTransactionID()
	trx.GetAccountID()
	trx.GetDescription()
	trx.GetGossipEndpoints()
	trx.GetServiceEndpoints()
	trx.GetGossipCaCertificate()
	trx.GetGrpcCertificateHash()
	trx.GetAdminKey()
	trx.GetNodeID()
	trx.GetAssociatedRegisteredNodes()
	_, err = trx.GetSignatures()
	require.NoError(t, err)
	trx.getName()
	switch b := txFromBytes.(type) {
	case NodeUpdateTransaction:
		b.AddSignature(key.PublicKey(), sig)
	}
}

func TestUnitNodeUpdateTransactionFromToBytes(t *testing.T) {
	tx := NewNodeUpdateTransaction()

	txBytes, err := tx.ToBytes()
	require.NoError(t, err)

	txFromBytes, err := TransactionFromBytes(txBytes)
	require.NoError(t, err)

	assert.Equal(t, tx.buildProtoBody(), txFromBytes.(NodeUpdateTransaction).buildProtoBody())
}

func TestUnitNodeUpdateTransactionDeclineReward(t *testing.T) {
	t.Parallel()

	nodeAccountID := []AccountID{{Account: 10}}
	transactionID := TransactionIDGenerate(AccountID{Account: 324})

	// Test setting to true
	transaction, err := NewNodeUpdateTransaction().
		SetNodeID(0).
		SetTransactionID(transactionID).
		SetNodeAccountIDs(nodeAccountID).
		SetDeclineReward(true).
		Freeze()
	require.NoError(t, err)

	declineReward := transaction.GetDeclineReward()
	require.NotNil(t, declineReward)
	assert.True(t, *declineReward)

	proto := transaction.build().GetNodeUpdate()
	require.NotNil(t, proto.DeclineReward)
	assert.True(t, proto.DeclineReward.Value)

	// Test setting to false
	transaction2, err := NewNodeUpdateTransaction().
		SetNodeID(0).
		SetTransactionID(transactionID).
		SetNodeAccountIDs(nodeAccountID).
		SetDeclineReward(false).
		Freeze()
	require.NoError(t, err)

	declineReward2 := transaction2.GetDeclineReward()
	require.NotNil(t, declineReward2)
	assert.False(t, *declineReward2)

	proto2 := transaction2.build().GetNodeUpdate()
	require.NotNil(t, proto2.DeclineReward)
	assert.False(t, proto2.DeclineReward.Value)

	// Test not setting the field
	transaction3, err := NewNodeUpdateTransaction().
		SetNodeID(0).
		SetTransactionID(transactionID).
		SetNodeAccountIDs(nodeAccountID).
		Freeze()
	require.NoError(t, err)

	declineReward3 := transaction3.GetDeclineReward()
	assert.Nil(t, declineReward3)

	proto3 := transaction3.build().GetNodeUpdate()
	assert.Nil(t, proto3.DeclineReward)
}

func TestUnitNodeUpdateTransactionGrpcProxyEndpoint(t *testing.T) {
	t.Parallel()

	nodeAccountID := []AccountID{{Account: 10}}
	transactionID := TransactionIDGenerate(AccountID{Account: 324})

	proxyEndpoint := Endpoint{
		address: []byte{1, 2, 3, 4},
	}

	// Test setting an endpoint
	transaction, err := NewNodeUpdateTransaction().
		SetNodeID(0).
		SetTransactionID(transactionID).
		SetNodeAccountIDs(nodeAccountID).
		SetGrpcWebProxyEndpoint(proxyEndpoint).
		Freeze()
	require.NoError(t, err)

	gotEndpoint := transaction.GetGrpcWebProxyEndpoint()
	require.NotNil(t, gotEndpoint)
	assert.Equal(t, proxyEndpoint.address, gotEndpoint.address)

	proto := transaction.build().GetNodeUpdate()
	require.NotNil(t, proto.GrpcProxyEndpoint)
	assert.Equal(t, proxyEndpoint._ToProtobuf().String(), proto.GrpcProxyEndpoint.String())

	// Test not setting the endpoint
	transaction2, err := NewNodeUpdateTransaction().
		SetNodeID(0).
		SetTransactionID(transactionID).
		SetNodeAccountIDs(nodeAccountID).
		Freeze()
	require.NoError(t, err)

	gotEndpoint2 := transaction2.GetGrpcWebProxyEndpoint()
	assert.Nil(t, gotEndpoint2)

	proto2 := transaction2.build().GetNodeUpdate()
	assert.Nil(t, proto2.GrpcProxyEndpoint)
}

func TestUnitNodeUpdateTransactionFailsWenNodeIDIsNotSet(t *testing.T) {
	t.Parallel()

	nodeAccountID := []AccountID{{Account: 10}}
	transactionID := TransactionIDGenerate(AccountID{Account: 324})

	_, err := NewNodeUpdateTransaction().
		SetTransactionID(transactionID).
		SetNodeAccountIDs(nodeAccountID).
		Freeze()

	require.Error(t, err)
	assert.ErrorIs(t, errNodeIdIsRequired, err)
}

func TestUnitNodeUpdateTransactionAssociatedRegisteredNodesRoundTrip(t *testing.T) {
	t.Parallel()

	// Populated state
	tx := NewNodeUpdateTransaction().
		SetNodeID(1).
		SetAssociatedRegisteredNodes([]uint64{3, 4, 5})

	body := tx.buildProtoBody()
	pbBody := &services.TransactionBody{
		Data: &services.TransactionBody_NodeUpdate{
			NodeUpdate: body,
		},
	}
	restored := _NodeUpdateTransactionFromProtobuf(*tx.Transaction, pbBody)
	assert.NotNil(t, restored.GetAssociatedRegisteredNodes())
	assert.Equal(t, []uint64{3, 4, 5}, *restored.GetAssociatedRegisteredNodes())

	// Empty state (clear)
	tx2 := NewNodeUpdateTransaction().SetNodeID(1)
	tx2.ClearAssociatedRegisteredNodes()

	body2 := tx2.buildProtoBody()
	pbBody2 := &services.TransactionBody{
		Data: &services.TransactionBody_NodeUpdate{
			NodeUpdate: body2,
		},
	}
	restored2 := _NodeUpdateTransactionFromProtobuf(*tx2.Transaction, pbBody2)
	assert.NotNil(t, restored2.GetAssociatedRegisteredNodes())
	assert.Empty(t, *restored2.GetAssociatedRegisteredNodes())

	// Nil state (preserve)
	tx3 := NewNodeUpdateTransaction().SetNodeID(1)
	body3 := tx3.buildProtoBody()
	pbBody3 := &services.TransactionBody{
		Data: &services.TransactionBody_NodeUpdate{
			NodeUpdate: body3,
		},
	}
	restored3 := _NodeUpdateTransactionFromProtobuf(*tx3.Transaction, pbBody3)
	assert.Nil(t, restored3.GetAssociatedRegisteredNodes())
}

func TestUnitNodeUpdateTransactionGrpcCertificateHashValidation(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		hash    []byte
		wantErr bool
	}{
		{name: "nil allowed", hash: nil, wantErr: false},
		{name: "empty allowed", hash: []byte{}, wantErr: false},
		{name: "valid 48 bytes", hash: bytes.Repeat([]byte{0xab}, 48), wantErr: false},
		{name: "1 byte rejected", hash: []byte{0xde}, wantErr: true},
		{name: "32 byte sha256 rejected", hash: make([]byte, 32), wantErr: true},
		{name: "49 bytes rejected", hash: make([]byte, 49), wantErr: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			tx := NewNodeUpdateTransaction().
				SetTransactionID(TransactionIDGenerate(AccountID{Account: 324})).
				SetNodeAccountIDs([]AccountID{{Account: 10}}).
				SetNodeID(1)
			if tc.hash != nil {
				tx.SetGrpcCertificateHash(tc.hash)
			}
			_, err := tx.Freeze()
			if tc.wantErr {
				require.ErrorIs(t, err, errGrpcCertificateHashInvalidLength)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
