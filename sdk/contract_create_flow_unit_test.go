//go:build all || unit

package hiero

// SPDX-License-Identifier: Apache-2.0

import (
	"bytes"
	"sync"
	"testing"

	"github.com/hiero-ledger/hiero-sdk-go/v2/proto/services"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
)

func TestUnitContractCreateFlowTemporaryFileCleanup(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name     string
		size     int
		precheck services.ResponseCodeEnum
	}{
		{"small", 3, services.ResponseCodeEnum_OK},
		{"chunked", 6145, services.ResponseCodeEnum_OK},
		{"delete fails", 3, services.ResponseCodeEnum_INVALID_SIGNATURE},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			fileID := &services.FileID{ShardNum: 1, RealmNum: 2, FileNum: 3456}
			var mu sync.Mutex
			var contractID *services.TransactionID
			var deletedID *services.FileID
			var decodeErr error
			call := func(request *services.Transaction) *services.TransactionResponse {
				mu.Lock()
				defer mu.Unlock()
				signed := &services.SignedTransaction{}
				body := &services.TransactionBody{}
				if err := proto.Unmarshal(request.GetSignedTransactionBytes(), signed); err != nil {
					decodeErr = err
				}
				if err := proto.Unmarshal(signed.GetBodyBytes(), body); err != nil {
					decodeErr = err
				}
				if body.GetContractCreateInstance() != nil {
					contractID = body.GetTransactionID()
				}
				if deletion := body.GetFileDelete(); deletion != nil {
					deletedID = deletion.GetFileID()
					return &services.TransactionResponse{NodeTransactionPrecheckCode: test.precheck}
				}
				return &services.TransactionResponse{NodeTransactionPrecheckCode: services.ResponseCodeEnum_OK}
			}
			fileReceipt := &services.Response{Response: &services.Response_TransactionGetReceipt{
				TransactionGetReceipt: &services.TransactionGetReceiptResponse{
					Header:  &services.ResponseHeader{NodeTransactionPrecheckCode: services.ResponseCodeEnum_OK},
					Receipt: &services.TransactionReceipt{Status: services.ResponseCodeEnum_SUCCESS, FileID: fileID},
				},
			}}
			receipt := &services.Response{Response: &services.Response_TransactionGetReceipt{
				TransactionGetReceipt: &services.TransactionGetReceiptResponse{
					Header:  &services.ResponseHeader{NodeTransactionPrecheckCode: services.ResponseCodeEnum_OK},
					Receipt: &services.TransactionReceipt{Status: services.ResponseCodeEnum_SUCCESS},
				},
			}}
			steps := []interface{}{call, fileReceipt}
			if test.size > 2048 {
				for range 3 {
					steps = append(steps, call, receipt)
				}
				steps = append(steps, receipt)
			}
			steps = append(steps, call, receipt, call)
			client, server := NewMockClientAndServer([][]interface{}{steps})
			defer server.Close()
			defer client.Close()
			client.SetMaxAttempts(1)
			response, err := NewContractCreateFlow().
				SetBytecode(bytes.Repeat([]byte{7}, test.size)).
				SetGas(100000).
				SetNodeAccountIDs([]AccountID{{Account: 3}}).
				Execute(client)
			mu.Lock()
			defer mu.Unlock()
			require.NoError(t, err)
			require.NoError(t, decodeErr)
			require.True(t, proto.Equal(fileID, deletedID), "temporary bytecode file must be deleted")
			require.NotNil(t, contractID)
			require.True(t, proto.Equal(contractID, response.TransactionID._ToProtobuf()), "successful deployment response must be retained")
		})
	}
}
