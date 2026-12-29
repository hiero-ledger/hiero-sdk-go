package methods

// SPDX-License-Identifier: Apache-2.0

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/hiero-ledger/hiero-sdk-go/tck/param"
	"github.com/hiero-ledger/hiero-sdk-go/tck/response"
	hiero "github.com/hiero-ledger/hiero-sdk-go/v2/sdk"
)

// ExecuteFeeEstimateQuery estimates fees without submitting the transaction.
func (s *SDKService) ExecuteFeeEstimateQuery(_ context.Context, p param.FeeEstimateQueryParams) (*response.FeeEstimateResponse, error) {
	mode := hiero.FeeEstimateModeIntrinsic
	if p.Mode != nil {
		switch *p.Mode {
		case "STATE":
			mode = hiero.FeeEstimateModeState
		case "INTRINSIC":
		default:
			return nil, errors.New("invalid mode, must be STATE or INTRINSIC")
		}
	}
	if p.HighVolumeThrottle < 0 || p.HighVolumeThrottle > 10000 {
		return nil, errors.New("highVolumeThrottle must be between 0 and 10000")
	}
	client := s.GetClient(p.SessionId)
	if client == nil {
		return nil, errors.New("unknown session")
	}
	tx, err := s.buildFeeTransaction(p)
	if err != nil {
		return nil, err
	}
	// Freeze the concrete transaction so the SDK creates every file or message chunk.
	if !tx.IsFrozen() {
		if _, err := hiero.TransactionFreezeWith(tx, client); err != nil {
			return nil, err
		}
	}
	estimate, err := hiero.NewFeeEstimateQuery().SetMode(mode).
		SetHighVolumeThrottle(uint16(p.HighVolumeThrottle)).SetTransaction(tx).Execute(client)
	if err != nil {
		return nil, err
	}
	return response.NewFeeEstimateResponse(estimate), nil
}

type feeTransaction interface {
	hiero.TransactionInterface
	IsFrozen() bool
}

func (s *SDKService) buildFeeTransaction(p param.FeeEstimateQueryParams) (feeTransaction, error) {
	switch p.TransactionType {
	case "AccountCreate":
		return buildEstimate(p, (&AccountService{sdkService: s}).buildCreateAccount)
	case "TransferCrypto":
		return buildEstimate(p, (&AccountService{sdkService: s}).buildTransferCrypto)
	case "TokenCreate":
		return buildEstimate(p, (&TokenService{sdkService: s}).buildCreateToken)
	case "TokenMint":
		return buildEstimate(p, (&TokenService{sdkService: s}).buildMintToken)
	case "TopicCreate":
		return buildEstimate(p, (&TopicService{sdkService: s}).buildCreateTopic)
	case "TopicMessageSubmit":
		return buildEstimate(p, (&TopicService{sdkService: s}).buildSubmitTopicMessage)
	case "ContractCreate":
		return buildEstimate(p, (&ContractService{sdkService: s}).buildCreateContract)
	case "FileCreate":
		return buildEstimate(p, (&FileService{sdkService: s}).buildCreateFile)
	case "FileAppend":
		return buildEstimate(p, (&FileService{sdkService: s}).buildAppendFile)
	case "":
		return nil, errors.New("transactionType is required")
	default:
		return nil, errors.New("unsupported transactionType")
	}
}

func buildEstimate[P any, T feeTransaction, Ptr interface {
	*P
	SetSessionID(string)
}](
	query param.FeeEstimateQueryParams, build func(P) (T, error),
) (feeTransaction, error) {
	var params P
	if len(query.TransactionParams) != 0 {
		if err := json.Unmarshal(query.TransactionParams, &params); err != nil {
			return nil, err
		}
	}
	Ptr(&params).SetSessionID(query.SessionId)
	return build(params)
}
