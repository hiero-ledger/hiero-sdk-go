package response

// SPDX-License-Identifier: Apache-2.0

type ClprThrottles struct {
	MaxMessagesPerBundle   uint32 `json:"maxMessagesPerBundle"`
	MaxMessagePayloadBytes uint32 `json:"maxMessagePayloadBytes"`
	MaxGasPerMessage       string `json:"maxGasPerMessage"`
	MaxQueueDepth          uint32 `json:"maxQueueDepth"`
	MaxSyncBytes           string `json:"maxSyncBytes"`
	MaxLocalEndpoints      uint32 `json:"maxLocalEndpoints"`
	MaxPeerEndpoints       uint32 `json:"maxPeerEndpoints"`
}

type ClprLedgerConfiguration struct {
	ProtocolVersion         uint32        `json:"protocolVersion"`
	ChainID                 string        `json:"chainId"`
	Timestamp               string        `json:"timestamp"`
	ServiceAddress          string        `json:"serviceAddress"`
	InitialTrustAnchor      string        `json:"initialTrustAnchor"`
	InitialTrustAnchorID    string        `json:"initialTrustAnchorId"`
	ConfigurationStateProof string        `json:"configurationStateProof"`
	Throttles               ClprThrottles `json:"throttles"`
}

type ClprServiceEndpoint struct {
	IPAddress string `json:"ipAddress"`
	Port      uint32 `json:"port"`
}

type ClprEndpoint struct {
	ServiceEndpoint ClprServiceEndpoint `json:"serviceEndpoint"`
	TLSCertificate  string              `json:"tlsCertificate"`
	AccountID       string              `json:"accountId"`
}

type ClprEndpointManifest struct {
	Version            string         `json:"version"`
	ServiceAddress     string         `json:"serviceAddress"`
	Endpoints          []ClprEndpoint `json:"endpoints"`
	ManifestStateProof string         `json:"manifestStateProof"`
}

type MirrorNodeClprChannel struct {
	ChannelID           string  `json:"channelId"`
	ChainID             string  `json:"chainId"`
	Status              string  `json:"status"`
	VerifierContractID  *string `json:"verifierContractId"`
	VerifierFingerprint *string `json:"verifierFingerprint"`
	TrustAnchorID       *string `json:"trustAnchorId"`
	NextMessageID       string  `json:"nextMessageId"`
	AckedMessageID      string  `json:"ackedMessageId"`
	ReceivedMessageID   string  `json:"receivedMessageId"`
	CreatedTimestamp    string  `json:"createdTimestamp"`
	ModifiedTimestamp   string  `json:"modifiedTimestamp"`
}

type MirrorNodeClprConnector struct {
	ChannelID            string        `json:"channelId"`
	ConnectorID          string        `json:"connectorId"`
	ConnectorContractID  *string       `json:"connectorContractId"`
	AdminKey             MirrorClprKey `json:"adminKey"`
	LockedStake          string        `json:"lockedStake"`
	InFlightMessageCount string        `json:"inFlightMessageCount"`
	SlashCount           string        `json:"slashCount"`
	CreatedTimestamp     string        `json:"createdTimestamp"`
}

type MirrorClprKey struct {
	Type string `json:"_type"`
	Key  string `json:"key"`
}
