//go:build all || unit

package hiero

// SPDX-License-Identifier: Apache-2.0

import (
	"fmt"
	"math"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnitClprMirrorChannelIngestion(t *testing.T) {
	const document = `{"channels":[{"channel_id":"0x%s","chain_id":"eip155:1","status":"DRAINED",
		"verifier_contract_id":null,"verifier_fingerprint":null,"trust_anchor_id":null,
		"next_message_id":18446744073709551615,"acked_message_id":"9007199254740993","received_message_id":0,
		"created_timestamp":"1700000000.1","timestamp":{"from":"1700000001.000000001"}}],"links":{"next":null}}`
	var calls atomic.Int32
	client := newMockMirrorClient(t, "clpr.example:443", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/v1/clpr/channels?channel.id=eq:0x"+clprVectorChannelID, r.URL.RequestURI())
		if calls.Add(1) == 1 {
			_, _ = w.Write([]byte(`{"channels":[]}`))
			return
		}
		_, _ = fmt.Fprintf(w, document, clprVectorChannelID)
	})
	query := NewMirrorNodeClprChannelQuery().SetChannelID(clprHex(t, clprVectorChannelID))
	_, err := query.Execute(client)
	var precheck ErrHederaPreCheckStatus
	require.ErrorAs(t, err, &precheck)
	assert.Equal(t, CLPR_CHANNEL_NOT_FOUND, precheck.Status)
	assert.Equal(t, int32(1), calls.Load())
	channel, err := query.Execute(client)
	require.NoError(t, err)
	assert.Nil(t, channel.VerifierContractID)
	assert.Nil(t, channel.VerifierFingerprint)
	assert.Nil(t, channel.TrustAnchorID)
	assert.Equal(t, ClprChannelStatusDrained, channel.Status)
	assert.Equal(t, uint64(math.MaxUint64), channel.NextMessageID)
	assert.Equal(t, uint64(9007199254740993), channel.AckedMessageID)
	assert.Equal(t, time.Unix(1700000000, 100000000).UTC(), channel.CreatedTimestamp)
	assert.Equal(t, time.Unix(1700000001, 1).UTC(), channel.ModifiedTimestamp)
}

func TestUnitClprMirrorConnectorScopeAndStatus(t *testing.T) {
	connector := strings.Repeat("22", 32)
	for _, test := range []struct {
		name, channel, status, wantError string
	}{
		{"wrong channel", strings.Repeat("33", 32), "ACTIVE", "mismatched Channel or Connector ID"},
		{"deleted", clprVectorChannelID, "DELETED", "non-active Connector"},
		{"active", clprVectorChannelID, "ACTIVE", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			client := newMockMirrorClient(t, "clpr.example:443", func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/api/v1/clpr/channels/0x"+clprVectorChannelID+
					"/connectors?connector.id=eq:0x"+connector+"&status=eq:ACTIVE", r.URL.RequestURI())
				_, _ = fmt.Fprintf(w, `{"connectors":[{"channel_id":"0x%s","connector_id":"0x%s","status":"%s",
					"admin_key":{"_type":"ED25519","key":"d75a980182b10ab7d54bfed3c964073a0ee172f3daa62325af021a68f707511a"},
					"locked_stake":"9223372036854775807","in_flight_message_count":0,"slash_count":0,
					"created_timestamp":"1700000000.000000001"}]}`, test.channel, connector, test.status)
			})
			info, err := NewMirrorNodeClprConnectorQuery().SetChannelID(clprHex(t, clprVectorChannelID)).
				SetConnectorID(clprHex(t, connector)).Execute(client)
			if test.wantError != "" {
				require.ErrorContains(t, err, test.wantError)
				return
			}
			require.NoError(t, err)
			assert.Nil(t, info.ConnectorContractID)
			assert.Equal(t, int64(math.MaxInt64), info.LockedStake.AsTinybar())
			assert.IsType(t, PublicKey{}, info.AdminKey)
		})
	}
}

func TestUnitClprMirrorBareIDCompatibility(t *testing.T) {
	channel := clprHex(t, clprVectorChannelID)
	connectorID := strings.Repeat("22", 32)
	for _, test := range []struct {
		name, legacy, current, body string
		deleted                     bool
	}{
		{
			name:    "channel",
			legacy:  "/api/v1/clpr/channels?channel.id=eq:0x" + clprVectorChannelID,
			current: "/api/v1/clpr/channels?channel.id=0x" + clprVectorChannelID,
			body: fmt.Sprintf(`{"channels":[{"channel_id":"0x%s","chain_id":"eip155:1","status":"ACTIVE",
				"next_message_id":0,"acked_message_id":0,"received_message_id":0,
				"created_timestamp":"1700000000.1","timestamp":{"from":"1700000001.1"}}]}`, clprVectorChannelID),
		},
		{
			name:    "active Connector",
			legacy:  "/api/v1/clpr/channels/0x" + clprVectorChannelID + "/connectors?connector.id=eq:0x" + connectorID + "&status=eq:ACTIVE",
			current: "/api/v1/clpr/channels/0x" + clprVectorChannelID + "/connectors?connector.id=0x" + connectorID,
			body: fmt.Sprintf(`{"connectors":[{"channel_id":"0x%s","connector_id":"0x%s","deleted":false,
				"admin_key":{"_type":"ED25519","key":"d75a980182b10ab7d54bfed3c964073a0ee172f3daa62325af021a68f707511a"},
				"locked_stake":"1","in_flight_message_count":0,"slash_count":0,"created_timestamp":"1700000000.1"}]}`, clprVectorChannelID, connectorID),
		},
		{
			name:    "deleted Connector",
			legacy:  "/api/v1/clpr/channels/0x" + clprVectorChannelID + "/connectors?connector.id=eq:0x" + connectorID + "&status=eq:ACTIVE",
			current: "/api/v1/clpr/channels/0x" + clprVectorChannelID + "/connectors?connector.id=0x" + connectorID,
			body:    fmt.Sprintf(`{"connectors":[{"channel_id":"0x%s","connector_id":"0x%s","deleted":true}]}`, clprVectorChannelID, connectorID),
			deleted: true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			var calls atomic.Int32
			client := newMockMirrorClient(t, "clpr.example:443", func(w http.ResponseWriter, r *http.Request) {
				if calls.Add(1) == 1 {
					assert.Equal(t, test.legacy, r.URL.RequestURI())
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				assert.Equal(t, test.current, r.URL.RequestURI())
				_, _ = w.Write([]byte(test.body))
			})
			if test.name == "channel" {
				_, err := NewMirrorNodeClprChannelQuery().SetChannelID(channel).Execute(client)
				require.NoError(t, err)
			} else {
				_, err := NewMirrorNodeClprConnectorQuery().SetChannelID(channel).
					SetConnectorID(clprHex(t, connectorID)).Execute(client)
				if test.deleted {
					var status ErrHederaPreCheckStatus
					require.ErrorAs(t, err, &status)
					assert.Equal(t, CLPR_CONNECTOR_NOT_FOUND, status.Status)
				} else {
					require.NoError(t, err)
				}
			}
			assert.Equal(t, int32(2), calls.Load())
		})
	}
}
