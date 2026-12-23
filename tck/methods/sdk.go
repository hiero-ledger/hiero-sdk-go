package methods

// SPDX-License-Identifier: Apache-2.0

import (
	"context"

	"github.com/hiero-ledger/hiero-sdk-go/tck/param"
	"github.com/hiero-ledger/hiero-sdk-go/tck/response"
	"github.com/hiero-ledger/hiero-sdk-go/tck/utils"
	hiero "github.com/hiero-ledger/hiero-sdk-go/v2/sdk"
)

const statusSuccess = "SUCCESS"

type SDKService struct {
	clients *utils.SafeClientMap
}

func NewSdkService() *SDKService {
	return &SDKService{
		clients: utils.NewSafeClientMap(),
	}
}

func (s *SDKService) GetClient(sessionId string) *hiero.Client {
	return s.clients.Get(sessionId)
}

// Setup function for the SDK
func (s *SDKService) Setup(_ context.Context, params param.SetupParams) (response.SetupResponse, error) {
	// Validate before any client exists, so a rejected setup leaves nothing open.
	var mirrorRestBaseURL string
	if params.MirrorNodeRestUrl != nil {
		baseURL, err := parseMirrorNodeRestURL(*params.MirrorNodeRestUrl)
		if err != nil {
			return response.SetupResponse{}, err
		}
		mirrorRestBaseURL = baseURL
	}

	var clientType string
	var client *hiero.Client

	if params.NodeIp != nil && params.NodeAccountId != nil && params.MirrorNetworkIp != nil {
		// Custom client setup
		nodeId, err := hiero.AccountIDFromString(*params.NodeAccountId)
		if err != nil {
			return response.SetupResponse{}, err
		}
		node := map[string]hiero.AccountID{
			*params.NodeIp: nodeId,
		}
		client = hiero.ClientForNetwork(node)
		clientType = "custom"
		client.SetMirrorNetwork([]string{*params.MirrorNetworkIp})
	} else {
		// Default to testnet
		client = hiero.ClientForTestnet()
		clientType = "testnet"
	}

	// Set operator (adjustments may be needed based on the Hiero SDK)
	operatorId, _ := hiero.AccountIDFromString(params.OperatorAccountId)
	operatorKey, _ := hiero.PrivateKeyFromString(params.OperatorPrivateKey)
	client.SetOperator(operatorId, operatorKey)
	if mirrorRestBaseURL != "" {
		applyMirrorNodeRestURL(client, mirrorRestBaseURL)
	}

	// Setup replaces any client the session already has, so close the transport injected into it.
	closeMirrorNodeRestURL(s.clients.Get(params.SessionId))
	s.clients.Set(params.SessionId, client)

	return response.SetupResponse{
		Message: "Successfully setup " + clientType + " client.",
		Status:  statusSuccess,
	}, nil
}

func (s *SDKService) SetOperator(_ context.Context, params param.SetupParams) response.SetupResponse {
	client := s.clients.Get(params.SessionId)
	operatorId, _ := hiero.AccountIDFromString(params.OperatorAccountId)
	operatorKey, _ := hiero.PrivateKeyFromString(params.OperatorPrivateKey)
	client.SetOperator(operatorId, operatorKey)
	return response.SetupResponse{
		Status: statusSuccess,
	}
}

// Ping jRPC method for ping
func (s *SDKService) Ping(_ context.Context, params param.PingParams) (*response.PingResponse, error) {
	if params.NodeAccountId == nil {
		return nil, response.NewInternalError("nodeAccountId is required")
	}
	nodeID, err := hiero.AccountIDFromString(*params.NodeAccountId)
	if err != nil {
		return nil, err
	}
	if err := s.clients.Get(params.SessionId).Ping(nodeID); err != nil {
		return nil, err
	}
	return &response.PingResponse{
		Message: "Successfully pinged node " + *params.NodeAccountId + ".",
		Status:  statusSuccess,
	}, nil
}

// PingAll probes every node of the session client's network in turn and returns the first failed
// probe as an error. Client.PingAll sends the same probes but discards their errors.
func (s *SDKService) PingAll(_ context.Context, params param.BaseParams) (*response.PingResponse, error) {
	client := s.clients.Get(params.SessionId)
	for _, nodeID := range client.GetNetwork() {
		if err := client.Ping(nodeID); err != nil {
			return nil, err
		}
	}
	return &response.PingResponse{
		Message: "Successfully pinged all nodes.",
		Status:  statusSuccess,
	}, nil
}

// Reset function for the SDK
func (s *SDKService) Reset(_ context.Context, params param.BaseParams) response.SetupResponse {
	closeMirrorNodeRestURL(s.clients.Get(params.SessionId))
	s.clients.Delete(params.SessionId)
	return response.SetupResponse{
		Status: statusSuccess,
	}
}
