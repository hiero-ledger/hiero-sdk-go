//go:build all || unit

package hiero

// SPDX-License-Identifier: Apache-2.0

import (
	"testing"
	"time"

	"github.com/hiero-ledger/hiero-sdk-go/v2/proto/services"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testContractId = ContractID{Contract: 5}
var testExpirationTime = time.Now().Add(24 * time.Hour)
var testFileId = FileID{File: 3}
var testTrxValidDuration = 24 * time.Hour

func TestUnitSystemDeleteTransactionFromProtobuf(t *testing.T) {
	t.Parallel()

	trx, trxBody := _CreateProtoBufTrxBody()
	sysDeleteTrx := _SystemDeleteTransactionFromProtobuf(trx, trxBody)
	require.NotNil(t, sysDeleteTrx)
	require.Equal(t, "memo", sysDeleteTrx.memo)
	require.Equal(t, uint64(5), sysDeleteTrx.transactionFee)
	require.Equal(t, uint64(10), sysDeleteTrx.defaultMaxTransactionFee)
}

func TestUnitSystemDeleteTrxGettersAndSetters(t *testing.T) {
	t.Parallel()
	deleteTrx := _SetupSystemDeleteTrx()

	// The helper sets the contract ID first and the file ID last, so only the file ID remains set.
	require.Equal(t, ContractID{}, deleteTrx.GetContractID())
	require.Equal(t, testExpirationTime.Unix(), deleteTrx.GetExpirationTime())
	require.Equal(t, testFileId, deleteTrx.GetFileID())
	require.Equal(t, testTrxValidDuration, deleteTrx.GetTransactionValidDuration())
}

func TestUnitSystemDeleteTrxIDOneofSettersClearOpposingID(t *testing.T) {
	t.Parallel()

	deleteTrx := NewSystemDeleteTransaction().SetFileID(testFileId).SetContractID(testContractId)
	require.Equal(t, testContractId, deleteTrx.GetContractID())
	require.Equal(t, FileID{}, deleteTrx.GetFileID())

	body := deleteTrx.buildProtoBody()
	require.Nil(t, body.GetFileID())
	require.Equal(t, testContractId._ToProtobuf(), body.GetContractID())

	deleteTrx = NewSystemDeleteTransaction().SetContractID(testContractId).SetFileID(testFileId)
	require.Equal(t, testFileId, deleteTrx.GetFileID())
	require.Equal(t, ContractID{}, deleteTrx.GetContractID())

	body = deleteTrx.buildProtoBody()
	require.Nil(t, body.GetContractID())
	require.Equal(t, testFileId._ToProtobuf(), body.GetFileID())
}

func TestUnitSystemDeleteTrxValidateNetworkOnIDs(t *testing.T) {
	t.Parallel()
	deleteTrx := _SetupSystemDeleteTrx()
	client, err := _NewMockClient()
	client.SetLedgerID(*NewLedgerIDTestnet())
	require.NoError(t, err)

	error := deleteTrx.validateNetworkOnIDs(client)
	require.NoError(t, error)
}

func TestUnitSystemDeleteTrxBuild(t *testing.T) {
	t.Parallel()
	deleteTrx := _SetupSystemDeleteTrx()

	trxBody := deleteTrx.build()

	require.NotNil(t, trxBody)
	require.Equal(t, "memo", trxBody.Memo)
	require.Equal(t, uint64(0), trxBody.TransactionFee)
	require.Equal(t, int64(testTrxValidDuration.Seconds()), trxBody.TransactionValidDuration.Seconds)
}

func TestUnitSystemConstructNewScheduleDeleteTransactionProtobuf(t *testing.T) {
	t.Parallel()
	deleteTrx := _SetupSystemUndeleteTrx()

	protoBody, err := deleteTrx.buildScheduled()
	require.NoError(t, err)
	require.NotNil(t, protoBody)
	require.Equal(t, "memo", protoBody.Memo)
	require.Equal(t, uint64(0), protoBody.TransactionFee)
}

func _CreateProtoBufTrxBody() (Transaction[*SystemDeleteTransaction], *services.TransactionBody) {
	transaction := Transaction[*SystemDeleteTransaction]{BaseTransaction: &BaseTransaction{transactionFee: 5, memo: "memo", defaultMaxTransactionFee: 10}}
	transactionBody := &services.TransactionBody{
		Data: &services.TransactionBody_SystemDelete{SystemDelete: &services.SystemDeleteTransactionBody{ExpirationTime: &services.TimestampSeconds{Seconds: 100}}}}

	return transaction, transactionBody
}

func _SetupSystemDeleteTrx() *SystemDeleteTransaction {

	return NewSystemDeleteTransaction().
		SetContractID(testContractId).
		SetExpirationTime(testExpirationTime).
		SetFileID(testFileId).
		SetTransactionValidDuration(testTrxValidDuration).
		SetTransactionMemo("memo")
}
func TestUnitSystemDeleteTransactionFromToBytes(t *testing.T) {
	tx := NewSystemDeleteTransaction()

	txBytes, err := tx.ToBytes()
	require.NoError(t, err)

	txFromBytes, err := TransactionFromBytes(txBytes)
	require.NoError(t, err)

	assert.Equal(t, tx.buildProtoBody(), txFromBytes.(SystemDeleteTransaction).buildProtoBody())
}
