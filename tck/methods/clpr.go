package methods

// SPDX-License-Identifier: Apache-2.0

import (
	"context"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/hiero-ledger/hiero-sdk-go/tck/param"
	"github.com/hiero-ledger/hiero-sdk-go/tck/response"
	hiero "github.com/hiero-ledger/hiero-sdk-go/v2/sdk"
)

func (s *SDKService) GetClprLedgerConfiguration(_ context.Context, params param.ClprProofQueryParams) (response.ClprLedgerConfiguration, error) {
	query := hiero.NewClprGetLedgerConfigurationQuery().SetGrpcDeadline(&threeSecondsDuration)
	if err := applyClprQueryPayment(&query.Query, params); err != nil {
		return response.ClprLedgerConfiguration{}, err
	}
	info, err := query.Execute(s.GetClient(params.SessionId))
	if err != nil {
		return response.ClprLedgerConfiguration{}, err
	}
	return response.ClprLedgerConfiguration{
		ProtocolVersion: info.ProtocolVersion, ChainID: info.ChainID, Timestamp: clprTimestamp(info.Timestamp),
		ServiceAddress: hex.EncodeToString(info.ServiceAddress), InitialTrustAnchor: hex.EncodeToString(info.InitialTrustAnchor),
		InitialTrustAnchorID:    hex.EncodeToString(info.InitialTrustAnchorID),
		ConfigurationStateProof: hex.EncodeToString(info.ConfigurationStateProof),
		Throttles: response.ClprThrottles{
			MaxMessagesPerBundle: info.Throttles.MaxMessagesPerBundle, MaxMessagePayloadBytes: info.Throttles.MaxMessagePayloadBytes,
			MaxGasPerMessage: strconv.FormatUint(info.Throttles.MaxGasPerMessage, 10), MaxQueueDepth: info.Throttles.MaxQueueDepth,
			MaxSyncBytes: strconv.FormatUint(info.Throttles.MaxSyncBytes, 10), MaxLocalEndpoints: info.Throttles.MaxLocalEndpoints,
			MaxPeerEndpoints: info.Throttles.MaxPeerEndpoints,
		},
	}, nil
}

func (s *SDKService) GetClprEndpointManifest(_ context.Context, params param.ClprProofQueryParams) (response.ClprEndpointManifest, error) {
	query := hiero.NewClprGetEndpointManifestQuery().SetForManifestRecovery(params.ForManifestRecovery).SetGrpcDeadline(&threeSecondsDuration)
	if err := applyClprQueryPayment(&query.Query, params); err != nil {
		return response.ClprEndpointManifest{}, err
	}
	info, err := query.Execute(s.GetClient(params.SessionId))
	if err != nil {
		return response.ClprEndpointManifest{}, err
	}

	endpoints := make([]response.ClprEndpoint, 0, len(info.Endpoints))
	for _, endpoint := range info.Endpoints {
		endpoints = append(endpoints, response.ClprEndpoint{
			ServiceEndpoint: response.ClprServiceEndpoint{IPAddress: endpoint.ServiceEndpoint.IPAddress, Port: endpoint.ServiceEndpoint.Port},
			TLSCertificate:  hex.EncodeToString(endpoint.TLSCertificate),
			AccountID:       hex.EncodeToString(endpoint.AccountID),
		})
	}
	return response.ClprEndpointManifest{
		Version: strconv.FormatUint(info.Version, 10), ServiceAddress: hex.EncodeToString(info.ServiceAddress),
		Endpoints: endpoints, ManifestStateProof: hex.EncodeToString(info.ManifestStateProof),
	}, nil
}

func applyClprQueryPayment(query *hiero.Query, params param.ClprProofQueryParams) error {
	if params.QueryPayment != nil {
		payment, err := clprTinybars("queryPayment", *params.QueryPayment)
		if err != nil {
			return err
		}
		query.SetQueryPayment(payment)
	}
	if params.MaxQueryPayment != nil {
		max, err := clprTinybars("maxQueryPayment", *params.MaxQueryPayment)
		if err != nil {
			return err
		}
		query.SetMaxQueryPayment(max)
	}
	return nil
}

func clprTinybars(field, value string) (hiero.Hbar, error) {
	tinybars, err := strconv.ParseUint(value, 10, 63)
	if err != nil {
		return hiero.Hbar{}, fmt.Errorf("%s must be a non-negative tinybar amount in signed 64-bit range: %w", field, err)
	}
	return hiero.HbarFromTinybar(int64(tinybars)), nil
}

func (s *SDKService) GetMirrorNodeClprChannel(_ context.Context, params param.ClprMirrorQueryParams) (response.MirrorNodeClprChannel, error) {
	channelID, err := clprID("channelId", params.ChannelID)
	if err != nil {
		return response.MirrorNodeClprChannel{}, err
	}
	info, err := hiero.NewMirrorNodeClprChannelQuery().SetChannelID(channelID).Execute(s.GetClient(params.SessionId))
	if err != nil {
		return response.MirrorNodeClprChannel{}, err
	}

	return response.MirrorNodeClprChannel{
		ChannelID: hex.EncodeToString(info.ChannelID), ChainID: info.ChainID, Status: info.Status.String(),
		VerifierContractID:  clprContractID(info.VerifierContractID),
		VerifierFingerprint: clprNullableHex(info.VerifierFingerprint), TrustAnchorID: clprNullableHex(info.TrustAnchorID),
		NextMessageID: strconv.FormatUint(info.NextMessageID, 10), AckedMessageID: strconv.FormatUint(info.AckedMessageID, 10),
		ReceivedMessageID: strconv.FormatUint(info.ReceivedMessageID, 10),
		CreatedTimestamp:  clprTimestamp(info.CreatedTimestamp), ModifiedTimestamp: clprTimestamp(info.ModifiedTimestamp),
	}, nil
}

func (s *SDKService) GetMirrorNodeClprConnector(_ context.Context, params param.ClprMirrorQueryParams) (response.MirrorNodeClprConnector, error) {
	channelID, err := clprID("channelId", params.ChannelID)
	if err != nil {
		return response.MirrorNodeClprConnector{}, err
	}
	connectorID, err := clprID("connectorId", params.ConnectorID)
	if err != nil {
		return response.MirrorNodeClprConnector{}, err
	}
	info, err := hiero.NewMirrorNodeClprConnectorQuery().SetChannelID(channelID).SetConnectorID(connectorID).Execute(s.GetClient(params.SessionId))
	if err != nil {
		return response.MirrorNodeClprConnector{}, err
	}
	key, err := hiero.KeyToBytes(info.AdminKey)
	if err != nil {
		return response.MirrorNodeClprConnector{}, err
	}
	return response.MirrorNodeClprConnector{
		ChannelID: hex.EncodeToString(info.ChannelID), ConnectorID: hex.EncodeToString(info.ConnectorID),
		ConnectorContractID:  clprContractID(info.ConnectorContractID),
		AdminKey:             response.MirrorClprKey{Type: "ProtobufEncoded", Key: hex.EncodeToString(key)},
		LockedStake:          strconv.FormatInt(info.LockedStake.AsTinybar(), 10),
		InFlightMessageCount: strconv.FormatUint(info.InFlightMessageCount, 10), SlashCount: strconv.FormatUint(info.SlashCount, 10),
		CreatedTimestamp: clprTimestamp(info.CreatedTimestamp),
	}, nil
}

func clprTimestamp(value time.Time) string {
	return fmt.Sprintf("%d.%09d", value.Unix(), value.Nanosecond())
}

func clprContractID(contract *hiero.ContractID) *string {
	if contract == nil {
		return nil
	}
	value := contract.String()
	return &value
}

func clprNullableHex(value []byte) *string {
	if value == nil {
		return nil
	}
	encoded := hex.EncodeToString(value)
	return &encoded
}

func clprID(field, text string) ([]byte, error) {
	decoded, err := hex.DecodeString(text)
	if err != nil || len(decoded) != 32 || text != strings.ToLower(text) {
		return nil, fmt.Errorf("%s must be a lowercase 32-byte hex string", field)
	}
	return decoded, nil
}
