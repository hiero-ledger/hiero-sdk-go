package methods

// SPDX-License-Identifier: Apache-2.0

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/hiero-ledger/hiero-sdk-go/tck/param"
	hiero "github.com/hiero-ledger/hiero-sdk-go/v2/sdk"
)

type feeTransport struct{ requests []hiero.HttpRequest }

func (f *feeTransport) Close(time.Duration) {}

func (f *feeTransport) RoundTrip(req hiero.HttpRequest, _ hiero.Cancellation) (hiero.HttpResponse, error) {
	f.requests = append(f.requests, req)
	return hiero.NewHttpResponse(200, []byte(`{"high_volume_multiplier":1,"network":{"multiplier":2,"subtotal":24},"node":{"base":10,"extras":[{"name":"Keys","included":0,"charged":1,"count":1,"fee_per_unit":2,"subtotal":2}]},"service":{"base":5},"total":41}`), nil), nil
}

func TestExecuteFeeEstimateQuery(t *testing.T) {
	mock := &feeTransport{}
	client := hiero.ClientForNetwork(map[string]hiero.AccountID{"127.0.0.1:50211": {Account: 3}})
	defer client.Close()
	client.SetMirrorNetwork([]string{"127.0.0.1:5600"})
	client.SetMirrorNodeHttpConfig(hiero.DefaultMirrorNodeHttpConfig().WithTransport(mock))
	key, err := hiero.PrivateKeyGenerateEd25519()
	if err != nil {
		t.Fatal(err)
	}
	client.SetOperator(hiero.AccountID{Account: 2}, key)
	service := NewSdkService()
	service.clients.Set("test", client)
	for _, tc := range []struct {
		kind, params string
		chunks       int
	}{
		{"AccountCreate", "{}", 1},
		{"TransferCrypto", `{"transfers":[{"hbar":{"accountId":"0.0.2","amount":"-1"}},{"hbar":{"accountId":"0.0.2","amount":"1"}}]}`, 1},
		{"TokenCreate", `{"name":"Test","symbol":"T","treasuryAccountId":"0.0.2"}`, 1},
		{"TokenMint", `{"tokenId":"0.0.4","amount":"1"}`, 1},
		{"TopicCreate", "{}", 1},
		{"ContractCreate", `{"initcode":"6080604052","gas":"100000"}`, 1},
		{"FileCreate", `{"contents":"a"}`, 1},
		{"FileAppend", fmt.Sprintf(`{"fileId":"0.0.7","contents":"abcdefghij","chunkSize":2,"maxChunks":5,"sessionId":"wrong","commonTransactionParams":{"signers":["%s"]}}`, key.String()), 5},
		{"TopicMessageSubmit", `{"topicId":"0.0.8","message":"abcdefghijklmnop","chunkSize":2,"maxChunks":8}`, 8},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			mock.requests = nil
			p := param.FeeEstimateQueryParams{SessionId: "test", TransactionType: tc.kind, TransactionParams: json.RawMessage(tc.params)}
			wantPath := "/network/fees?mode=INTRINSIC"
			if tc.chunks > 1 {
				mode := "STATE"
				p.Mode = &mode
				p.HighVolumeThrottle = 10000
				wantPath = "/network/fees?mode=STATE&high_volume_throttle=10000"
			}
			got, err := service.ExecuteFeeEstimateQuery(t.Context(), p)
			if err != nil {
				t.Fatal(err)
			}
			if len(mock.requests) != tc.chunks || got.Total != uint64(41*tc.chunks) {
				t.Fatalf("requests=%d estimate=%+v", len(mock.requests), got)
			}
			for _, req := range mock.requests {
				if !strings.HasSuffix(req.GetURL(), wantPath) || len(req.GetBody()) == 0 {
					t.Errorf("unexpected request %s", req.GetURL())
				}
			}
			if tc.chunks == 1 {
				b, err := json.Marshal(got)
				if err != nil {
					t.Fatal(err)
				}
				const want = `{"highVolumeMultiplier":"1","networkFee":{"multiplier":2,"subtotal":"24"},"nodeFee":{"base":"10","extras":[{"name":"Keys","included":0,"count":1,"charged":1,"feePerUnit":"2","subtotal":"2"}]},"serviceFee":{"base":"5","extras":[]},"total":"41"}`
				if string(b) != want {
					t.Errorf("unexpected estimate %s", b)
				}
			}
		})
	}
	for _, input := range []string{`{}`, `{"transactionType":"UnknownTx"}`, `{"transactionType":"TransferCrypto","transactionParams":{}}`, `{"transactionType":"AccountCreate","mode":"bad"}`, `{"transactionType":"AccountCreate","highVolumeThrottle":-1}`, `{"transactionType":"AccountCreate","highVolumeThrottle":65536}`} {
		var p param.FeeEstimateQueryParams
		if err := json.Unmarshal([]byte(input), &p); err != nil {
			t.Fatal(err)
		}
		p.SessionId = "test"
		before := len(mock.requests)
		if _, err := service.ExecuteFeeEstimateQuery(t.Context(), p); err == nil || len(mock.requests) != before {
			t.Errorf("expected input error before mirror call for %s", input)
		}
	}
}
