package param

// SPDX-License-Identifier: Apache-2.0

type ClprProofQueryParams struct {
	BaseParams
	QueryPayment        *string `json:"queryPayment,omitempty"`
	MaxQueryPayment     *string `json:"maxQueryPayment,omitempty"`
	ForManifestRecovery bool    `json:"forManifestRecovery,omitempty"`
}

type ClprMirrorQueryParams struct {
	BaseParams
	ChannelID   string `json:"channelId"`
	ConnectorID string `json:"connectorId,omitempty"`
}
