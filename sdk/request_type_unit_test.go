//go:build all || unit

package hiero

// SPDX-License-Identifier: Apache-2.0

import (
	"testing"

	"github.com/hiero-ledger/hiero-sdk-go/v2/proto/services"
	"github.com/stretchr/testify/assert"
)

func TestUnitRequestTypeFromProtoToString(t *testing.T) {
	t.Parallel()

	for _, code := range services.HederaFunctionality_value {
		requestType := RequestType(code)
		assert.NotPanics(t, func() { _ = requestType.String() })
	}
}

func TestUnitRequestTypeClprStrings(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "LAMBDA_S_STORE", RequestTypeLambdaSStore.String())
	for _, entry := range []struct {
		wire services.HederaFunctionality
		typ  RequestType
		name string
	}{
		{services.HederaFunctionality_ClprCreateChannel, RequestTypeClprCreateChannel, "CLPR_CREATE_CHANNEL"},
		{services.HederaFunctionality_ClprCreateConnector, RequestTypeClprCreateConnector, "CLPR_CREATE_CONNECTOR"},
		{services.HederaFunctionality_ClprDeleteChannel, RequestTypeClprDeleteChannel, "CLPR_DELETE_CHANNEL"},
		{services.HederaFunctionality_ClprDeleteConnector, RequestTypeClprDeleteConnector, "CLPR_DELETE_CONNECTOR"},
	} {
		assert.Equal(t, RequestType(entry.wire), entry.typ)
		assert.Equal(t, entry.name, entry.typ.String())
	}
	assert.Equal(t, "CLPR_MAINTENANCE", RequestTypeClprMaintenance.String())
	assert.Equal(t, "CLPR_EVICT_PEER_ENDPOINT", RequestTypeClprEvictPeerEndpoint.String())
	assert.Equal(t, RequestType(services.HederaFunctionality_ClprGetEndpointManifest), RequestTypeClprGetEndpointManifest)
}
