package main

// SPDX-License-Identifier: Apache-2.0

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/creachadair/jrpc2/jhttp"
	"github.com/hiero-ledger/hiero-sdk-go/tck/methods"
	"github.com/hiero-ledger/hiero-sdk-go/v2/proto/services"
	hiero "github.com/hiero-ledger/hiero-sdk-go/v2/sdk"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

const (
	clprManifestMethod      = "getClprEndpointManifest"
	clprConfigurationMethod = "getClprLedgerConfiguration"
)

type clprError struct {
	Code int `json:"code"`
	Data struct {
		Status  string `json:"status"`
		Message string `json:"message"`
	} `json:"data"`
}

type clprRPCResponse struct {
	Result json.RawMessage `json:"result"`
	Error  *clprError      `json:"error"`
}

type clprPayment struct {
	Tinybars        string `json:"tinybars"`
	AtLeastTinybars string `json:"atLeastTinybars"`
	Signed          bool   `json:"signed"`
}

type clprHapiStep struct {
	ResponseType string `json:"responseType"`
	CostTinybars string `json:"costTinybars"`
	Answer       string `json:"answer"`
	ProofHex     string `json:"proofHex"`
}

type clprAnswer struct {
	ProtobufField    string         `json:"protobufField"`
	ProofField       string         `json:"proofField"`
	ProtobufResponse map[string]any `json:"protobufResponse"`
	JSONRPCResult    map[string]any `json:"jsonRpcResult"`
}

// Keep the method registrations and input validation covered without a fixture checkout.
func TestClprInvalidParameters(t *testing.T) {
	const channelIDField = "channelId"
	rpc := newClprTestRPC(t, "127.0.0.1:1", "http://127.0.0.1:1")
	for _, tc := range []struct {
		method string
		params map[string]any
		field  string
	}{
		{clprConfigurationMethod, map[string]any{"queryPayment": "-1"}, "queryPayment"},
		{clprManifestMethod, map[string]any{"maxQueryPayment": "9223372036854775808"}, "maxQueryPayment"},
		{"getMirrorNodeClprChannel", map[string]any{channelIDField: "ab"}, channelIDField},
		{"getMirrorNodeClprConnector", map[string]any{channelIDField: strings.Repeat("11", 32), "connectorId": "zz"}, "connectorId"},
	} {
		t.Run(tc.method, func(t *testing.T) {
			got := rpc(tc.method, tc.params)
			if got.Error == nil || got.Error.Code != -32603 || !strings.Contains(got.Error.Data.Message, tc.field) {
				t.Fatalf("expected a %s validation error, got %+v", tc.field, got.Error)
			}
		})
	}
}

func TestClprSharedMirrorFixtures(t *testing.T) {
	var fixture struct {
		Cases []struct {
			ID, Method string
			Params     map[string]any
			HTTP       *struct {
				Method, Target string
				Response       struct {
					Status int
					Body   json.RawMessage
				}
			}
			Expected clprRPCResponse
		}
	}
	readClprFixture(t, "mirror-lookups.json", &fixture)
	if len(fixture.Cases) == 0 {
		t.Fatal("CLPR fixture contains no cases")
	}
	for _, test := range fixture.Cases {
		t.Run(test.ID, func(t *testing.T) {
			requests := make(chan [2]string, 1)
			mirror := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				select {
				case requests <- [2]string{r.Method, r.URL.RequestURI()}:
				default:
					t.Error("unexpected extra Mirror request")
				}
				if test.HTTP == nil {
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				w.WriteHeader(test.HTTP.Response.Status)
				_, _ = w.Write(test.HTTP.Response.Body)
			}))
			defer mirror.Close()

			rpc := newClprTestRPC(t, "127.0.0.1:1", mirror.URL)
			result := rpc(test.Method, test.Params)
			checkClprResponse(t, result, test.Expected)
			if test.HTTP == nil {
				if len(requests) != 0 {
					t.Fatalf("invalid input sent %d HTTP requests", len(requests))
				}
				return
			}
			if len(requests) != 1 {
				t.Fatalf("HTTP requests = %d, want 1", len(requests))
			}
			if got := <-requests; got != [2]string{test.HTTP.Method, test.HTTP.Target} {
				t.Fatalf("HTTP request = %v, want %s %s", got, test.HTTP.Method, test.HTTP.Target)
			}
		})
	}
}

func TestClprSharedProofFixtures(t *testing.T) {
	var fixture struct {
		Answers map[string]clprAnswer
		Cases   []struct {
			ID, Method    string
			Params        map[string]any
			HapiResponses []clprHapiStep
			Expected      struct {
				Result              *clprHapiStep
				Payment             clprPayment
				Requests            []string
				ForManifestRecovery bool
				Error               *clprError
			}
		}
	}
	readClprFixture(t, "proof-queries.json", &fixture)
	if len(fixture.Cases) == 0 {
		t.Fatal("CLPR fixture contains no cases")
	}
	for _, test := range fixture.Cases {
		t.Run(test.ID, func(t *testing.T) {
			mock := new(clprProofServer)
			for _, step := range test.HapiResponses {
				mock.responses = append(mock.responses, makeClprProofResponse(t, test.Method, step, fixture.Answers[step.Answer]))
			}
			listener, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			grpcServer := grpc.NewServer()
			services.RegisterClprServiceServer(grpcServer, mock)
			go func() { _ = grpcServer.Serve(listener) }()
			defer grpcServer.Stop()

			rpc := newClprTestRPC(t, listener.Addr().String(), "http://127.0.0.1:1")
			result := rpc(test.Method, test.Params)
			expected := clprRPCResponse{Error: test.Expected.Error}
			if answer := test.Expected.Result; answer != nil {
				template := fixture.Answers[answer.Answer]
				fields := make(map[string]any, len(template.JSONRPCResult)+1)
				for k, v := range template.JSONRPCResult {
					fields[k] = v
				}
				fields[template.ProofField] = answer.ProofHex
				expected.Result, err = json.Marshal(fields)
				if err != nil {
					t.Fatal(err)
				}
			}
			checkClprResponse(t, result, expected)
			if expected.Error != nil && (result.Error == nil || !bytes.Contains([]byte(result.Error.Data.Message), []byte("max query payment"))) {
				t.Fatalf("expected a payment cap error, got %+v", result.Error)
			}

			mock.mu.Lock()
			defer mock.mu.Unlock()
			if len(mock.requests) != len(test.Expected.Requests) {
				t.Fatalf("HAPI requests = %d, want %d", len(mock.requests), len(test.Expected.Requests))
			}
			for i, request := range mock.requests {
				header := request.header
				if request.method != test.Method || header.GetResponseType().String() != test.Expected.Requests[i] {
					t.Fatalf("request %d = %s %s, want %s %s", i, request.method, header.GetResponseType(), test.Method, test.Expected.Requests[i])
				}
				if header.GetResponseType() == services.ResponseType_ANSWER_ONLY {
					if request.recovery != test.Expected.ForManifestRecovery {
						t.Fatalf("manifest recovery = %t, want %t", request.recovery, test.Expected.ForManifestRecovery)
					}
					checkClprPayment(t, header.GetPayment(), test.Expected.Payment)
				}
			}
		})
	}
}

func readClprFixture(t *testing.T, name string, into any) {
	t.Helper()
	root := os.Getenv("CLPR_TCK_FIXTURES")
	if root == "" {
		t.Skip("set CLPR_TCK_FIXTURES to the shared TCK test/fixtures/clpr directory")
	}
	fixtureDir, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := fixtureDir.Close(); err != nil {
			t.Error(err)
		}
	})
	data, err := fixtureDir.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, into); err != nil {
		t.Fatal(err)
	}
}

const clprTestOperatorKey = "302e020100300506032b6570042204209d61b19deffd5a60ba844af492ec2cc44449c5697b326919703bac031cae7f60"

func newClprTestRPC(t *testing.T, consensus, mirror string) func(string, map[string]any) clprRPCResponse {
	t.Helper()
	sdkService := methods.NewSdkService()
	bridge := jhttp.NewBridge(newAssigner(sdkService), nil)
	t.Cleanup(func() { _ = bridge.Close() })

	rpc := func(method string, params map[string]any) clprRPCResponse {
		t.Helper()
		if params == nil {
			params = make(map[string]any)
		}
		params["sessionId"] = "clpr-fixture"
		body, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body)).WithContext(ctx)
		req.Header.Set("Content-Type", "application/json")
		reply := httptest.NewRecorder()
		bridge.ServeHTTP(reply, req)
		var result clprRPCResponse
		if reply.Code != http.StatusOK || json.Unmarshal(reply.Body.Bytes(), &result) != nil {
			t.Fatalf("%s returned HTTP %d: %s", method, reply.Code, reply.Body)
		}
		return result
	}
	setup := rpc("setup", map[string]any{
		"nodeIp": consensus, "nodeAccountId": "0.0.3", "mirrorNetworkIp": "mirror.example.com:443",
		"operatorAccountId": "0.0.5006", "operatorPrivateKey": clprTestOperatorKey,
	})
	if setup.Error != nil {
		t.Fatalf("setup failed: %+v", setup.Error)
	}
	client := sdkService.GetClient("clpr-fixture")
	transport := clprMirrorTransport{base: mirror, HttpTransport: hiero.NewDefaultHttpTransport(hiero.DefaultHttpTransportConfiguration())}
	client.SetMirrorNodeHttpConfig(client.GetMirrorNodeHttpConfig().WithTransport(transport))
	t.Cleanup(func() {
		_ = client.Close()
		rpc("reset", nil)
	})
	return rpc
}

type clprMirrorTransport struct {
	hiero.HttpTransport
	base string
}

func (transport clprMirrorTransport) RoundTrip(req hiero.HttpRequest, cancellation hiero.Cancellation) (hiero.HttpResponse, error) {
	target, err := url.Parse(req.GetURL())
	if err != nil {
		return hiero.HttpResponse{}, err
	}
	mockRequest, err := hiero.NewHttpRequest(req.GetMethod(), transport.base+target.RequestURI())
	if err != nil {
		return hiero.HttpResponse{}, err
	}
	return transport.HttpTransport.RoundTrip(mockRequest.WithDeadline(req.GetDeadline()), cancellation)
}

func checkClprResponse(t *testing.T, actual, expected clprRPCResponse) {
	t.Helper()
	if expected.Error != nil {
		if actual.Error == nil || actual.Error.Code != expected.Error.Code ||
			(expected.Error.Data.Status != "" && actual.Error.Data.Status != expected.Error.Data.Status) {
			t.Fatalf("error = %+v, want %+v", actual.Error, expected.Error)
		}
		if expected.Error.Data.Status == "" && strings.HasPrefix(actual.Error.Data.Status, "CLPR_") {
			t.Fatalf("unexpected CLPR status on a generic JSON-RPC error: %s", actual.Error.Data.Status)
		}
		return
	}
	if actual.Error != nil || !sameClprJSON(actual.Result, expected.Result) {
		t.Fatalf("result = %s, error = %+v, want %s", actual.Result, actual.Error, expected.Result)
	}
}

func sameClprJSON(a, b []byte) bool {
	// Marshal maps to canonicalize object key order. All exact integers in the adapter contract
	// are decimal strings, so even the largest counters survive this comparison.
	var left, right any
	if json.Unmarshal(a, &left) != nil || json.Unmarshal(b, &right) != nil {
		return false
	}
	x, _ := json.Marshal(left)
	y, _ := json.Marshal(right)
	return bytes.Equal(x, y)
}

type clprProofRequest struct {
	method   string
	header   *services.QueryHeader
	recovery bool
}

type clprProofServer struct {
	services.UnimplementedClprServiceServer
	mu        sync.Mutex
	responses []*services.Response
	requests  []clprProofRequest
}

func (s *clprProofServer) GetLedgerConfiguration(_ context.Context, query *services.Query) (*services.Response, error) {
	return s.reply(clprProofRequest{method: clprConfigurationMethod, header: query.GetClprGetLedgerConfiguration().GetHeader()})
}

func (s *clprProofServer) GetEndpointManifest(_ context.Context, query *services.Query) (*services.Response, error) {
	body := query.GetClprGetEndpointManifest()
	return s.reply(clprProofRequest{method: clprManifestMethod, header: body.GetHeader(), recovery: body.GetForManifestRecovery()})
}

func (s *clprProofServer) reply(request clprProofRequest) (*services.Response, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := len(s.requests)
	s.requests = append(s.requests, request)
	if i >= len(s.responses) {
		return nil, fmt.Errorf("unexpected HAPI request: %s", request.method)
	}
	return s.responses[i], nil
}

func makeClprProofResponse(t *testing.T, method string, step clprHapiStep, answer clprAnswer) *services.Response {
	t.Helper()
	field := "clprGetLedgerConfiguration"
	if method == clprManifestMethod {
		field = "clprGetEndpointManifest"
	}
	body := map[string]any{"header": map[string]any{"responseType": step.ResponseType, "cost": step.CostTinybars}}
	if step.Answer != "" {
		if answer.ProtobufField != field {
			t.Fatalf("answer protobuf field = %s, want %s", answer.ProtobufField, field)
		}
		body = fixtureProtoBytes(t, answer.ProtobufResponse).(map[string]any)
		body[answer.ProofField] = fixtureProtoHex(t, step.ProofHex)
	}
	payload, err := json.Marshal(map[string]any{field: body})
	if err != nil {
		t.Fatal(err)
	}
	var response services.Response
	if err := protojson.Unmarshal(payload, &response); err != nil {
		t.Fatal(err)
	}
	return &response
}

// The shared fixture uses hex, while Protobuf JSON's bytes representation is base64.
func fixtureProtoBytes(t *testing.T, source any) any {
	t.Helper()
	switch value := source.(type) {
	case map[string]any:
		converted := make(map[string]any, len(value))
		for key, field := range value {
			switch key {
			case "serviceAddress", "initialTrustAnchor", "initialTrustAnchorId", "tlsCertificate", "accountId":
				converted[key] = fixtureProtoHex(t, field.(string))
			default:
				converted[key] = fixtureProtoBytes(t, field)
			}
		}
		return converted
	case []any:
		converted := make([]any, len(value))
		for i, item := range value {
			converted[i] = fixtureProtoBytes(t, item)
		}
		return converted
	default:
		return value
	}
}

func fixtureProtoHex(t *testing.T, value string) string {
	t.Helper()
	data, err := hex.DecodeString(value)
	if err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(data)
}

func checkClprPayment(t *testing.T, payment *services.Transaction, expected clprPayment) {
	t.Helper()
	var sum int64
	if payment != nil {
		bodyBytes, signatures := payment.GetBodyBytes(), payment.GetSigMap()
		if raw := payment.GetSignedTransactionBytes(); len(raw) != 0 {
			var signed services.SignedTransaction
			if err := proto.Unmarshal(raw, &signed); err != nil {
				t.Fatal(err)
			}
			bodyBytes, signatures = signed.GetBodyBytes(), signed.GetSigMap()
		}
		var body services.TransactionBody
		if err := proto.Unmarshal(bodyBytes, &body); err != nil {
			t.Fatal(err)
		}
		for _, transfer := range body.GetCryptoTransfer().GetTransfers().GetAccountAmounts() {
			if transfer.GetAccountID().GetAccountNum() == 3 {
				sum += transfer.GetAmount()
			}
		}
		if expected.Signed {
			key, err := hiero.PrivateKeyFromString(clprTestOperatorKey)
			if err != nil {
				t.Fatal(err)
			}
			pairs := signatures.GetSigPair()
			if len(pairs) != 1 || !key.PublicKey().VerifySignedMessage(bodyBytes, pairs[0].GetEd25519()) {
				t.Fatal("payment is missing a valid operator signature")
			}
		}
	} else if expected.Signed {
		t.Fatal("expected a signed query payment")
	}
	if expected.Tinybars != "" && strconv.FormatInt(sum, 10) != expected.Tinybars {
		t.Fatalf("payment = %d, want %s tinybars", sum, expected.Tinybars)
	}
	if expected.AtLeastTinybars != "" {
		minimum, err := strconv.ParseInt(expected.AtLeastTinybars, 10, 64)
		if err != nil || sum < minimum {
			t.Fatalf("payment = %d, want at least %s tinybars", sum, expected.AtLeastTinybars)
		}
	}
}
