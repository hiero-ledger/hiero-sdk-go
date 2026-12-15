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
		assert.Equal(t, "/api/v1/clpr/channels?channel.id=0x"+clprVectorChannelID, r.URL.RequestURI())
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
					"/connectors?connector.id=0x"+connector, r.URL.RequestURI())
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

func TestUnitClprMirrorBareIDs(t *testing.T) {
	channel := clprHex(t, clprVectorChannelID)
	connectorID := strings.Repeat("22", 32)
	for _, test := range []struct {
		name, current, body string
		deleted             bool
	}{
		{
			name:    "channel",
			current: "/api/v1/clpr/channels?channel.id=0x" + clprVectorChannelID,
			body: fmt.Sprintf(`{"channels":[{"channel_id":"0x%s","chain_id":"eip155:1","status":"ACTIVE",
				"next_message_id":0,"acked_message_id":0,"received_message_id":0,
				"created_timestamp":"1700000000.1","timestamp":{"from":"1700000001.1"}}]}`, clprVectorChannelID),
		},
		{
			name:    "active Connector",
			current: "/api/v1/clpr/channels/0x" + clprVectorChannelID + "/connectors?connector.id=0x" + connectorID,
			body: fmt.Sprintf(`{"connectors":[{"channel_id":"0x%s","connector_id":"0x%s","deleted":false,
				"admin_key":{"_type":"ED25519","key":"d75a980182b10ab7d54bfed3c964073a0ee172f3daa62325af021a68f707511a"},
				"locked_stake":"1","in_flight_message_count":0,"slash_count":0,"created_timestamp":"1700000000.1"}]}`, clprVectorChannelID, connectorID),
		},
		{
			name:    "deleted Connector",
			current: "/api/v1/clpr/channels/0x" + clprVectorChannelID + "/connectors?connector.id=0x" + connectorID,
			body:    fmt.Sprintf(`{"connectors":[{"channel_id":"0x%s","connector_id":"0x%s","deleted":true}]}`, clprVectorChannelID, connectorID),
			deleted: true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			var calls atomic.Int32
			client := newMockMirrorClient(t, "clpr.example:443", func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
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
			assert.Equal(t, int32(1), calls.Load())
		})
	}
}

func TestUnitClprMirrorHTTPErrorIsNotMissingRecord(t *testing.T) {
	for _, status := range []int{http.StatusBadRequest, http.StatusNotFound} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			var calls atomic.Int32
			client := newMockMirrorClient(t, "clpr.example:443", func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				assert.Equal(t, "/api/v1/clpr/channels?channel.id=0x"+clprVectorChannelID, r.URL.RequestURI())
				w.WriteHeader(status)
			})
			_, err := NewMirrorNodeClprChannelQuery().SetChannelID(clprHex(t, clprVectorChannelID)).Execute(client)
			require.ErrorContains(t, err, fmt.Sprintf("mirror node: %d", status))
			assert.Equal(t, int32(1), calls.Load())
		})
	}
}

func TestUnitClprMirrorQueryIDs(t *testing.T) {
	channel := clprHex(t, clprVectorChannelID)
	connector := clprHex(t, strings.Repeat("22", 32))
	channelQuery := NewMirrorNodeClprChannelQuery().SetChannelID(channel)
	connectorQuery := NewMirrorNodeClprConnectorQuery().SetChannelID(channel).SetConnectorID(connector)
	channel[0] ^= 0xff
	connector[0] ^= 0xff
	channelQuery.GetChannelID()[1] ^= 0xff
	connectorQuery.GetChannelID()[1] ^= 0xff
	connectorQuery.GetConnectorID()[1] ^= 0xff
	assert.Equal(t, clprHex(t, clprVectorChannelID), channelQuery.GetChannelID())
	assert.Equal(t, channelQuery.GetChannelID(), connectorQuery.GetChannelID())
	assert.Equal(t, clprHex(t, strings.Repeat("22", 32)), connectorQuery.GetConnectorID())

	_, err := channelQuery.Execute(nil)
	require.ErrorIs(t, err, errNoClientProvided)
	_, err = channelQuery.SetChannelID(channel[:31]).Execute(nil)
	require.ErrorContains(t, err, "channelID must be exactly 32 bytes")
	_, err = connectorQuery.SetConnectorID(nil).Execute(nil)
	require.ErrorContains(t, err, "connectorID must be exactly 32 bytes")
	_, err = connectorQuery.SetChannelID(nil).Execute(nil)
	require.ErrorContains(t, err, "channelID must be exactly 32 bytes")
}

func TestUnitClprMirrorRejectsMalformedChannels(t *testing.T) {
	const prefix = `{"channels":[{"channel_id":"0x` + clprVectorChannelID + `","status":"ACTIVE",`
	for _, test := range []struct{ name, body, want string }{
		{"broken JSON", "{", "invalid CLPR Mirror response"},
		{"missing array", `{"channels":null}`, "no channels array"},
		{"ambiguous results", `{"channels":[{},{}]}`, "exactly one"},
		{"wrong ID", `{"channels":[{"channel_id":"0x00"}]}`, "mismatched Channel ID"},
		{"unknown status", `{"channels":[{"channel_id":"0x` + clprVectorChannelID + `","status":"OTHER"}]}`, "unrecognized CLPR Channel status"},
		{"missing counters", prefix + `"chain_id":"eip155:1"}]}`, "missing required Channel fields"},
		{"overflow", prefix + `"next_message_id":18446744073709551616}]}`, "invalid CLPR Mirror channels"},
		{"timestamp precision", prefix + `"created_timestamp":"1.1234567890"}]}`, "invalid CLPR Mirror timestamp"},
		{"missing hex prefix", prefix + `"trust_anchor_id":"abc0"}]}`, "lack a 0x prefix"},
		{"malformed hex", prefix + `"trust_anchor_id":"0x1"}]}`, "invalid CLPR Mirror channels"},
	} {
		t.Run(test.name, func(t *testing.T) {
			client := newMockMirrorClient(t, "clpr.example:443", func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(test.body))
			})
			_, err := NewMirrorNodeClprChannelQuery().SetChannelID(clprHex(t, clprVectorChannelID)).Execute(client)
			require.ErrorContains(t, err, test.want)
		})
	}
}

func TestUnitClprMirrorEncodedAdminKey(t *testing.T) {
	t.Parallel()
	list := KeyListWithThreshold(1).Add(NewKeyList().Add(clprOwnershipVectors[0].key(t).PublicKey()))
	wire, err := KeyToBytes(list)
	require.NoError(t, err)
	key, err := adminKeyFromJSON(adminKeyJSON{Type: "ProtobufEncoded", Key: fmt.Sprintf("%x", wire)})
	require.NoError(t, err)
	encoded, err := KeyToBytes(key)
	require.NoError(t, err)
	assert.Equal(t, wire, encoded)
	for _, invalid := range []string{"ff", "xyz"} {
		_, err = adminKeyFromJSON(adminKeyJSON{Type: "ProtobufEncoded", Key: invalid})
		require.Error(t, err)
	}
}

func TestUnitClprMirrorRetryPolicy(t *testing.T) {
	for _, status := range []int{http.StatusBadRequest, http.StatusServiceUnavailable} {
		var calls atomic.Int32
		client := newMockMirrorClient(t, "clpr.example:443", func(w http.ResponseWriter, _ *http.Request) {
			calls.Add(1)
			w.WriteHeader(status)
		})
		policy := DefaultMirrorNodeHttpRetryPolicy().WithMaxAttempts(2).
			WithInitialBackoff(time.Millisecond).WithRetryableStatusCodes([]uint16{400, 503})
		client.SetMirrorNodeHttpConfig(client.GetMirrorNodeHttpConfig().WithRetryPolicy(policy))
		_, err := NewMirrorNodeClprChannelQuery().SetChannelID(clprHex(t, clprVectorChannelID)).Execute(client)
		require.ErrorContains(t, err, fmt.Sprintf("mirror node: %d", status))
		if status == http.StatusBadRequest {
			assert.Equal(t, int32(1), calls.Load())
		} else {
			assert.Equal(t, int32(2), calls.Load())
		}
	}
}
