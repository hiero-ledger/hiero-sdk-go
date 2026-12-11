package hiero

// SPDX-License-Identifier: Apache-2.0

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// ClprChannelStatus is the lifecycle state of a completed CLPR Channel.
type ClprChannelStatus string

const (
	ClprChannelStatusActive  ClprChannelStatus = "ACTIVE"
	ClprChannelStatusPaused  ClprChannelStatus = "PAUSED"
	ClprChannelStatusClosing ClprChannelStatus = "CLOSING"
	ClprChannelStatusDrained ClprChannelStatus = "DRAINED"
	ClprChannelStatusClosed  ClprChannelStatus = "CLOSED"
)

func (status ClprChannelStatus) String() string {
	return string(status)
}

// MirrorNodeClprChannel is the current Mirror Node record for a completed CLPR Channel.
// A nil contract ID, fingerprint or trust anchor ID represents a null field.
type MirrorNodeClprChannel struct {
	ChannelID           []byte
	ChainID             string
	Status              ClprChannelStatus
	VerifierContractID  *ContractID
	VerifierFingerprint []byte
	TrustAnchorID       []byte
	NextMessageID       uint64
	AckedMessageID      uint64
	ReceivedMessageID   uint64
	CreatedTimestamp    time.Time
	ModifiedTimestamp   time.Time
}

// MirrorNodeClprConnector is an active Connector scoped to one CLPR Channel.
type MirrorNodeClprConnector struct {
	ChannelID            []byte
	ConnectorID          []byte
	ConnectorContractID  *ContractID
	AdminKey             Key
	LockedStake          Hbar
	InFlightMessageCount uint64
	SlashCount           uint64
	CreatedTimestamp     time.Time
}

// MirrorNodeClprChannelQuery reads one completed Channel through the client's Mirror REST API.
// The query requires no operator. Until a new Channel is ingested, it can return
// ErrHederaPreCheckStatus with CLPR_CHANNEL_NOT_FOUND.
type MirrorNodeClprChannelQuery struct {
	channelID []byte
}

func NewMirrorNodeClprChannelQuery() *MirrorNodeClprChannelQuery {
	return &MirrorNodeClprChannelQuery{}
}

// SetChannelID sets the 32-byte Channel ID.
func (q *MirrorNodeClprChannelQuery) SetChannelID(channelID []byte) *MirrorNodeClprChannelQuery {
	q.channelID = _ClprCopyBytes(channelID)
	return q
}

// GetChannelID returns a copy of the Channel ID.
func (q *MirrorNodeClprChannelQuery) GetChannelID() []byte {
	return _ClprCopyBytes(q.channelID)
}

// Execute fetches the Channel by its exact ID.
func (q *MirrorNodeClprChannelQuery) Execute(client *Client) (MirrorNodeClprChannel, error) {
	if err := _ClprCheckLength("channelID", q.channelID); err != nil {
		return MirrorNodeClprChannel{}, err
	}
	id := "0x" + hex.EncodeToString(q.channelID)
	path := "/clpr/channels?channel.id="
	row, err := mirrorNodeClprRow[clprChannelJSON](client, path+"eq:"+id, path+id, "channels", CLPR_CHANNEL_NOT_FOUND)
	if err != nil {
		return MirrorNodeClprChannel{}, err
	}

	if !bytes.Equal(row.ChannelID, q.channelID) {
		return MirrorNodeClprChannel{}, fmt.Errorf("CLPR Mirror response has a mismatched Channel ID")
	}
	switch row.Status {
	case ClprChannelStatusActive, ClprChannelStatusPaused, ClprChannelStatusClosing, ClprChannelStatusDrained, ClprChannelStatusClosed:
	default:
		return MirrorNodeClprChannel{}, fmt.Errorf("unrecognized CLPR Channel status %q", row.Status)
	}
	if row.ChainID == "" || row.CreatedTimestamp == nil || row.Timestamp.From == nil ||
		row.NextMessageID == nil || row.AckedMessageID == nil || row.ReceivedMessageID == nil {
		return MirrorNodeClprChannel{}, fmt.Errorf("CLPR Mirror response is missing required Channel fields")
	}

	contract, err := clprMirrorContractID(row.VerifierContractID)
	if err != nil {
		return MirrorNodeClprChannel{}, err
	}
	return MirrorNodeClprChannel{
		ChannelID: row.ChannelID, ChainID: row.ChainID, Status: row.Status,
		VerifierContractID: contract, VerifierFingerprint: row.VerifierFingerprint,
		TrustAnchorID: row.TrustAnchorID, NextMessageID: uint64(*row.NextMessageID),
		AckedMessageID: uint64(*row.AckedMessageID), ReceivedMessageID: uint64(*row.ReceivedMessageID),
		CreatedTimestamp: time.Time(*row.CreatedTimestamp), ModifiedTimestamp: time.Time(*row.Timestamp.From),
	}, nil
}

// MirrorNodeClprConnectorQuery reads one active Connector on the specified Channel through the
// client's Mirror REST API. The query requires no operator. A missing, deleted or not yet ingested
// Connector can return ErrHederaPreCheckStatus with CLPR_CONNECTOR_NOT_FOUND.
type MirrorNodeClprConnectorQuery struct {
	channelID   []byte
	connectorID []byte
}

func NewMirrorNodeClprConnectorQuery() *MirrorNodeClprConnectorQuery {
	return &MirrorNodeClprConnectorQuery{}
}

// SetChannelID sets the 32-byte ID of the Channel to search.
func (q *MirrorNodeClprConnectorQuery) SetChannelID(channelID []byte) *MirrorNodeClprConnectorQuery {
	q.channelID = _ClprCopyBytes(channelID)
	return q
}

// SetConnectorID sets the 32-byte Connector ID.
func (q *MirrorNodeClprConnectorQuery) SetConnectorID(connectorID []byte) *MirrorNodeClprConnectorQuery {
	q.connectorID = _ClprCopyBytes(connectorID)
	return q
}

// GetChannelID returns a copy of the Channel ID.
func (q *MirrorNodeClprConnectorQuery) GetChannelID() []byte {
	return _ClprCopyBytes(q.channelID)
}

// GetConnectorID returns a copy of the Connector ID.
func (q *MirrorNodeClprConnectorQuery) GetConnectorID() []byte {
	return _ClprCopyBytes(q.connectorID)
}

// Execute fetches the active Connector by exact Channel and Connector ID.
func (q *MirrorNodeClprConnectorQuery) Execute(client *Client) (MirrorNodeClprConnector, error) {
	if err := _ClprCheckLength("channelID", q.channelID); err != nil {
		return MirrorNodeClprConnector{}, err
	}
	if err := _ClprCheckLength("connectorID", q.connectorID); err != nil {
		return MirrorNodeClprConnector{}, err
	}
	id := "0x" + hex.EncodeToString(q.connectorID)
	path := "/clpr/channels/0x" + hex.EncodeToString(q.channelID) + "/connectors?connector.id="
	row, err := mirrorNodeClprRow[clprConnectorJSON](client, path+"eq:"+id+"&status=eq:ACTIVE", path+id,
		"connectors", CLPR_CONNECTOR_NOT_FOUND)
	if err != nil {
		return MirrorNodeClprConnector{}, err
	}

	if !bytes.Equal(row.ChannelID, q.channelID) || !bytes.Equal(row.ConnectorID, q.connectorID) {
		return MirrorNodeClprConnector{}, fmt.Errorf("CLPR Mirror response has a mismatched Channel or Connector ID")
	}
	if row.Deleted != nil && *row.Deleted {
		return MirrorNodeClprConnector{}, ErrHederaPreCheckStatus{Status: CLPR_CONNECTOR_NOT_FOUND}
	}
	if row.Status != "ACTIVE" && (row.Status != "" || row.Deleted == nil) {
		return MirrorNodeClprConnector{}, fmt.Errorf("CLPR Mirror response has non-active Connector status %q", row.Status)
	}
	if row.CreatedTimestamp == nil || row.LockedStake == nil || row.InFlightMessageCount == nil || row.SlashCount == nil {
		return MirrorNodeClprConnector{}, fmt.Errorf("CLPR Mirror response is missing required Connector fields")
	}
	if *row.LockedStake > math.MaxInt64 {
		return MirrorNodeClprConnector{}, fmt.Errorf("CLPR Mirror locked stake exceeds the signed tinybar range")
	}

	row.AdminKey.Type = strings.ToUpper(row.AdminKey.Type)
	switch row.AdminKey.Type {
	case "ED25519", "ECDSA_SECP256K1", "PROTOBUFENCODED":
	default:
		return MirrorNodeClprConnector{}, fmt.Errorf("unrecognized CLPR Mirror admin key type %q", row.AdminKey.Type)
	}
	key, err := adminKeyFromJSON(row.AdminKey)
	if err != nil {
		return MirrorNodeClprConnector{}, fmt.Errorf("invalid CLPR Connector admin key: %w", err)
	}

	contract, err := clprMirrorContractID(row.ConnectorContractID)
	if err != nil {
		return MirrorNodeClprConnector{}, err
	}
	return MirrorNodeClprConnector{
		ChannelID: row.ChannelID, ConnectorID: row.ConnectorID, ConnectorContractID: contract,
		AdminKey: key, LockedStake: HbarFromTinybar(int64(*row.LockedStake)),
		InFlightMessageCount: uint64(*row.InFlightMessageCount), SlashCount: uint64(*row.SlashCount),
		CreatedTimestamp: time.Time(*row.CreatedTimestamp),
	}, nil
}

func mirrorNodeClprRow[T any](client *Client, target, fallback, field string, notFound Status) (*T, error) {
	if client == nil {
		return nil, errNoClientProvided
	}
	resp, err := mirrorNodeClprResponse(client, target)
	if err != nil {
		return nil, err
	}
	// The draft TCK qualifies IDs with eq:. Newer Mirror controllers accept bare IDs
	// and expose Connector deletion in the row. Retry once when the draft parameters are rejected.
	if resp.statusCode == http.StatusBadRequest {
		resp, err = mirrorNodeClprResponse(client, fallback)
		if err != nil {
			return nil, err
		}
	}
	if resp.statusCode != http.StatusOK {
		return nil, mirrorNodeStatusError(resp)
	}

	// Read only the collection; a paginated response can also have a links object.
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(resp.body, &envelope); err != nil {
		return nil, fmt.Errorf("invalid CLPR Mirror response: %w", err)
	}
	var rows []*T
	if raw, present := envelope[field]; present {
		if err := json.Unmarshal(raw, &rows); err != nil {
			return nil, fmt.Errorf("invalid CLPR Mirror %s: %w", field, err)
		}
	}
	switch {
	case rows == nil:
		return nil, fmt.Errorf("CLPR Mirror response has no %s array", field)
	case len(rows) == 0:
		return nil, ErrHederaPreCheckStatus{Status: notFound}
	case len(rows) != 1 || rows[0] == nil:
		return nil, fmt.Errorf("CLPR Mirror response requires exactly one %s record", field)
	default:
		return rows[0], nil
	}
}

func mirrorNodeClprResponse(client *Client, target string) (HttpResponse, error) {
	path, err := newMirrorNodeRestPath(target)
	if err != nil {
		return HttpResponse{}, err
	}
	return mirrorNodeGetResponse(client, path)
}

type clprChannelJSON struct {
	ChannelID           clprMirrorBytes      `json:"channel_id"`
	ChainID             string               `json:"chain_id"`
	Status              ClprChannelStatus    `json:"status"`
	VerifierContractID  *string              `json:"verifier_contract_id"`
	VerifierFingerprint clprMirrorBytes      `json:"verifier_fingerprint"`
	TrustAnchorID       clprMirrorBytes      `json:"trust_anchor_id"`
	NextMessageID       *clprMirrorUint64    `json:"next_message_id"`
	AckedMessageID      *clprMirrorUint64    `json:"acked_message_id"`
	ReceivedMessageID   *clprMirrorUint64    `json:"received_message_id"`
	CreatedTimestamp    *clprMirrorTimestamp `json:"created_timestamp"`
	Timestamp           struct {
		From *clprMirrorTimestamp `json:"from"`
	} `json:"timestamp"`
}

type clprConnectorJSON struct {
	ChannelID            clprMirrorBytes      `json:"channel_id"`
	ConnectorID          clprMirrorBytes      `json:"connector_id"`
	ConnectorContractID  *string              `json:"connector_contract_id"`
	Status               string               `json:"status"`
	Deleted              *bool                `json:"deleted"`
	AdminKey             adminKeyJSON         `json:"admin_key"`
	LockedStake          *clprMirrorUint64    `json:"locked_stake"`
	InFlightMessageCount *clprMirrorUint64    `json:"in_flight_message_count"`
	SlashCount           *clprMirrorUint64    `json:"slash_count"`
	CreatedTimestamp     *clprMirrorTimestamp `json:"created_timestamp"`
}

func clprMirrorContractID(value *string) (*ContractID, error) {
	if value == nil {
		return nil, nil
	}
	contract, err := ContractIDFromString(*value)
	if err != nil {
		return nil, fmt.Errorf("invalid CLPR Mirror contract ID: %w", err)
	}
	return &contract, nil
}

type clprMirrorBytes []byte

func (value *clprMirrorBytes) UnmarshalJSON(data []byte) error {
	var text *string
	if err := json.Unmarshal(data, &text); err != nil {
		return err
	}
	if text == nil {
		*value = nil
		return nil
	}
	encoded, ok := strings.CutPrefix(*text, "0x")
	if !ok {
		return fmt.Errorf("CLPR Mirror bytes lack a 0x prefix")
	}
	decoded, err := hex.DecodeString(encoded)
	if err != nil {
		return err
	}
	*value = decoded
	return nil
}

type clprMirrorUint64 uint64

func (value *clprMirrorUint64) UnmarshalJSON(data []byte) error {
	text := string(data)
	if data[0] == '"' {
		if err := json.Unmarshal(data, &text); err != nil {
			return err
		}
	}
	parsed, err := strconv.ParseUint(text, 10, 64)
	if err != nil {
		return err
	}
	*value = clprMirrorUint64(parsed)
	return nil
}

type clprMirrorTimestamp time.Time

func (value *clprMirrorTimestamp) UnmarshalJSON(data []byte) error {
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return err
	}
	seconds, nanos, ok := strings.Cut(text, ".")
	if !ok || len(nanos) == 0 || len(nanos) > 9 {
		return fmt.Errorf("invalid CLPR Mirror timestamp %q", text)
	}
	sec, err := strconv.ParseUint(seconds, 10, 63)
	if err != nil {
		return err
	}
	ns, err := strconv.ParseUint(nanos+strings.Repeat("0", 9-len(nanos)), 10, 32)
	if err != nil {
		return err
	}
	*value = clprMirrorTimestamp(time.Unix(int64(sec), int64(ns)).UTC())
	return nil
}
