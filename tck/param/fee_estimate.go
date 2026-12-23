package param

// SPDX-License-Identifier: Apache-2.0

import "encoding/json"

type FeeEstimateQueryParams struct {
	SessionId          string          `json:"sessionId"`
	Mode               *string         `json:"mode"`
	HighVolumeThrottle int             `json:"highVolumeThrottle"`
	TransactionType    string          `json:"transactionType"`
	TransactionParams  json.RawMessage `json:"transactionParams"`
}

// SetSessionID binds a nested transaction to the query's session.
func (p *BaseParams) SetSessionID(id string) { p.SessionId = id }
