package methods

// SPDX-License-Identifier: Apache-2.0

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/creachadair/jrpc2"
	"github.com/hiero-ledger/hiero-sdk-go/tck/param"
	"github.com/hiero-ledger/hiero-sdk-go/tck/response"
	hiero "github.com/hiero-ledger/hiero-sdk-go/v2/sdk"
)

const testSessionID = "mirror-node-rest-url"

// localNetwork is a custom network on loopback. Setup with it builds the client without the
// address book download that ClientForTestnet does.
var localNetwork = map[string]string{"nodeIp": "127.0.0.1:50211", "nodeAccountId": "0.0.3", "mirrorNetworkIp": "127.0.0.1:5600"}

// testMirror is a mirror REST stand-in that answers every request with a balance of 4200 tinybars.
type testMirror struct {
	*httptest.Server
	mu       sync.Mutex
	requests []string
}

func newTestMirror(t *testing.T) *testMirror {
	t.Helper()
	mirror := &testMirror{}
	mirror.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mirror.mu.Lock()
		mirror.requests = append(mirror.requests, r.Method+" "+r.URL.RequestURI())
		mirror.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"timestamp":"1700000000.000000000","balances":[{"account":"0.0.1001","balance":4200,"tokens":[]}],"links":{"next":null}}`))
	}))
	t.Cleanup(mirror.Close)
	return mirror
}

func (m *testMirror) baseURL() string { return m.URL + "/api/v1" }

func (m *testMirror) recorded() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string(nil), m.requests...)
}

func setupParams(t *testing.T, mirrorNodeRestUrl *string, network map[string]string) param.SetupParams {
	t.Helper()
	key, err := hiero.PrivateKeyGenerateEd25519()
	if err != nil {
		t.Fatalf("generating an operator key: %v", err)
	}
	params := param.SetupParams{
		BaseParams:         param.BaseParams{SessionId: testSessionID},
		OperatorAccountId:  "0.0.2",
		OperatorPrivateKey: key.String(),
		MirrorNodeRestUrl:  mirrorNodeRestUrl,
	}
	if network != nil {
		nodeIp, nodeAccountId, mirrorNetworkIp := network["nodeIp"], network["nodeAccountId"], network["mirrorNetworkIp"]
		params.NodeIp, params.NodeAccountId, params.MirrorNetworkIp = &nodeIp, &nodeAccountId, &mirrorNetworkIp
	}
	return params
}

func getBalance(t *testing.T, service *SDKService) string {
	t.Helper()
	accounts := new(AccountService)
	accounts.SetSdkService(service)
	accountID := "0.0.1001"
	result, err := accounts.GetMirrorNodeAccountBalance(context.Background(), param.GetMirrorNodeAccountBalanceParams{
		BaseParams: param.BaseParams{SessionId: testSessionID},
		AccountId:  &accountID,
	})
	if err != nil {
		t.Fatalf("getMirrorNodeAccountBalance: %v", err)
	}
	return result.Hbar
}

func injectedTransport(service *SDKService) hiero.HttpTransport {
	return service.GetClient(testSessionID).GetMirrorNodeHttpConfig().GetTransport()
}

// assertClosed fails unless a round trip through transport fails because the transport is closed.
func assertClosed(t *testing.T, transport hiero.HttpTransport) {
	t.Helper()
	req, err := hiero.NewHttpRequest(hiero.HttpMethodGet, "http://127.0.0.1:9/api/v1/balances")
	if err != nil {
		t.Fatalf("building a request: %v", err)
	}
	_, err = transport.RoundTrip(req, hiero.CancellationNone())
	var transportErr *hiero.HttpTransportError
	if !errors.As(err, &transportErr) || transportErr.ID != hiero.HttpTransportClientClosedError {
		t.Fatalf("round trip after close returned %v, want a client-closed error", err)
	}
}

func TestSetupSendsMirrorRestCallsToMirrorNodeRestUrl(t *testing.T) {
	for name, network := range map[string]map[string]string{"testnet": nil, "local network": localNetwork} {
		t.Run(name, func(t *testing.T) {
			mirror := newTestMirror(t)
			service := NewSdkService()
			baseURL := mirror.baseURL()

			if _, err := service.Setup(context.Background(), setupParams(t, &baseURL, network)); err != nil {
				t.Fatalf("setup: %v", err)
			}
			defer service.Reset(context.Background(), param.BaseParams{SessionId: testSessionID})

			if got := getBalance(t, service); got != "4200" {
				t.Fatalf("hbars = %q, want %q", got, "4200")
			}
			want := []string{"GET /api/v1/balances?account.id=0.0.1001"}
			if got := mirror.recorded(); strings.Join(got, "\n") != strings.Join(want, "\n") {
				t.Fatalf("mirror received %q, want %q", got, want)
			}
		})
	}
}

func TestSetupAcceptsTrailingSlash(t *testing.T) {
	mirror := newTestMirror(t)
	service := NewSdkService()
	baseURL := mirror.baseURL() + "/"

	if _, err := service.Setup(context.Background(), setupParams(t, &baseURL, localNetwork)); err != nil {
		t.Fatalf("setup: %v", err)
	}
	defer service.Reset(context.Background(), param.BaseParams{SessionId: testSessionID})

	getBalance(t, service)
	if got := mirror.recorded(); len(got) != 1 || got[0] != "GET /api/v1/balances?account.id=0.0.1001" {
		t.Fatalf("mirror received %q", got)
	}
}

func TestSetupRejectsInvalidMirrorNodeRestUrl(t *testing.T) {
	for name, value := range map[string]string{
		"relative":   "/api/v1",
		"no host":    "http:///api/v1",
		"not HTTP":   "ftp://127.0.0.1/api/v1",
		"query":      "http://127.0.0.1:5551/api/v1?a=b",
		"fragment":   "http://127.0.0.1:5551/api/v1#top",
		"unparsable": "http://[::1",
	} {
		t.Run(name, func(t *testing.T) {
			service := NewSdkService()

			_, err := service.Setup(context.Background(), setupParams(t, &value, localNetwork))

			var rpcErr *jrpc2.Error
			if !errors.As(err, &rpcErr) || rpcErr.Code != response.InvalidParamsCode {
				t.Fatalf("setup returned %v, want an invalid params error", err)
			}
			if !strings.Contains(string(rpcErr.Data), "mirrorNodeRestUrl") {
				t.Fatalf("error data %s does not name mirrorNodeRestUrl", rpcErr.Data)
			}
			if service.GetClient(testSessionID) != nil {
				t.Fatal("a rejected setup registered a client")
			}
		})
	}
}

func TestResetClosesInjectedTransport(t *testing.T) {
	mirror := newTestMirror(t)
	service := NewSdkService()
	baseURL := mirror.baseURL()
	if _, err := service.Setup(context.Background(), setupParams(t, &baseURL, localNetwork)); err != nil {
		t.Fatalf("setup: %v", err)
	}
	transport := injectedTransport(service)

	service.Reset(context.Background(), param.BaseParams{SessionId: testSessionID})

	assertClosed(t, transport)
}

func TestSetupClosesTransportOfReplacedClient(t *testing.T) {
	first, second := newTestMirror(t), newTestMirror(t)
	service := NewSdkService()
	firstURL, secondURL := first.baseURL(), second.baseURL()
	if _, err := service.Setup(context.Background(), setupParams(t, &firstURL, localNetwork)); err != nil {
		t.Fatalf("first setup: %v", err)
	}
	replaced := injectedTransport(service)

	if _, err := service.Setup(context.Background(), setupParams(t, &secondURL, localNetwork)); err != nil {
		t.Fatalf("second setup: %v", err)
	}
	defer service.Reset(context.Background(), param.BaseParams{SessionId: testSessionID})
	getBalance(t, service)

	if got := first.recorded(); len(got) != 0 {
		t.Fatalf("replaced URL received %q", got)
	}
	if got := second.recorded(); len(got) != 1 {
		t.Fatalf("new URL received %q, want one request", got)
	}
	assertClosed(t, replaced)
}
