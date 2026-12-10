package methods

// SPDX-License-Identifier: Apache-2.0

import (
	"context"
	"encoding/hex"
	"errors"
	"strconv"

	"github.com/hiero-ledger/hiero-sdk-go/tck/param"
	"github.com/hiero-ledger/hiero-sdk-go/tck/response"
	"github.com/hiero-ledger/hiero-sdk-go/tck/utils"
	hiero "github.com/hiero-ledger/hiero-sdk-go/v2/sdk"
)

type NodeService struct {
	sdkService *SDKService
}

func (n *NodeService) SetSdkService(service *SDKService) {
	n.sdkService = service
}

// CreateNode jRPC method for createNode
func (n *NodeService) CreateNode(_ context.Context, params param.CreateNodeParams) (*response.NodeResponse, error) {
	transaction := hiero.NewNodeCreateTransaction().SetGrpcDeadline(&threeSecondsDuration)

	if err := utils.SetAccountIDIfPresent(params.AccountId, transaction.SetAccountID); err != nil {
		return nil, err
	}

	if params.Description != nil {
		transaction.SetDescription(*params.Description)
	}

	if params.GossipEndpoints != nil {
		for _, endpointParam := range *params.GossipEndpoints {
			endpoint, err := convertEndpointParam(endpointParam)
			if err != nil {
				return nil, err
			}
			transaction.AddGossipEndpoint(endpoint)
		}
	}

	if params.ServiceEndpoints != nil {
		for _, endpointParam := range *params.ServiceEndpoints {
			endpoint, err := convertEndpointParam(endpointParam)
			if err != nil {
				return nil, err
			}
			transaction.AddServiceEndpoint(endpoint)
		}
	}

	if params.GossipCaCertificate != nil {
		certBytes, err := hex.DecodeString(*params.GossipCaCertificate)
		if err != nil {
			return nil, err
		}
		transaction.SetGossipCaCertificate(certBytes)
	}

	if params.GrpcCertificateHash != nil {
		hashBytes, err := hex.DecodeString(*params.GrpcCertificateHash)
		if err != nil {
			return nil, err
		}
		transaction.SetGrpcCertificateHash(hashBytes)
	}

	if err := utils.SetKeyIfPresent(params.AdminKey, transaction.SetAdminKey); err != nil {
		return nil, err
	}

	if params.DeclineReward != nil {
		transaction.SetDeclineReward(*params.DeclineReward)
	}

	if params.GrpcWebProxyEndpoint != nil {
		endpoint, err := convertEndpointParam(*params.GrpcWebProxyEndpoint)
		if err != nil {
			return nil, err
		}
		transaction.SetGrpcWebProxyEndpoint(endpoint)
	}

	if params.CommonTransactionParams != nil {
		err := params.CommonTransactionParams.FillOutTransaction(transaction, n.sdkService.GetClient(params.SessionId))
		if err != nil {
			return nil, err
		}
	}

	txResponse, err := transaction.Execute(n.sdkService.GetClient(params.SessionId))
	if err != nil {
		return nil, err
	}

	receipt, err := txResponse.SetValidateStatus(true).GetReceipt(n.sdkService.GetClient(params.SessionId))
	if err != nil {
		return nil, err
	}

	var nodeId = strconv.FormatUint(receipt.NodeID, 10)

	return &response.NodeResponse{NodeId: nodeId, Status: receipt.Status.String()}, nil
}

func (n *NodeService) UpdateNode(_ context.Context, params param.UpdateNodeParams) (*response.NodeResponse, error) {
	transaction := hiero.NewNodeUpdateTransaction().SetGrpcDeadline(&threeSecondsDuration)

	if params.NodeId != nil {
		nodeId, err := strconv.ParseUint(*params.NodeId, 10, 64)
		if err != nil {
			return nil, err
		}
		transaction.SetNodeID(nodeId)
	}

	if err := utils.SetAccountIDIfPresent(params.AccountId, transaction.SetAccountID); err != nil {
		return nil, err
	}

	if params.Description != nil {
		transaction.SetDescription(*params.Description)
	}

	if params.GossipEndpoints != nil {
		if len(*params.GossipEndpoints) == 0 {
			return nil, errors.New("gossip endpoints must not be empty")
		}
		for _, endpointParam := range *params.GossipEndpoints {
			endpoint, err := convertEndpointParam(endpointParam)
			if err != nil {
				return nil, err
			}
			transaction.AddGossipEndpoint(endpoint)
		}
	}

	if params.ServiceEndpoints != nil {
		if len(*params.ServiceEndpoints) == 0 {
			return nil, errors.New("service endpoints must not be empty")
		}
		for _, endpointParam := range *params.ServiceEndpoints {
			endpoint, err := convertEndpointParam(endpointParam)
			if err != nil {
				return nil, err
			}
			transaction.AddServiceEndpoint(endpoint)
		}
	}

	if params.GossipCaCertificate != nil {
		certBytes, err := hex.DecodeString(*params.GossipCaCertificate)
		if err != nil {
			return nil, err
		}
		transaction.SetGossipCaCertificate(certBytes)
	}

	if params.GrpcCertificateHash != nil {
		hashBytes, err := hex.DecodeString(*params.GrpcCertificateHash)
		if err != nil {
			return nil, err
		}
		transaction.SetGrpcCertificateHash(hashBytes)
	}

	if err := utils.SetKeyIfPresent(params.AdminKey, transaction.SetAdminKey); err != nil {
		return nil, err
	}

	if params.DeclineReward != nil {
		transaction.SetDeclineReward(*params.DeclineReward)
	}

	if params.GrpcWebProxyEndpoint != nil {
		endpoint, err := convertEndpointParam(*params.GrpcWebProxyEndpoint)
		if err != nil {
			return nil, err
		}
		transaction.SetGrpcWebProxyEndpoint(endpoint)
	}

	if params.CommonTransactionParams != nil {
		err := params.CommonTransactionParams.FillOutTransaction(transaction, n.sdkService.GetClient(params.SessionId))
		if err != nil {
			return nil, err
		}
	}

	txResponse, err := transaction.Execute(n.sdkService.GetClient(params.SessionId))
	if err != nil {
		return nil, err
	}

	receipt, err := txResponse.SetValidateStatus(true).GetReceipt(n.sdkService.GetClient(params.SessionId))
	if err != nil {
		return nil, err
	}

	var nodeId = strconv.FormatUint(receipt.NodeID, 10)

	return &response.NodeResponse{NodeId: nodeId, Status: receipt.Status.String()}, nil
}

func (n *NodeService) DeleteNode(_ context.Context, params param.DeleteNodeParams) (*response.NodeResponse, error) {
	transaction := hiero.NewNodeDeleteTransaction().SetGrpcDeadline(&threeSecondsDuration)

	if params.NodeId != nil {
		nodeId, err := strconv.ParseUint(*params.NodeId, 10, 64)
		if err != nil {
			return nil, err
		}
		transaction.SetNodeID(nodeId)
	}

	if params.CommonTransactionParams != nil {
		err := params.CommonTransactionParams.FillOutTransaction(transaction, n.sdkService.GetClient(params.SessionId))
		if err != nil {
			return nil, err
		}
	}

	txResponse, err := transaction.Execute(n.sdkService.GetClient(params.SessionId))
	if err != nil {
		return nil, err
	}

	receipt, err := txResponse.SetValidateStatus(true).GetReceipt(n.sdkService.GetClient(params.SessionId))
	if err != nil {
		return nil, err
	}

	return &response.NodeResponse{Status: receipt.Status.String()}, nil
}

func convertEndpointParam(endpointParam param.EndpointParams) (hiero.Endpoint, error) {
	endpoint := hiero.Endpoint{}

	if endpointParam.Address != nil {
		decoded, err := hex.DecodeString(*endpointParam.Address)
		if err != nil {
			return endpoint, err
		}
		endpoint.SetAddress(decoded)
	}

	if endpointParam.Port != nil {
		endpoint.SetPort(*endpointParam.Port)
	}

	if endpointParam.DomainName != nil {
		endpoint.SetDomainName(*endpointParam.DomainName)
	}

	return endpoint, nil
}

// GetAddressBook jRPC method for getAddressBook
func (n *NodeService) GetAddressBook(_ context.Context, params param.AddressBookQueryParams) (*response.AddressBookQueryResponse, error) {
	query := hiero.NewAddressBookQuery()

	if params.FileId != nil {
		fileId, err := hiero.FileIDFromString(*params.FileId)
		if err != nil {
			return nil, err
		}
		query.SetFileID(fileId)
	}

	if params.Limit != nil {
		query.SetLimit(*params.Limit)
	}

	addressBook, err := query.Execute(n.sdkService.GetClient(params.SessionId))
	if err != nil {
		return nil, err
	}

	nodeAddresses := make([]response.NodeAddress, 0, len(addressBook.NodeAddresses))

	for _, address := range addressBook.NodeAddresses {
		endpoints := make([]response.ServiceEndpoint, 0, len(address.Addresses))
		for _, endpoint := range address.Addresses {
			endpoints = append(endpoints, response.ServiceEndpoint{
				IpAddressV4: hex.EncodeToString(endpoint.GetAddress()),
				Port:        endpoint.GetPort(),
				DomainName:  endpoint.GetDomainName(),
			})
		}

		nodeAddress := response.NodeAddress{
			NodeId:           address.NodeID,
			ServiceEndpoints: endpoints,
			RsaPublicKey:     address.PublicKey,
			NodeCertHash:     string(address.CertHash),
			Description:      address.Description,
		}

		if address.AccountID != nil {
			accountId := address.AccountID.String()
			nodeAddress.AccountId = &accountId
		}

		nodeAddresses = append(nodeAddresses, nodeAddress)
	}

	return &response.AddressBookQueryResponse{
		NodeAddresses: nodeAddresses,
	}, nil
}
